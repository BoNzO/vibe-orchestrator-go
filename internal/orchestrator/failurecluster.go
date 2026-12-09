package orchestrator

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// FailureClusterEntry is one (class, code) bucket of the audit trail.
type FailureClusterEntry struct {
	Class FailureClass `json:"class"`
	Code  string       `json:"code"`
	Count int          `json:"count"`
}

// FailureCluster is the deterministic report over recorded failure
// classifications. Read-only: it never mutates events and never calls a
// model, so the same trail always yields the same report.
type FailureCluster struct {
	Total   int                   `json:"total"`
	Entries []FailureClusterEntry `json:"entries"`
}

// AggregateFailures counts durable failure classifications by class and
// code. Payloads that cannot be decoded are grouped under "unknown" with
// code "undecodable": a corrupt classification is surfaced, never
// dropped.
func AggregateFailures(events []storage.Event) FailureCluster {
	counts := map[FailureClusterEntry]int{}
	report := FailureCluster{}
	for _, e := range events {
		if e.Type != "execution.failure_class" {
			continue
		}
		var f Failure
		if err := json.Unmarshal([]byte(e.Payload), &f); err != nil || f.Class == "" {
			f = Failure{Class: FailureUnknown, Code: "undecodable"}
		}
		if f.Code == "" {
			f.Code = "unclassified"
		}
		report.Total++
		counts[FailureClusterEntry{Class: f.Class, Code: f.Code}]++
	}
	for k, n := range counts {
		k.Count = n
		report.Entries = append(report.Entries, k)
	}
	sort.Slice(report.Entries, func(i, j int) bool {
		if report.Entries[i].Class != report.Entries[j].Class {
			return report.Entries[i].Class < report.Entries[j].Class
		}
		return report.Entries[i].Code < report.Entries[j].Code
	})
	return report
}

// BuildFailureCluster reads the run's audit trail and aggregates it.
func BuildFailureCluster(db *storage.DB, runID string) (FailureCluster, error) {
	events, err := db.ListEventsAfter(context.Background(), db, runID, 0, 0)
	if err != nil {
		return FailureCluster{}, err
	}
	return AggregateFailures(events), nil
}
