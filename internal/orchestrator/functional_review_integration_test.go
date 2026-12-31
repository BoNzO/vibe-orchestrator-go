package orchestrator_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

func TestRealPflagReviewBindingRetry(t *testing.T) {
	// Exact persisted candidate claims from the two real-pflag-01 reviews.
	reviewer := map[string]string{
		"FR-01": `{"version":1,"interface":"SliceValue.Append for boolSliceValue","implementation":"bool_slice.go","implementation_ref":"ref:bool_slice.go#(*boolSliceValue).Append","proof":"trial-fr01","test_file":"acceptance_test.go"}`,
		"FR-02": `{"version":1,"interface":"SliceValue.Replace for boolSliceValue","implementation":"bool_slice.go","implementation_ref":"ref:bool_slice.go#(*boolSliceValue).Replace","proof":"trial-fr02","test_file":"acceptance_test.go"}`,
	}
	supervisor := map[string]string{
		"FR-01": `{"version":1,"interface":"SliceValue.Append","implementation":"bool_slice.go","implementation_ref":"ref:bool_slice.go#boolSliceValue.fromString","proof":"trial-fr01","test_file":"acceptance_test.go"}`,
		"FR-02": `{"version":1,"interface":"SliceValue.Replace","implementation":"bool_slice.go","implementation_ref":"ref:bool_slice.go#boolSliceValue.Replace","proof":"trial-fr02","test_file":"acceptance_test.go"}`,
	}
	for _, mode := range []string{"corrected", "persistent conflict", "invalid original", "run proof red"} {
		t.Run(mode, func(t *testing.T) {
			f, baseline, candidate := pflagReviewFixture(t, mode == "run proof red")
			const taskID, attemptID = "t1", "att-pflag"
			f.recordTaskVerification(t, taskID, attemptID, baseline, candidate)
			runDir := t.TempDir()
			schema := filepath.Join(runDir, "review.json")
			chainWrite(t, schema, "{}")
			calls := 0
			runner := opencode.FuncRunner(func(_ context.Context, req opencode.RunConfig) (opencode.Outcome, error) {
				calls++
				evidence := supervisor
				switch calls {
				case 1:
					evidence = reviewer
				case 2:
					if mode == "invalid original" {
						if req.Agent != "reviewer" || !strings.Contains(req.Message, "FR-01") {
							t.Fatalf("invalid independent review was not sent back for correction: %s", req.Agent)
						}
						evidence = reviewer
					}
				case 3:
					for _, ref := range []string{"ref:bool_slice.go#(*boolSliceValue).Append", "ref:bool_slice.go#(*boolSliceValue).Replace"} {
						if !strings.Contains(req.Message, ref) {
							t.Fatalf("correction omitted validated reference %s", ref)
						}
					}
					if mode != "persistent conflict" {
						evidence = reviewer
					}
				default:
					t.Fatalf("unexpected review call %d", calls)
				}
				if mode == "invalid original" {
					evidence = map[string]string{
						"FR-01": strings.ReplaceAll(reviewer["FR-01"], "(*boolSliceValue).Append", "(*otherReceiver).Append"),
						"FR-02": reviewer["FR-02"],
					}
				}
				return reviewOutcomeFor(t, contracts.VerdictApprove, taskID, evidence), nil
			})
			out, err := orchestrator.RunTaskReviews(f.ctx, f.db, runner, orchestrator.ReviewRequest{
				RunID: f.runID, TaskID: taskID, AttemptID: attemptID, RunDir: runDir, WorkDir: f.repo,
				SchemaRef: schema, Executable: "unused", SupervisorAgent: "architect", ReviewerEnabled: true,
				ReviewerAgent: "reviewer", MaxAttempts: 1, CorrelationID: "c",
			})
			if err != nil {
				t.Fatal(err)
			}
			rows, err := f.db.ListReviews(f.ctx, f.db, attemptID)
			if err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "persistent conflict":
				if out.Action != orchestrator.ReviewActionBlocked || calls != 3 || len(rows) != 1 {
					t.Fatalf("persistent conflict: %+v, %d calls, %d persisted", out, calls, len(rows))
				}
				return
			case "invalid original":
				if out.Action != orchestrator.ReviewActionBlocked || calls != 2 || len(rows) != 0 {
					t.Fatalf("invalid original: %+v, %d calls, %d persisted", out, calls, len(rows))
				}
				return
			}
			if out.Action != orchestrator.ReviewActionApprove || calls != 3 || len(rows) != 2 {
				t.Fatalf("expected approval after one correction: %+v, %d calls, %d persisted", out, calls, len(rows))
			}
			journal := orchestrator.NewLocalLoopJournal(f.db)
			delivery := orchestrator.LoopConfig{RunID: f.runID, RunDir: runDir, CorrelationID: "c"}
			if _, err := orchestrator.WriteDeliveryManifest(f.ctx, f.db, journal, delivery); err == nil {
				t.Fatal("delivery accepted without integrated proof")
			}
			err = journal.VerifyRun(f.ctx, f.cfg)
			if mode == "run proof red" {
				if err == nil {
					t.Fatal("expected red integrated check")
				}
				if _, err := orchestrator.WriteDeliveryManifest(f.ctx, f.db, journal, delivery); err == nil {
					t.Fatal("delivery accepted with red integrated check")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			m, err := orchestrator.BuildDeliveryManifest(f.ctx, f.db, journal, f.runID)
			if err != nil || len(m.Functional) != 2 {
				t.Fatalf("delivery coverage: %+v %v", m.Functional, err)
			}
			for _, row := range m.Functional {
				if row.Status != "VERIFIED" || len(row.Proofs) != 1 || row.Proofs[0].CandidateCommit != candidate {
					t.Fatalf("delivery did not bind observed proof to the candidate: %+v", row)
				}
			}
			if _, err := orchestrator.WriteDeliveryManifest(f.ctx, f.db, journal, delivery); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func pflagReviewFixture(t *testing.T, red bool) (splitFixture, string, string) {
	t.Helper()
	root := t.TempDir()
	repo, protected := filepath.Join(root, "repo"), filepath.Join(root, "protected")
	if err := os.Mkdir(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	chainGit(t, repo, "init", "-q")
	chainWrite(t, filepath.Join(repo, "go.mod"), "module pflagfixture\n\ngo 1.25\n")
	const source = `package pflag
import ("strconv"; "strings")
type boolSliceValue struct {}
func (b *boolSliceValue) Append(s string) (bool, error) { return b.fromString(s) }
func (b *boolSliceValue) Replace(s string) (bool, error) { return b.fromString(s) }
func (b *boolSliceValue) fromString(s string) (bool, error) { return strconv.ParseBool(strings.TrimSpace(s)) }
type otherReceiver struct {}
func (otherReceiver) Append(s string) {}
`
	impl := filepath.Join(repo, "bool_slice.go")
	chainWrite(t, impl, strings.Replace(strings.Replace(source, "; \"strings\"", "", 1), "strings.TrimSpace(s)", "s", 1))
	chainGit(t, repo, "add", ".")
	chainGit(t, repo, "commit", "-qm", "baseline")
	base := chainGit(t, repo, "rev-parse", "HEAD")
	chainWrite(t, impl, source)
	chainGit(t, repo, "add", ".")
	chainGit(t, repo, "commit", "-qm", "candidate")
	candidate := chainGit(t, repo, "rev-parse", "HEAD")
	acceptance := `package pflag
import "testing"
func TestBoolSliceAppendAcceptance(t *testing.T) {
 if got, err := (&boolSliceValue{}).Append(" true "); !got || err != nil { t.Fatal(got, err) }
}
func TestBoolSliceReplaceAcceptance(t *testing.T) {
 if got, err := (&boolSliceValue{}).Replace(" false "); got || err != nil { t.Fatal(got, err) }
}
`
	if red {
		// Redden only Replace, leaving the independent Append check green.
		acceptance = strings.Replace(acceptance, "; got || err", "; !got || err", 1)
	}
	chainWrite(t, filepath.Join(protected, "acceptance_test.go"), acceptance)
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-01", Text: "Append accepts whitespace", AcceptanceCriteria: "Append succeeds"}, {ID: "FR-02", Text: "Replace accepts whitespace", AcceptanceCriteria: "Replace succeeds"}},
		Tasks: []contracts.PlanTask{{ID: "t1", Title: "Trim whitespace in BoolSlice Append and Replace",
			RequirementIDs: []string{"FR-01", "FR-02"}, AcceptanceCriteria: []string{"Append and Replace accept spaces"},
			ExpectedFiles: []string{"bool_slice.go"}, Verification: []string{"go test ./..."}}},
	}
	policy := verification.Policy{
		Checks:         []verification.Check{{ID: "trial-task", Command: []string{"go", "test", "./..."}, Mandatory: true, Covers: []string{"C1"}, Scope: verification.ScopeTask}},
		ProtectedPaths: []string{"acceptance_test.go"}, RunOnlyProtectedPaths: []string{"acceptance_test.go"},
		FunctionalBindingVersion: verification.FunctionalBindingVersion,
		FunctionalBindings: []verification.FunctionalBinding{
			{RequirementID: "FR-01", CheckID: "trial-fr01", TestFile: "acceptance_test.go", TestName: "TestBoolSliceAppendAcceptance"},
			{RequirementID: "FR-02", CheckID: "trial-fr02", TestFile: "acceptance_test.go", TestName: "TestBoolSliceReplaceAcceptance"},
		},
	}
	for _, binding := range policy.FunctionalBindings {
		policy.Checks = append(policy.Checks, verification.Check{ID: binding.CheckID, Command: []string{"go", "test", "-v", "-count=1", "-run", "^" + binding.TestName + "$", "./..."}, Mandatory: true, Covers: []string{"C1"}, Scope: verification.ScopeRun})
	}
	return setupFunctionalReviewFixture(t, root, repo, protected, plan, policy), base, candidate
}
