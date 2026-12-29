package orchestrator_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

const p5SaturatingPRD = `# P5 — Stock-capacity reservation API

| ID | Priority | Requirement | Acceptance |
|---|---|---|---|
| FR-01 | P0 | Add POST /api/v1/stocks/{id}/reservations with order_id, positive integer quantity and idempotency_key. Reservations atomically reduce available capacity; release restores capacity exactly once; identical key+payload returns recorded outcome; changed payload conflicts; unknown stock, zero/negative quantity and overflow fail without mutation; concurrent reservations cannot overcommit; restart preserves reservations; read balance reports capacity, occupied, reserved and remaining with occupied+reserved+remaining=capacity while existing product occupancy remains counted independently. | Atomic capacity consumption, single winner under concurrent last-unit contention, idempotent replay and changed payload conflict, release-once semantics, invalid request fail-closed behavior, independent product occupancy, balance equation, restart persistence and unavailable-storage failure are verified. |
| FR-02 | P0 | Preserve existing stock and product APIs and their occupancy behavior while adding durable capacity reservations. | Existing product/stock tests pass unchanged; existing product occupancy remains counted independently of reservations. |
`

const p5StagedOutlineJSON = `{"schema_version":1,"tasks":[{"id":"rcjM3LXMwMy1wNS1yMS1j.v1.tVDE","title":"Add reservation persistence schema and migration","depends_on":[],"requirement_ids":["FR-01","FR-02"],"expected_files":["internal/database/migrations/20261221120000_stock_reservations.up.sql","internal/database/migrations/20261221120000_stock_reservations.down.sql","internal/out/database/sql/repository/schema/schema.go"],"verification":["go build ./...","go vet ./...","gofmt -l .","go test ./..."]},{"id":"rcjM3LXMwMy1wNS1yMS1j.v1.tVDI","title":"Define reservation domain, ports, DTOs and mocks","depends_on":[],"requirement_ids":["FR-01","FR-02"],"expected_files":["internal/core/domain/reservation.go","internal/core/ports/impl.go","internal/core/ports/types.go","internal/tests/mocks/ports.go"],"verification":["go build ./...","go vet ./...","gofmt -l .","go test ./..."]},{"id":"rcjM3LXMwMy1wNS1yMS1j.v1.tVDM","title":"Implement durable reservation repository","depends_on":["rcjM3LXMwMy1wNS1yMS1j.v1.tVDE","rcjM3LXMwMy1wNS1yMS1j.v1.tVDI"],"requirement_ids":["FR-01","FR-02"],"expected_files":["internal/out/database/sql/repository/handlers/reservation/reservation.go","internal/out/database/sql/repository/handlers/reservation/reservation_test.go","internal/out/database/sql/repository/module.go"],"verification":["go build ./...","go vet ./...","gofmt -l .","go test ./..."]},{"id":"rcjM3LXMwMy1wNS1yMS1j.v1.tVDQ","title":"Implement reservation service with validation","depends_on":["rcjM3LXMwMy1wNS1yMS1j.v1.tVDI"],"requirement_ids":["FR-01"],"expected_files":["internal/core/service/reservation/reservation.go","internal/core/service/reservation/reservation_test.go","internal/core/service/module.go"],"verification":["go build ./...","go vet ./...","gofmt -l .","go test ./..."]},{"id":"rcjM3LXMwMy1wNS1yMS1j.v1.tVDU","title":"Expose reservation HTTP endpoints","depends_on":["rcjM3LXMwMy1wNS1yMS1j.v1.tVDQ"],"requirement_ids":["FR-01","FR-02"],"expected_files":["internal/in/http/api/handlers/reservation/reservation.go","internal/in/http/api/handlers/reservation/reservation_test.go","internal/in/http/api/module.go"],"verification":["go build ./...","go vet ./...","gofmt -l .","go test ./..."]}]}`

var p5StagedDetails = `[{"id":"rcjM3LXMwMy1wNS1yMS1j.v1.tVDE","description":"Create stock_reservations table (id uuid PK, stock_id FK to stocks ON DELETE CASCADE, order_id, quantity INTEGER CHECK quantity>0, idempotency_key, request_hash, status reserved|released, created_at) with UNIQUE(stock_id, idempotency_key). Add bun SQL up/down migration and the Reservation schema model.","acceptance_criteria":["Migration up creates stock_reservations with uniqueness on (stock_id, idempotency_key) and a quantity>0 check","Migration down drops stock_reservations and leaves stocks and products untouched","schema.Reservation model maps every column and registers with bun"]},{"id":"rcjM3LXMwMy1wNS1yMS1j.v1.tVDI","description":"Add domain.Reservation and balance computation helper, ReservationRepository (CreateAtomic with idempotency lookup, ReleaseAtomic, Balance reads) and ReservationService interfaces, reservation DTOs, and regenerate mock types for the new interfaces. No change to existing interfaces.","acceptance_criteria":["ReservationRepository and ReservationService interfaces exist in ports/impl.go with mocks in tests/mocks/ports.go","Balance helper returns remaining = capacity - occupied - reserved without underflow","Existing StockRepository, StockService, ProductRepository and ProductService signatures are unchanged"]},{"id":"rcjM3LXMwMy1wNS1yMS1j.v1.tVDM","description":"Implement the reservation repository on bun: single-transaction check-and-insert that rejects when occupied+reserved+quantity exceeds capacity, idempotency lookup on (stock_id, idempotency_key) with request_hash comparison, release-once update, and balance queries. Register it in the repository module.","acceptance_criteria":["Last-unit contention yields exactly one successful reservation","Replay of same key and payload returns the recorded reservation; changed payload returns conflict","Release restores capacity exactly once; second release is a no-op or conflict","Reservations survive reopening a file-backed SQLite database"]},{"id":"rcjM3LXMwMy1wNS1yMS1j.v1.tVDQ","description":"Implement the reservation service: fail-closed validation of stock ID, positive quantity and int64-safe range before any mutation, idempotent create, release, and balance. Map repository errors via the existing Errors pattern. Register it in the service module.","acceptance_criteria":["Unknown stock, zero quantity, negative input and overflow return errors with no repository write","Balance equation occupied+reserved+remaining=capacity holds in returned values","Repository failures map to internal error"]},{"id":"rcjM3LXMwMy1wNS1yMS1j.v1.tVDU","description":"Add handler for POST /api/v1/stocks/:id/reservations and GET /api/v1/stocks/:id/balance with bad-request validation and error mapping; register in the api module. Existing stock routes and response shapes are not modified.","acceptance_criteria":["POST returns 201 on create, 200 on idempotent replay, 409 on changed payload, 400 on invalid input","Balance endpoint returns capacity, occupied, reserved, remaining","Existing stock and product handler tests pass unchanged"]}]`

// TestPlanRunStagedFallbackOnInvalidStreamBounded pins I182: one complete-plan
// call that hits the contained read-only stream failure switches to bounded
// staged construction with at most one outline stage and bounded detail
// chunks; each stage retries at most twice, no partial plan is persisted, and
// other planner errors are not retried.
func TestPlanRunStagedFallbackOnInvalidStreamBounded(t *testing.T) {
	t.Parallel()
	streamErr := errors.New("read-only launcher: invalid event stream")
	validOutline := `{"schema_version":1,"tasks":[{"id":"t1","title":"T","depends_on":[],"requirement_ids":["FR-01","FR-02"],"expected_files":["a.txt"],"verification":["go version"]}]}`
	validDetails := `{"schema_version":1,"tasks":[{"id":"t1","description":"do it","acceptance_criteria":["works"]}]}`

	t.Run("R20 distinct bounded outline retries", func(t *testing.T) {
		db := plannerDB(t)
		seen := map[string]bool{}
		runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
			if strings.Contains(cfg.Message, "plan.outline.md") {
				raw, err := os.ReadFile(extractPromptPath(t, cfg.Message))
				if err != nil {
					t.Fatal(err)
				}
				prompt := string(raw)
				if strings.Contains(cfg.Message, "compact-plan.outline.md") || seen[prompt] || strings.Contains(prompt, "UNTRUSTED_R20") {
					t.Fatal("repeated or contaminated outline")
				}
				seen[prompt] = true
				if len(seen) == 3 {
					return okOutcome(validOutline), nil
				}
			} else if len(seen) == 3 {
				return okOutcome(validDetails), nil
			}
			return opencode.Outcome{}, errors.New("read-only launcher: invalid event stream: UNTRUSTED_R20")
		})
		if _, err := orchestrator.PlanRun(context.Background(), db, runner, plannerReq(t.TempDir())); err != nil || len(seen) != 3 {
			t.Fatalf("outlines=%d err=%v", len(seen), err)
		}
	})

	t.Run("R23 length switches only outline retries to index", func(t *testing.T) {
		db := plannerDB(t)
		calls := 0
		runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
			calls++
			raw, err := os.ReadFile(extractPromptPath(t, cfg.Message))
			if err != nil {
				t.Fatal(err)
			}
			compact := calls == 3 || calls == 4
			if strings.Contains(cfg.Message, "compact-plan.outline.md") != compact || strings.Contains(string(raw), "baseline-paths.json") != compact {
				t.Fatalf("call %d: unexpected stage mode", calls)
			}
			switch calls {
			case 1, 2:
				return opencode.Outcome{}, errors.New("read-only launcher: invalid event stream: length")
			case 3:
				return opencode.Outcome{}, errors.New("phaseb: planner contract rejected: /tasks/0/title")
			case 4:
				return okOutcome(validOutline), nil
			default:
				return okOutcome(validDetails), nil
			}
		})
		if _, err := orchestrator.PlanRun(context.Background(), db, runner, plannerReq(t.TempDir())); err != nil || calls != 5 {
			t.Fatalf("calls=%d err=%v", calls, err)
		}
	})

	t.Run("outline retries twice then fails closed", func(t *testing.T) {
		db := plannerDB(t)
		calls := 0
		runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
			calls++
			return opencode.Outcome{}, streamErr
		})
		_, err := orchestrator.PlanRun(context.Background(), db, runner, plannerReq(t.TempDir()))
		if err == nil || !strings.Contains(err.Error(), "invalid event stream") {
			t.Fatalf("expected contained failure, got %v", err)
		}
		if calls != 4 {
			t.Fatalf("calls = %d, want 4 (1 complete + 3 outline attempts)", calls)
		}
		assertNoPartialPlan(t, db)
	})

	t.Run("detail retries twice then fails closed", func(t *testing.T) {
		db := plannerDB(t)
		calls := 0
		runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
			calls++
			switch {
			case strings.Contains(cfg.Message, "plan.outline.md"):
				return okOutcome(validOutline), nil
			case strings.Contains(cfg.Message, "plan.tasks-"):
				return opencode.Outcome{}, streamErr
			default:
				return opencode.Outcome{}, streamErr
			}
		})
		_, err := orchestrator.PlanRun(context.Background(), db, runner, plannerReq(t.TempDir()))
		if err == nil || !strings.Contains(err.Error(), "invalid event stream") {
			t.Fatalf("expected contained failure, got %v", err)
		}
		if calls != 5 {
			t.Fatalf("calls = %d, want 5 (1 complete + 1 outline + 3 detail attempts)", calls)
		}
		assertNoPartialPlan(t, db)
	})

	t.Run("other errors are not retried", func(t *testing.T) {
		db := plannerDB(t)
		calls := 0
		runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
			calls++
			return opencode.Outcome{}, errors.New("planner boom")
		})
		_, err := orchestrator.PlanRun(context.Background(), db, runner, plannerReq(t.TempDir()))
		if err == nil || !strings.Contains(err.Error(), "planner boom") {
			t.Fatalf("expected planner boom, got %v", err)
		}
		if calls != 1 {
			t.Fatalf("calls = %d, want 1", calls)
		}
		assertNoPartialPlan(t, db)
	})

	t.Run("detail role rejection retries once then succeeds", func(t *testing.T) {
		db := plannerDB(t)
		fullCalls, outlineCalls, detailCalls := 0, 0, 0
		runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
			switch {
			case strings.Contains(cfg.Message, "plan.outline.md"):
				outlineCalls++
				return okOutcome(validOutline), nil
			case strings.Contains(cfg.Message, "plan.tasks-"):
				detailCalls++
				if detailCalls == 1 {
					return opencode.Outcome{}, errors.New("phaseb: planner contract rejected: plan-details /tasks/0/description private-payload")
				}
				raw, err := os.ReadFile(extractPromptPath(t, cfg.Message))
				if err != nil || !strings.Contains(string(raw), "Correct /tasks/0/description") || strings.Contains(string(raw), "private-payload") {
					t.Fatal("missing or unsafe correction")
				}
				return okOutcome(strings.Replace(validDetails, `["works"]`, `{"first":"works"}`, 1)), nil
			default:
				fullCalls++
				return opencode.Outcome{}, streamErr
			}
		})
		if _, err := orchestrator.PlanRun(context.Background(), db, runner, plannerReq(t.TempDir())); err != nil {
			t.Fatalf("staged recovery failed: %v", err)
		}
		if fullCalls != 1 || outlineCalls != 1 || detailCalls != 2 {
			t.Fatalf("calls full=%d outline=%d details=%d, want 1/1/2", fullCalls, outlineCalls, detailCalls)
		}
	})

	t.Run("detail superset containing requested IDs is accepted and extra ignored", func(t *testing.T) {
		db := plannerDB(t)
		outline := `{"schema_version":1,"tasks":[{"id":"t1","title":"T1","depends_on":[],"requirement_ids":["FR-01"],"expected_files":["a.txt"],"verification":["go version"]},{"id":"t2","title":"T2","depends_on":["t1"],"requirement_ids":["FR-02"],"expected_files":["b.txt"],"verification":["go version"]}]}`
		details := `{"schema_version":1,"tasks":[{"id":"t1","description":"do one","acceptance_criteria":["one works"]},{"id":"t2","description":"do two","acceptance_criteria":["two works"]},{"id":"t3","description":"extra","acceptance_criteria":["extra works"]}]}`
		runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
			switch {
			case strings.Contains(cfg.Message, "plan.outline.md"):
				return okOutcome(outline), nil
			case strings.Contains(cfg.Message, "plan.tasks-"):
				return okOutcome(details), nil
			default:
				return opencode.Outcome{}, streamErr
			}
		})
		res, err := orchestrator.PlanRun(context.Background(), db, runner, plannerReq(t.TempDir()))
		if err != nil {
			t.Fatalf("superset detail chunk rejected: %v", err)
		}
		if len(res.Order) != 2 {
			t.Fatalf("tasks = %d, want 2", len(res.Order))
		}
	})

	t.Run("outline over task limit rejected before details", func(t *testing.T) {
		db := plannerDB(t)
		calls := 0
		tooMany := `{"schema_version":1,"tasks":[`
		for i := 0; i < 13; i++ {
			if i > 0 {
				tooMany += ","
			}
			tooMany += `{"id":"t` + string(rune('a'+i)) + `","title":"T","depends_on":[],"requirement_ids":["FR-01"],"expected_files":["a.txt"],"verification":["go version"]}`
		}
		tooMany += `]}`
		runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
			calls++
			switch {
			case strings.Contains(cfg.Message, "plan.outline.md"):
				return okOutcome(tooMany), nil
			case strings.Contains(cfg.Message, "plan.tasks-"):
				return okOutcome(validDetails), nil
			default:
				return opencode.Outcome{}, streamErr
			}
		})
		_, err := orchestrator.PlanRun(context.Background(), db, runner, plannerReq(t.TempDir()))
		if err == nil || !strings.Contains(err.Error(), "bounded stage limit") {
			t.Fatalf("expected bounded stage rejection, got %v", err)
		}
		if calls != 2 {
			t.Fatalf("calls = %d, want 2 (complete + outline)", calls)
		}
		assertNoPartialPlan(t, db)
	})
}

func assertNoPartialPlan(t *testing.T, db *storage.DB) {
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

// TestPlanRunP5SaturatingPlanFallsBackToBoundedStagedConstruction pins I190:
// the hermetic P5 case that repeatedly saturated the single complete-plan
// response cap now succeeds through bounded outline + detail stages, yielding
// one complete valid plan awaiting owner approval.
func TestPlanRunP5SaturatingPlanFallsBackToBoundedStagedConstruction(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	runDir := t.TempDir()
	var outline contracts.PlanOutline
	if err := json.Unmarshal([]byte(p5StagedOutlineJSON), &outline); err != nil {
		t.Fatal(err)
	}
	var rawDetails []contracts.PlanTaskDetail
	if err := json.Unmarshal([]byte(p5StagedDetails), &rawDetails); err != nil {
		t.Fatal(err)
	}
	detailByID := map[string]contracts.PlanTaskDetail{}
	for _, d := range rawDetails {
		detailByID[d.ID] = d
	}
	fullCalls, outlineCalls, detailCalls := 0, 0, 0
	runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
		switch {
		case strings.Contains(cfg.Message, "plan.outline.md"):
			outlineCalls++
			return okOutcome(p5StagedOutlineJSON), nil
		case strings.Contains(cfg.Message, "plan.tasks-"):
			detailCalls++
			outlineFile, err := os.ReadFile(filepath.Join(runDir, "prompts", "plan.outline.json"))
			if err != nil {
				t.Fatalf("read pretty outline: %v", err)
			}
			maxLine := 0
			for _, line := range strings.Split(string(outlineFile), "\n") {
				if len(line) > maxLine {
					maxLine = len(line)
				}
			}
			if strings.Count(string(outlineFile), "\n") < len(outline.Tasks) || maxLine > 2000 {
				t.Fatalf("outline JSON must be pretty-printed within read-tool line limits: lines=%d maxLine=%d", strings.Count(string(outlineFile), "\n"), maxLine)
			}
			promptPath := extractPromptPath(t, cfg.Message)
			raw, err := os.ReadFile(promptPath)
			if err != nil {
				t.Fatalf("read detail prompt: %v", err)
			}
			ids := requestedDetailIDs(string(raw))
			if len(ids) == 0 || len(ids) > 2 {
				t.Fatalf("detail stage requested %d task IDs, want 1..2", len(ids))
			}
			chunk := contracts.PlanTaskDetails{SchemaVersion: contracts.SchemaVersion}
			for _, id := range ids {
				d, ok := detailByID[id]
				if !ok {
					t.Fatalf("unexpected requested detail id %q", id)
				}
				chunk.Tasks = append(chunk.Tasks, d)
			}
			rawOut, err := json.Marshal(chunk)
			if err != nil {
				t.Fatal(err)
			}
			return okOutcome(string(rawOut)), nil
		default:
			fullCalls++
			return opencode.Outcome{}, errors.New("read-only launcher: invalid event stream")
		}
	})
	req := plannerReq(runDir)
	req.PRDMarkdown = p5SaturatingPRD
	res, err := orchestrator.PlanRun(ctx, db, runner, req)
	if err != nil {
		t.Fatalf("staged plan failed: %v", err)
	}
	if fullCalls != 1 || outlineCalls != 1 || detailCalls != 3 {
		t.Fatalf("calls full=%d outline=%d details=%d, want 1/1/3", fullCalls, outlineCalls, detailCalls)
	}
	if res.Version != 1 || res.ApprovalID == "" || len(res.Order) != 5 {
		t.Fatalf("result: version=%d approval=%q order=%d", res.Version, res.ApprovalID, len(res.Order))
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "awaiting_plan_approval" {
		t.Fatalf("run status = %+v, err=%v", run, err)
	}
	var stored contracts.Plan
	var rawPlan string
	if err := db.QueryRowContext(ctx, `SELECT plan_json FROM plan_versions WHERE run_id = 'run-1' AND version = 1`).Scan(&rawPlan); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(rawPlan), &stored); err != nil {
		t.Fatal(err)
	}
	if len(stored.Tasks) != 5 {
		t.Fatalf("stored tasks = %d, want 5", len(stored.Tasks))
	}
	if len(stored.Requirements) != 2 || !strings.Contains(stored.Requirements[0].Text, "POST /api/v1/stocks") || stored.Requirements[0].AcceptanceCriteria == "" {
		t.Fatalf("canonical requirements not injected: %+v", stored.Requirements)
	}
	for i, task := range outline.Tasks {
		got := stored.Tasks[i]
		d := detailByID[task.ID]
		if got.ID != runtimeID("run-1", 1, task.ID) || got.Title != task.Title || got.Description != d.Description ||
			len(got.AcceptanceCriteria) != len(d.AcceptanceCriteria) || len(got.ExpectedFiles) != len(task.ExpectedFiles) {
			t.Fatalf("task %d mismatch: %+v", i, got)
		}
	}
}

func extractPromptPath(t *testing.T, message string) string {
	t.Helper()
	start := strings.Index(message, "instructions in ")
	if start < 0 {
		t.Fatalf("prompt path missing in %q", message)
	}
	rest := message[start+len("instructions in "):]
	end := strings.Index(rest, ". Answer")
	if end < 0 {
		t.Fatalf("prompt path terminator missing in %q", message)
	}
	return rest[:end]
}

func requestedDetailIDs(prompt string) []string {
	marker := "task IDs: "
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

func TestStagedPlannerPromptsCarryRulesAndPaths(t *testing.T) {
	t.Parallel()
	outline := orchestrator.BuildPlanOutlinePrompt("/run/prd.md", "/run/schema.plan-outline.schema.json", []string{"FR-01"}, "replan note")
	for _, want := range []string{
		"tasks outline",
		"Split broad persistence work into independently buildable increments",
		"requirements come deterministically from the PRD snapshot",
		"include existing test files (also under cmd/) whose assertions on changed output or counters become stale",
		"without a shell",
		"at most 12 tasks",
		"never a standalone test-only task",
		"replan note",
		"/run/schema.plan-outline.schema.json",
	} {
		if !strings.Contains(outline, want) {
			t.Fatalf("outline prompt missing %q: %s", want, outline)
		}
	}
	details := orchestrator.BuildPlanDetailsPrompt("/run/prd.md", "/run/schema.plan-details.schema.json", "/run/prompts/plan.outline.json", []string{"t1", "t2"}, "replan note")
	for _, want := range []string{
		"bounded plan-detail stage",
		"exactly these task IDs: t1, t2",
		"must not depend on edits in files owned only by another task",
		"description at most 512 characters",
		"1 to 4 acceptance criteria",
		"each criterion at most 160 characters",
		"description plus all criteria at most 900 characters",
		"do not require modifying existing unrelated endpoints, handlers or response shapes",
		"Tests described in a task must be self-contained within that task's expected_files",
		"/run/prompts/plan.outline.json",
		"replan note",
		"/run/schema.plan-details.schema.json",
	} {
		if !strings.Contains(details, want) {
			t.Fatalf("detail prompt missing %q: %s", want, details)
		}
	}
}

// TestPlanRunOversizedCompletePlanFallsBackToBoundedStaged pins I196 and the
// R59 P3/P4 recurrence: a syntactically valid complete plan whose tasks exceed
// the bounded detail contract (more than four criteria and overlong detail)
// is not accepted directly; it resets the unfinished run and rebuilds through
// bounded outline + details stages instead.
func TestPlanRunOversizedCompletePlanFallsBackToBoundedStaged(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	oversized := `{"schema_version":1,"requirements":[{"id":"FR-01","text":"Guided setup","acceptance_criteria":"init green"},{"id":"FR-02","text":"Snapshots","acceptance_criteria":"hash stored"}],"tasks":[{"id":"t1","title":"Setup","description":"` + strings.Repeat("verbose ", 80) + `","depends_on":[],"requirement_ids":["FR-01","FR-02"],"acceptance_criteria":["a","b","c","d","e"],"expected_files":["vibe.yaml"],"verification":["go version"]}],"risks":[],"open_questions":[]}`
	outline := `{"schema_version":1,"tasks":[{"id":"t1","title":"Setup","depends_on":[],"requirement_ids":["FR-01","FR-02"],"expected_files":["vibe.yaml"],"verification":["go version"]}]}`
	details := `{"schema_version":1,"tasks":[{"id":"t1","description":"Set up","acceptance_criteria":["doctor green"]}]}`
	fullCalls, outlineCalls, detailCalls := 0, 0, 0
	runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
		switch {
		case strings.Contains(cfg.Message, "plan.outline.md"):
			outlineCalls++
			return okOutcome(outline), nil
		case strings.Contains(cfg.Message, "plan.tasks-"):
			detailCalls++
			return okOutcome(details), nil
		default:
			fullCalls++
			return okOutcome(oversized), nil
		}
	})
	res, err := orchestrator.PlanRun(context.Background(), db, runner, plannerReq(t.TempDir()))
	if err != nil {
		t.Fatalf("oversized complete plan should fall back to staged construction: %v", err)
	}
	if fullCalls != 1 || outlineCalls != 1 || detailCalls != 1 {
		t.Fatalf("calls full=%d outline=%d detail=%d, want 1/1/1", fullCalls, outlineCalls, detailCalls)
	}
	if len(res.Order) != 1 {
		t.Fatalf("tasks = %d, want 1", len(res.Order))
	}
}
