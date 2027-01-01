package contracts_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

const strictReviewDoc = `{"schema_version":1,"task_id":"t1","verdict":"APPROVE","findings":[],"requirement_evidence":{"FR-01":"TestProof"},"rationale":"clean"}`

func TestReviewStrictSingleObject(t *testing.T) {
	for name, input := range map[string][]byte{
		"bare":       []byte(strictReviewDoc),
		"whitespace": []byte(" \n\t" + strictReviewDoc + "\n "),
		"fragmented": []byte(strictReviewDoc),
	} {
		if _, err := contracts.DecodeReviewStrict(input); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := contracts.DecodeReviewStrict([]byte(strictReviewDoc)); err != nil {
		t.Fatal(err)
	}
}

func TestReviewStrictSingleFence(t *testing.T) {
	for name, input := range map[string]string{
		"plain": "```\n" + strictReviewDoc + "\n```",
		"json":  "```json\n" + strictReviewDoc + "\n```",
		"outer": " \n```json\n" + strictReviewDoc + "\n```\n ",
	} {
		if _, err := contracts.DecodeReviewStrict([]byte(input)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestReviewRejectsTrailingText(t *testing.T) {
	if _, err := contracts.DecodeReviewStrict([]byte(strictReviewDoc + " APPROVE")); err == nil {
		t.Fatal("trailing explanatory text must be rejected")
	}
}

func TestReviewRejectsMultipleDocuments(t *testing.T) {
	if _, err := contracts.DecodeReviewStrict([]byte(strictReviewDoc + strictReviewDoc)); err == nil {
		t.Fatal("multiple documents must be rejected")
	}
}

func TestReviewRejectsTruncatedSecondDocument(t *testing.T) {
	if _, err := contracts.DecodeReviewStrict([]byte(strictReviewDoc + `{"verdict":"REWORK"`)); err == nil {
		t.Fatal("truncated second document must be rejected")
	}
}

func TestReviewRejectsTrailingJSONValues(t *testing.T) {
	for _, tail := range []string{"[]", "null", "false", `"x"`, "1"} {
		if _, err := contracts.DecodeReviewStrict([]byte(strictReviewDoc + tail)); err == nil {
			t.Errorf("tail %s must be rejected", tail)
		}
	}
}

func TestReviewRejectsDuplicateVerdict(t *testing.T) {
	dup := `{"schema_version":1,"task_id":"t1","verdict":"REWORK","verdict":"APPROVE","findings":[],"requirement_evidence":{},"rationale":"x"}`
	if _, err := contracts.DecodeReviewStrict([]byte(dup)); err == nil {
		t.Fatal("duplicate verdict must be rejected")
	}
}

func TestReviewRejectsNestedDuplicateKeys(t *testing.T) {
	dup := `{"schema_version":1,"task_id":"t1","verdict":"APPROVE","findings":[{"severity":"major","file":"a.go","scenario":"x","scenario":"y","remediation":"fix"}],"requirement_evidence":{"FR-01":"a","FR-01":"b"},"rationale":"x"}`
	if _, err := contracts.DecodeReviewStrict([]byte(dup)); err == nil {
		t.Fatal("nested duplicate keys must be rejected")
	}
}

func TestReviewRejectsEscapedDuplicateKeys(t *testing.T) {
	dup := `{"schema_version":1,"task_id":"t1","verdict":"REWORK","\u0076erdict":"APPROVE","findings":[],"requirement_evidence":{},"rationale":"x"}`
	if _, err := contracts.DecodeReviewStrict([]byte(dup)); err == nil {
		t.Fatal("escaped duplicate key must be rejected")
	}
}

func TestReviewRejectsInvalidEnvelope(t *testing.T) {
	cases := map[string]string{
		"multiple fences":  "```json\n" + strictReviewDoc + "\n```\n```json\n" + strictReviewDoc + "\n```",
		"external text":    "prefix\n```json\n" + strictReviewDoc + "\n```",
		"text after fence": "```json\n" + strictReviewDoc + "\n```\ntrailing",
		"unclosed fence":   "```json\n" + strictReviewDoc,
		"invalid utf8":     string([]byte{0xff, '{'}),
		"empty":            " \n\t",
		"truncated doc":    strings.TrimSuffix(strictReviewDoc, "}"),
		"array root":       "[" + strictReviewDoc + "]",
		"scalar root":      `"APPROVE"`,
		"unknown field":    strings.Replace(strictReviewDoc, `"rationale"`, `"extra":1,"rationale"`, 1),
		"schema missing":   `{"schema_version":1,"task_id":"t1","verdict":"APPROVE","findings":[],"rationale":"x"}`,
	}
	for name, input := range cases {
		if _, err := contracts.DecodeReviewStrict([]byte(input)); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}
