package orchestrator

import (
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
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
