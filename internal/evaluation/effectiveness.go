package evaluation

// EvidenceClass states exactly what kind of evidence a case provides. It is
// deliberately conservative: transcript and decision replay are diagnostic
// evidence, never proof of generative model behavior.
func EvidenceClass(lc LoadedCase) string {
	switch lc.Definition.Kind {
	case "", "transcript":
		return "L1_transcript_replay_diagnostic"
	case "decision", "lifecycle":
		return "L2_policy_decision_replay_diagnostic"
	case "artifact":
		if lc.Definition.Scenario == "provider_state" || lc.Definition.Scenario == "accounting" || lc.Definition.Scenario == "legacy_caller" || lc.Definition.Scenario == "staged_plan" || lc.Definition.Scenario == "sqlite_fixture" || lc.Definition.Scenario == "path_resolution" {
			return "L3_executable_productive_component_fixture"
		}
		return "L3_artifact_contract_fixture"
	default:
		return "L0_unknown"
	}
}
