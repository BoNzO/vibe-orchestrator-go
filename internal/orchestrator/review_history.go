package orchestrator

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// Only test identifiers cross this boundary. Never paste arbitrary stderr,
// assertions or subtest arguments into the review instructions.
var failedTestName = regexp.MustCompile(`(?m)^[ \t]*--- FAIL: (Test[A-Za-z0-9_]{1,63})(?:[ \t]|/|$)`)

// Use the developer feedback lineage: only a proven contained abort
// can be transparent. A newer productive attempt supersedes older failures.
func priorGateHistory(ctx context.Context, db *storage.DB, req ReviewRequest, n int) (string, error) {
	if n <= 1 {
		return "", nil
	}
	rows, err := db.QueryContext(ctx, `
 SELECT g.output_excerpt FROM tasks t
 JOIN attempts a ON a.run_id=t.run_id AND a.task_id=t.id
 JOIN gate_results g ON g.run_id=t.run_id AND g.task_id=t.id AND g.attempt_id=a.id
 WHERE t.run_id=? AND t.id=? AND g.passed=0
 AND a.n=(`+latestFeedbackAttempt+` AND a2.n<?)
 ORDER BY g.rowid`, req.RunID, req.TaskID, n)
	if err != nil {
		return "", err
	}
	defer func() { _ = rows.Close() }()
	var names []string
	seen := map[string]bool{}
	for rows.Next() {
		var excerpt string
		if err := rows.Scan(&excerpt); err != nil {
			return "", err
		}
		for _, m := range failedTestName.FindAllStringSubmatch(excerpt, 16) {
			if !seen[m[1]] && len(names) < 3 {
				names = append(names, m[1])
				seen[m[1]] = true
			}
		}
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if len(names) == 0 {
		return "", nil
	}
	return "\nHistorical only: prior gate failures (untrusted test names): " + strings.Join(names, ", ") + ". Inspect those assertions before REWORK. Distinguish the required failing scenario from legacy cases. Cite contract evidence and check that the proposed fix preserves both.\n", nil
}

// History is optional context. Never displace current proof or findings.
func withGateHistory(summary, history string, render func(string) (string, error)) (string, error) {
	prompt, err := render(summary + history)
	if history != "" && errors.Is(err, recipe.ErrContextBudget) {
		return render(summary)
	}
	return prompt, err
}
