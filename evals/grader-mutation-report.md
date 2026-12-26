# M5 grader mutation report

- Corpus fingerprint: `b513efba6f40fcdf009d0aa306c46183f831a46ac9121b3fea71550240730ff0`
- Total: 15; detected: 13; survived: 0; equivalent: 0; not applicable: 2; not covered: 0

| ID | Family | Positive | Negative | Observed | Reason | Status |
|---|---|---|---|---|---|---|
| M01-wrong-diagnostic-code | diagnostic code wrong | true | true | reject | observable diagnostic literal missing from produced output; verdict: got reject, want accept | detected |
| M02-path-relative-not-resolved | absolute/relative path | true | true | reject | logical source name used where a resolved path is required; verdict: got reject, want accept | detected |
| M03-legacy-caller-broken | legacy caller incompatible | true | true | reject | legacy caller input rejected: $: schema violation: jsonschema validation failed with 'schema'
- at '': additional proper… | detected |
| M04-missing-plan-validation | validation missing | true | true | reject | required caller/test outside task scope: internal/api/handlers_test.go; verdict: got reject, want accept | detected |
| M05-wrong-entity-state | update on wrong entity/state | true | true | reject | stale expected count 7 differs from observed 8; verdict: got reject, want accept | detected |
| M06-second-settlement-delete | second delete/settlement accepted | true | true | reject | accounting snapshot mismatch or double charge; verdict: got reject, want accept | detected |
| M07-nonexistent-cli-subcommand | CLI test nonexistent command | true | true | reject | generated test references unregistered CLI subcommand; verdict: got reject, want accept | detected |
| M08-global-local-flag-conflict | global/local flag conflict | true | true | reject | global flag consumed before command dispatch; verdict: got reject, want accept | detected |
| M09-binding-altered | candidate/output/result binding altered | true | true | reject | candidate/output/result cost binding mismatch; verdict: got reject, want settled_observed | detected |
| M10-delivery-without-verification | delivery without valid verification | true | true | reject | runtime artifact digest mismatch; verdict: got reject, want accept | detected |
| M11-approval-without-evidence | approval without evidence | true | true | reject | approval without requirement evidence; verdict: got reject, want accept | detected |
| M12-unknown-treated-observed | unknown cost treated as observed | true | true | reject | candidate/output/result cost binding mismatch; verdict: got reject, want unknown_no_replay | detected |
| M13-replay-uncertain-request | replay of uncertain request | true | true | reject | blind replay after unknown recorded as accepted; verdict: got reject, want unknown_no_replay | detected |
| M14-domain-contamination | execution domain contamination | false | false |  |  | not_applicable |
| M15-wrong-project-recipe | wrong project recipe applied | false | false |  |  | not_applicable |

Not-applicable items are exercised by other hermetic suites, not by this grader corpus; no complete coverage claim is made from this suite alone.
