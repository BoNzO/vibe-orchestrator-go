// Command m5-generalization loads the frozen held-out structural-variant
// dataset and writes its deterministic report; it never calls a model.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/BoNzO/vibe-boilerplate-go/internal/generalization"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
)

func main() {
	root := flag.String("root", "evals/generalization", "generalization dataset root")
	recipes := flag.String("recipes", "verification-recipes", "recipe root")
	knownPath := flag.String("known-report", "evals/report.json", "hermetic eval report for known reference")
	jsonPath := flag.String("json", "evals/generalization/report.json", "JSON report path")
	mdPath := flag.String("markdown", "evals/generalization/report.md", "Markdown report path")
	flag.Parse()
	ds, err := generalization.Load(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "m5-generalization:", err)
		os.Exit(1)
	}
	lib, err := recipe.Load(*recipes)
	if err != nil {
		fmt.Fprintln(os.Stderr, "m5-generalization:", err)
		os.Exit(1)
	}
	var knownReport struct {
		Total  int `json:"total"`
		Passed int `json:"passed"`
	}
	raw, err := os.ReadFile(*knownPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "m5-generalization:", err)
		os.Exit(1)
	}
	if err := json.Unmarshal(raw, &knownReport); err != nil {
		fmt.Fprintln(os.Stderr, "m5-generalization:", err)
		os.Exit(1)
	}
	rep, err := generalization.BuildReport(ds, lib, generalization.KnownStats{Cases: knownReport.Total, Passed: knownReport.Passed})
	if err != nil {
		fmt.Fprintln(os.Stderr, "m5-generalization:", err)
		os.Exit(1)
	}
	if err := generalization.WriteReport(rep, *jsonPath, *mdPath); err != nil {
		fmt.Fprintln(os.Stderr, "m5-generalization:", err)
		os.Exit(1)
	}
	fmt.Print(rep.Markdown())
	if !rep.OK {
		os.Exit(1)
	}
}
