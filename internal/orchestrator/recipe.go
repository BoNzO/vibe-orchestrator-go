package orchestrator

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// appendRecipePrompt composes the embedded checksum-verified recipe section
// into a productive prompt. Missing, altered or incompatible recipe data fails
// closed instead of silently dropping project constraints.
func appendRecipePrompt(base, role, project string) (string, error) {
	lib, err := recipe.Default()
	if err != nil {
		return "", err
	}
	out, _, err := lib.ExtendPrompt(base, role, project)
	if err != nil {
		return "", err
	}
	return out, nil
}

// BuildPlannerPromptProject renders the productive planner prompt for a
// project, appending the applicable recipe exactly once.
func BuildPlannerPromptProject(project, prdPath, schemaRef string, reqIDs []string, extra string) (string, error) {
	return appendRecipePrompt(BuildPlannerPrompt(prdPath, schemaRef, reqIDs, extra), "planner", project)
}

func BuildPlanOutlinePromptProject(project, prdPath, schemaRef string, reqIDs []string, extra string) (string, error) {
	return appendRecipePrompt(BuildPlanOutlinePrompt(prdPath, schemaRef, reqIDs, extra), "planner", project)
}

func BuildPlanDetailsPromptProject(project, prdPath, schemaRef, outlinePath string, taskIDs []string, extra string) (string, error) {
	return appendRecipePrompt(BuildPlanDetailsPrompt(prdPath, schemaRef, outlinePath, taskIDs, extra), "planner", project)
}

// BuildTaskPromptFeedbackWithRequirementsProject renders the productive
// developer prompt for a project, preserving mapped requirements, rework
// feedback and expected-file scope.
func BuildTaskPromptFeedbackWithRequirementsProject(project string, task contracts.PlanTask, requirements []contracts.Requirement, schemaRef, variant string, feedback []TaskReviewFeedback) (string, error) {
	return appendRecipePrompt(BuildTaskPromptFeedbackWithRequirements(task, requirements, schemaRef, variant, feedback), "developer", project)
}

func BuildReviewPromptProject(project string, task contracts.PlanTask, scope []string, gateSummary, schemaRef, taskRef string) (string, error) {
	return appendRecipePrompt(BuildReviewPrompt(task, scope, gateSummary, schemaRef, taskRef), "reviewer", project)
}

func BuildSupervisorPromptProject(project string, task contracts.PlanTask, scope []string, gateSummary, priorFindings, schemaRef, taskRef string) (string, error) {
	return appendRecipePrompt(BuildSupervisorPrompt(task, scope, gateSummary, priorFindings, schemaRef, taskRef), "reviewer", project)
}

// offlineInvocationMessage returns the owner-configured trusted project message
// persisted for an offline run, or "" for non-offline runs.
func offlineInvocationMessage(ctx context.Context, db *storage.DB, runID string) (string, error) {
	if db == nil {
		return "", nil
	}
	var message string
	err := db.QueryRowContext(ctx, `SELECT message FROM offline_run_invocations WHERE run_id=?`, runID).Scan(&message)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return message, nil
}

// ValidatePlanPromptFeasibility checks a proposed plan against the same
// productive prompt composers and recipe budgets used by execution, so an
// approved plan cannot fail deterministically on prompt budget at attempt
// launch. Mandatory overflow fails closed with a structured error; nothing is
// truncated.
func ValidatePlanPromptFeasibility(ctx context.Context, db *storage.DB, runID, project string, plan contracts.Plan) error {
	message, err := offlineInvocationMessage(ctx, db, runID)
	if err != nil {
		return fmt.Errorf("load offline invocation message: %w", err)
	}
	return validatePlanPromptFeasibilityWithMessage(project, plan, message)
}

func validatePlanPromptFeasibilityWithMessage(project string, plan contracts.Plan, offlineMessage string) error {
	for _, task := range plan.Tasks {
		if _, _, err := BuildOfflineTaskPromptMeasured(project, task, plan.Requirements, nil, offlineMessage); err != nil {
			return fmt.Errorf("task %s offline developer prompt: %w", task.ID, err)
		}
		if _, _, err := BuildTaskPromptProjectMeasured(project, task, plan.Requirements, "plan.json", PromptVariantStandard, nil); err != nil {
			return fmt.Errorf("task %s standard developer prompt: %w", task.ID, err)
		}
		if _, err := BuildReviewPromptProject(project, task, task.ExpectedFiles, "", "review.json", task.ID); err != nil {
			return fmt.Errorf("task %s reviewer prompt: %w", task.ID, err)
		}
		if _, err := BuildSupervisorPromptProject(project, task, task.ExpectedFiles, "", "[]", "review.json", task.ID); err != nil {
			return fmt.Errorf("task %s supervisor prompt: %w", task.ID, err)
		}
	}
	return nil
}
