//go:build !windows

package contract_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

const r14PRD = "| FR-01 | Guided setup | init and doctor pass |\n| FR-02 | Snapshots | hash recorded |\n"

func r14PlannerDB(t *testing.T) *storage.DB {
	t.Helper()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), clock.Fixed{T: time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return db
}

func r14PlannerReq(t *testing.T, runDir string) orchestrator.PlanRequest {
	t.Helper()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	return orchestrator.PlanRequest{
		RunID: "run-1", PRDMarkdown: r14PRD, RunDir: runDir, WorkspaceRoot: root,
		Agent: "architect", Model: "test/model", Executable: "fake-opencode", CLIVersion: "9.9.9",
		SchemaRef: "internal/contracts/schema/plan.schema.json", Timeout: time.Minute, MaxOutputBytes: 1 << 20,
		Env: []string{"PATH=/usr/bin:/bin"}, RequireApproval: true, CorrelationID: "corr-1",
	}
}

func r14Outcome(text string) opencode.Outcome {
	return opencode.Outcome{SessionID: "ses_plan_1", Result: opencode.Result{Texts: []string{text}, TerminalReason: "stop"}}
}

func r14PromptPath(t *testing.T, message string) string {
	t.Helper()
	const marker = "instructions in "
	start := strings.Index(message, marker)
	if start < 0 {
		t.Fatalf("prompt path missing in %q", message)
	}
	rest := message[start+len(marker):]
	end := strings.Index(rest, ". Answer")
	if end < 0 {
		t.Fatalf("prompt path terminator missing in %q", message)
	}
	return rest[:end]
}

func r14RequestedDetailIDs(prompt string) []string {
	const marker = "task IDs: "
	start := strings.Index(prompt, marker)
	if start < 0 {
		return nil
	}
	rest := prompt[start+len(marker):]
	end := strings.Index(rest, ".\n")
	if end < 0 {
		return nil
	}
	return strings.Split(rest[:end], ", ")
}

func r14AssertNoPartialPlan(t *testing.T, db *storage.DB) {
	t.Helper()
	ctx := context.Background()
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "created" {
		t.Fatalf("run not replannable: %+v %v", run, err)
	}
	versions, err := db.CountPlanVersions(ctx, db, "run-1")
	if err != nil || versions != 0 {
		t.Fatalf("plan versions = %d, want 0 (%v)", versions, err)
	}
	tasks, err := db.ListTasks(ctx, db, "run-1")
	if err != nil || len(tasks) != 0 {
		t.Fatalf("partial tasks persisted: %+v %v", tasks, err)
	}
}

// TestR14PlannerMatrixP1P5 exercises the staged planner contract on every M5
// project: a complete-plan stream failure falls back to bounded outline and
// detail stages, the requested project recipe is attached exactly once, and a
// rejected detail response is retried with bounded sanitized correction that
// preserves the requested schema field while excluding untrusted payload.
func TestR14PlannerMatrixP1P5(t *testing.T) {
	t.Parallel()
	outline := `{"schema_version":1,"tasks":[{"id":"t1","title":"First","depends_on":[],"requirement_ids":["FR-01"],"expected_files":["a.txt"],"verification":["go version"]},{"id":"t2","title":"Second","depends_on":["t1"],"requirement_ids":["FR-02"],"expected_files":["b.txt"],"verification":["go version"]}]}`
	validDetails := `{"schema_version":1,"tasks":[{"id":"t1","description":"do one","acceptance_criteria":{"first":"one works","second":"another check"}},{"id":"t2","description":"do two","acceptance_criteria":{"first":"two works"}}]}`
	for _, project := range []string{"P1", "P2", "P3", "P4", "P5"} {
		t.Run(project, func(t *testing.T) {
			t.Parallel()
			db := r14PlannerDB(t)
			req := r14PlannerReq(t, t.TempDir())
			req.Project = project
			fullCalls, outlineCalls, detailCalls := 0, 0, 0
			payload := "UNTRUSTED-PAYLOAD-" + project
			runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
				promptPath := r14PromptPath(t, cfg.Message)
				rawPrompt, err := os.ReadFile(promptPath)
				if err != nil {
					t.Fatalf("read prompt %s: %v", promptPath, err)
				}
				prompt := string(rawPrompt)
				if strings.Count(prompt, "## Project recipe constraints (planner, "+project+")") != 1 {
					t.Fatalf("project recipe missing or duplicated for %s", project)
				}
				switch {
				case strings.Contains(cfg.Message, "plan.outline.md"):
					outlineCalls++
					return r14Outcome(outline), nil
				case strings.Contains(cfg.Message, "plan.tasks-"):
					detailCalls++
					if detailCalls == 1 {
						_, rejected := contracts.DecodePlanTaskDetails([]byte(`{"schema_version":1,"tasks":[{"id":"t1","description":"work","acceptance_criteria":["a","b","c","d","e"]}]}`))
						if rejected == nil {
							t.Fatal("five criteria accepted")
						}
						return opencode.Outcome{}, errors.New("phaseb: planner contract rejected: schema.plan-details.schema.json: " + rejected.Error())
					}
					if !strings.Contains(cfg.Message, "schema.plan-detail-slots.schema.json") || !strings.Contains(prompt, "fourth") {
						t.Fatal("retry missing fixed criterion fields")
					}
					if strings.Contains(prompt, "1-4 strings") {
						t.Fatal("array guidance on slots retry")
					}
					if detailCalls == 2 {
						bad := strings.Replace(validDetails, "do one", strings.Repeat("x", 513), 1)
						_, rejected := contracts.DecodePlanDetailSlots([]byte(bad))
						if rejected == nil {
							t.Fatal("invalid retry accepted")
						}
						return opencode.Outcome{}, errors.New("phaseb: planner contract rejected: schema.plan-detail-slots.schema.json: " + rejected.Error() + payload)
					}
					for _, want := range []string{
						"Previous response rejected. Correct /tasks/0/description against the requested schema.",
						"description (max 512 characters)",
						"Aim for 240 characters or fewer",
						"Rewrite the description as short action phrases",
					} {
						if !strings.Contains(prompt, want) {
							t.Fatalf("retry prompt missing %q", want)
						}
					}
					if strings.Contains(prompt, payload) {
						t.Fatalf("untrusted payload leaked into retry prompt")
					}
					return r14Outcome(strings.Replace(validDetails, "do one", strings.Repeat("x", 443), 1)), nil
				default:
					fullCalls++
					return opencode.Outcome{}, errors.New("read-only launcher: invalid event stream")
				}
			})
			res, err := orchestrator.PlanRun(context.Background(), db, runner, req)
			if err != nil {
				t.Fatalf("staged plan failed for %s: %v", project, err)
			}
			if fullCalls != 1 || outlineCalls != 1 || detailCalls != 3 {
				t.Fatalf("calls full=%d outline=%d details=%d, want 1/1/3", fullCalls, outlineCalls, detailCalls)
			}
			if len(res.Order) != 2 || res.ApprovalID == "" {
				t.Fatalf("unexpected plan result: %+v", res)
			}
		})
	}
}

// TestR14PlannerStagedBoundaryValues pins every contract limit at its exact
// accepted and rejected boundary, the staged task count boundary, bounded
// retry exhaustion, and correction field allowlist behavior.
func TestR14PlannerStagedBoundaryValues(t *testing.T) {
	t.Parallel()
	detailsDoc := func(desc string, criteria ...string) string {
		doc := contracts.PlanTaskDetails{SchemaVersion: contracts.SchemaVersion, Tasks: []contracts.PlanTaskDetail{{ID: "t1", Description: desc, AcceptanceCriteria: criteria}}}
		raw, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	if _, err := contracts.DecodePlanTaskDetails([]byte(detailsDoc(strings.Repeat("d", 400), "works"))); err != nil {
		t.Fatalf("description at 400 rejected: %v", err)
	}
	if _, err := contracts.DecodePlanTaskDetails([]byte(detailsDoc(strings.Repeat("d", 513), "works"))); err == nil || !strings.Contains(err.Error(), "/tasks/0/description") {
		t.Fatalf("description at 513 accepted or wrong diagnostic: %v", err)
	}
	if _, err := contracts.DecodePlanTaskDetails([]byte(detailsDoc("ok", "a", "b", "c", "d"))); err != nil {
		t.Fatalf("4 criteria rejected: %v", err)
	}
	if _, err := contracts.DecodePlanTaskDetails([]byte(detailsDoc("ok", "a", "b", "c", "d", "e"))); err == nil || !strings.Contains(err.Error(), "/tasks/0/acceptance_criteria") {
		t.Fatalf("5 criteria accepted or wrong diagnostic: %v", err)
	}
	if _, err := contracts.DecodePlanTaskDetails([]byte(detailsDoc("ok", strings.Repeat("c", 160)))); err != nil {
		t.Fatalf("criterion at 160 rejected: %v", err)
	}
	if _, err := contracts.DecodePlanTaskDetails([]byte(detailsDoc("ok", strings.Repeat("c", 161)))); err == nil || !strings.Contains(err.Error(), "/tasks/0/acceptance_criteria/0") {
		t.Fatalf("criterion at 161 accepted or wrong diagnostic: %v", err)
	}
	exact900 := detailsDoc(strings.Repeat("d", 400), strings.Repeat("a", 125), strings.Repeat("b", 125), strings.Repeat("c", 125), strings.Repeat("e", 125))
	if len(strings.Repeat("d", 400)+strings.Repeat("a", 125)+strings.Repeat("b", 125)+strings.Repeat("c", 125)+strings.Repeat("e", 125)) != contracts.PlanDetailMaxTotal {
		t.Fatal("test total is not exact")
	}
	if _, err := contracts.DecodePlanTaskDetails([]byte(exact900)); err != nil {
		t.Fatalf("total at 900 rejected: %v", err)
	}
	over900 := detailsDoc(strings.Repeat("d", 400), strings.Repeat("a", 125), strings.Repeat("b", 125), strings.Repeat("c", 125), strings.Repeat("e", 126))
	if _, err := contracts.DecodePlanTaskDetails([]byte(over900)); err == nil || !strings.Contains(err.Error(), "must be at most 900 characters") {
		t.Fatalf("total at 901 accepted or wrong diagnostic: %v", err)
	}

	t.Run("12 task boundary accepted", func(t *testing.T) {
		t.Parallel()
		db := r14PlannerDB(t)
		var outlineTasks []contracts.PlanTaskOutline
		for i := 0; i < 12; i++ {
			id := fmt.Sprintf("t%02d", i+1)
			outlineTasks = append(outlineTasks, contracts.PlanTaskOutline{ID: id, Title: fmt.Sprintf("Task %d", i+1), DependsOn: []string{}, RequirementIDs: []string{"FR-01"}, ExpectedFiles: []string{fmt.Sprintf("f%d.txt", i+1)}, Verification: []string{"go version"}})
		}
		outlineRaw, _ := json.Marshal(contracts.PlanOutline{SchemaVersion: contracts.SchemaVersion, Tasks: outlineTasks})
		detailCalls := 0
		runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
			switch {
			case strings.Contains(cfg.Message, "plan.outline.md"):
				return r14Outcome(string(outlineRaw)), nil
			case strings.Contains(cfg.Message, "plan.tasks-"):
				detailCalls++
				promptPath := r14PromptPath(t, cfg.Message)
				raw, err := os.ReadFile(promptPath)
				if err != nil {
					t.Fatal(err)
				}
				ids := r14RequestedDetailIDs(string(raw))
				if len(ids) == 0 || len(ids) > 2 {
					t.Fatalf("detail chunk requested %d IDs", len(ids))
				}
				doc := contracts.PlanTaskDetails{SchemaVersion: contracts.SchemaVersion}
				for _, id := range ids {
					doc.Tasks = append(doc.Tasks, contracts.PlanTaskDetail{ID: id, Description: "implement " + id, AcceptanceCriteria: []string{"works"}})
				}
				b, _ := json.Marshal(doc)
				return r14Outcome(string(b)), nil
			default:
				return opencode.Outcome{}, errors.New("read-only launcher: invalid event stream")
			}
		})
		req := r14PlannerReq(t, t.TempDir())
		req.PRDMarkdown = "| FR-01 | Single requirement | works |\n"
		res, err := orchestrator.PlanRun(context.Background(), db, runner, req)
		if err != nil {
			t.Fatalf("12-task staged plan rejected: %v", err)
		}
		if len(res.Order) != 12 || detailCalls != 6 {
			t.Fatalf("order=%d detailCalls=%d, want 12/6", len(res.Order), detailCalls)
		}
	})

	t.Run("contract rejection retries exactly twice then fails closed", func(t *testing.T) {
		t.Parallel()
		db := r14PlannerDB(t)
		outline := `{"schema_version":1,"tasks":[{"id":"t1","title":"T","depends_on":[],"requirement_ids":["FR-01","FR-02"],"expected_files":["a.txt"],"verification":["go version"]}]}`
		detailCalls := 0
		runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
			switch {
			case strings.Contains(cfg.Message, "plan.outline.md"):
				return r14Outcome(outline), nil
			case strings.Contains(cfg.Message, "plan.tasks-"):
				detailCalls++
				return opencode.Outcome{}, errors.New("phaseb: planner contract rejected: schema.plan-details.schema.json: /tasks/0/description invalid")
			default:
				return opencode.Outcome{}, errors.New("read-only launcher: invalid event stream")
			}
		})
		_, err := orchestrator.PlanRun(context.Background(), db, runner, r14PlannerReq(t, t.TempDir()))
		if err == nil || detailCalls != 3 {
			t.Fatalf("err=%v detailCalls=%d, want failure after 3 attempts", err, detailCalls)
		}
		r14AssertNoPartialPlan(t, db)
	})

	t.Run("long untrusted field path is bounded and payload-free", func(t *testing.T) {
		t.Parallel()
		db := r14PlannerDB(t)
		outline := `{"schema_version":1,"tasks":[{"id":"t1","title":"T","depends_on":[],"requirement_ids":["FR-01","FR-02"],"expected_files":["a.txt"],"verification":["go version"]}]}`
		validDetails := `{"schema_version":1,"tasks":[{"id":"t1","description":"do it","acceptance_criteria":{"first":"works"}}]}`
		detailCalls := 0
		runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
			switch {
			case strings.Contains(cfg.Message, "plan.outline.md"):
				return r14Outcome(outline), nil
			case strings.Contains(cfg.Message, "plan.tasks-"):
				detailCalls++
				if detailCalls == 1 {
					return opencode.Outcome{}, errors.New("phaseb: planner contract rejected: schema.plan-details.schema.json: /tasks/12345/description INJECTED")
				}
				promptPath := r14PromptPath(t, cfg.Message)
				raw, err := os.ReadFile(promptPath)
				if err != nil {
					t.Fatal(err)
				}
				prompt := string(raw)
				start := strings.Index(prompt, "Previous response rejected. Correct ")
				if start < 0 || !strings.Contains(prompt, "Correct /tasks/123 against the requested schema") || strings.Contains(prompt, "INJECTED") || strings.Contains(prompt, "/tasks/12345") {
					t.Fatalf("unsafe long-field correction")
				}
				return r14Outcome(validDetails), nil
			default:
				return opencode.Outcome{}, errors.New("read-only launcher: invalid event stream")
			}
		})
		if _, err := orchestrator.PlanRun(context.Background(), db, runner, r14PlannerReq(t, t.TempDir())); err != nil {
			t.Fatalf("sanitized document correction retry failed: %v", err)
		}
	})
}

// R18 recorded the length but not the complete rejected task. Exercise both
// representations with synthetic text of the same length and Unicode edges.
func TestR18PlannerDetailLengths(t *testing.T) {
	for _, tc := range []struct {
		desc, criterion int
		ok              bool
	}{
		{400, 100, true}, {401, 100, true}, {443, 100, true},
		{512, 97, true}, {513, 96, false}, {512, 98, false},
		{260, 160, true}, {261, 160, false}, {200, 161, false},
	} {
		desc := strings.Repeat("è", tc.desc)
		c := strings.Repeat("界", tc.criterion)
		for _, slots := range []bool{false, true} {
			criteria := any([]string{c, c, c, c})
			decode := contracts.DecodePlanTaskDetails
			if slots {
				criteria = map[string]string{"first": c, "second": c, "third": c, "fourth": c}
				decode = contracts.DecodePlanDetailSlots
			}
			raw, err := json.Marshal(map[string]any{"schema_version": 1, "tasks": []any{map[string]any{"id": "task", "description": desc, "acceptance_criteria": criteria}}})
			if err != nil {
				t.Fatal(err)
			}
			got, err := decode(raw)
			if (err == nil) != tc.ok {
				t.Errorf("slots=%t lengths=%+v: %v", slots, tc, err)
				continue
			}
			if err == nil && (got.Tasks[0].Description != desc || strings.Join(got.Tasks[0].AcceptanceCriteria, "") != strings.Repeat(c, 4)) {
				t.Error("task content changed")
			}
		}
	}
}
