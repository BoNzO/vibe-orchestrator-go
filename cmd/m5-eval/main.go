// Command m5-eval is the offline sanitized failure-corpus importer and
// hermetic evaluation reporter. It never calls a model or provider.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/BoNzO/vibe-boilerplate-go/internal/evaluation"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "m5-eval:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: m5-eval <import|report> [flags]")
	}
	switch args[0] {
	case "import":
		return runImport(args[1:])
	case "report":
		return runReport(args[1:])
	case "mutations":
		return runMutations(args[1:])
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runImport(args []string) error {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	source := fs.String("source", "", "sanitized import source JSON (read-only)")
	catalog := fs.String("catalog", "", "failure catalog JSON (read-only)")
	out := fs.String("out", "", "output corpus root")
	manifest := fs.String("manifest", "", "manifest to merge imported records into")
	previewOnly := fs.Bool("preview", false, "print deterministic preview without writing")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *source == "" || *catalog == "" {
		return fmt.Errorf("--source and --catalog are required")
	}
	if *previewOnly {
		preview, err := evaluation.PreviewImport(*source, *catalog)
		if err != nil {
			return err
		}
		raw, err := json.MarshalIndent(preview, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(raw))
		return nil
	}
	if *out == "" || *manifest == "" {
		return fmt.Errorf("--out and --manifest are required unless --preview is set")
	}
	records, err := evaluation.Import(*source, *catalog, *out)
	if err != nil {
		return err
	}
	var src struct {
		CorpusVersion string `json:"corpus_version"`
	}
	raw, err := os.ReadFile(*source)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &src); err != nil {
		return err
	}
	m := evaluation.Manifest{Version: 1, CorpusVersion: src.CorpusVersion}
	if existing, err := os.ReadFile(*manifest); err == nil {
		if err := json.Unmarshal(existing, &m); err != nil {
			return fmt.Errorf("existing manifest: %w", err)
		}
		if m.Version != 1 {
			return fmt.Errorf("unsupported manifest version %d", m.Version)
		}
	}
	if m.CorpusVersion == "" {
		m.CorpusVersion = src.CorpusVersion
	}
	imported := map[string]bool{}
	for _, r := range records {
		imported[r.ID] = true
	}
	merged := make([]evaluation.CaseRecord, 0, len(m.Cases)+len(records))
	for _, r := range m.Cases {
		if !imported[r.ID] {
			merged = append(merged, r)
		}
	}
	merged = append(merged, records...)
	sort.Slice(merged, func(i, j int) bool { return merged[i].ID < merged[j].ID })
	m.Cases = merged
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*manifest), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(*manifest, append(data, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("imported %d cases; manifest now has %d cases\n", len(records), len(m.Cases))
	return nil
}

func runReport(args []string) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	corpusRoot := fs.String("corpus", "evals", "corpus root")
	baselinePath := fs.String("baseline", "evals/baseline.json", "baseline.json")
	jsonPath := fs.String("json", "", "machine-readable report output")
	markdownPath := fs.String("markdown", "", "human-readable report output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	corpus, err := evaluation.Load(*corpusRoot)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(*baselinePath)
	if err != nil {
		return err
	}
	var baseline struct {
		Version int               `json:"version"`
		Cases   map[string]string `json:"cases"`
	}
	if err := json.Unmarshal(raw, &baseline); err != nil {
		return err
	}
	if baseline.Version != 1 || baseline.Cases == nil {
		return fmt.Errorf("invalid baseline")
	}
	report := evaluation.BuildReport(corpus, baseline.Cases)
	if err := evaluation.WriteReport(report, *jsonPath, *markdownPath); err != nil {
		return err
	}
	fmt.Print(report.Markdown())
	if !report.OK {
		return fmt.Errorf("evaluation report is not OK")
	}
	return nil
}

func runMutations(args []string) error {
	fs := flag.NewFlagSet("mutations", flag.ContinueOnError)
	corpusRoot := fs.String("corpus", "evals", "corpus root")
	jsonPath := fs.String("json", "", "machine-readable mutation report")
	markdownPath := fs.String("markdown", "", "human-readable mutation report")
	if err := fs.Parse(args); err != nil {
		return err
	}
	report, err := evaluation.BuildMutationReport(*corpusRoot)
	if err != nil {
		return err
	}
	if err := evaluation.WriteMutationReport(report, *jsonPath, *markdownPath); err != nil {
		return err
	}
	fmt.Print(report.Markdown())
	if report.Survived != 0 || report.NotCovered != 0 || report.Detected != 13 {
		return fmt.Errorf("mutation suite incomplete: detected=%d survived=%d not_covered=%d", report.Detected, report.Survived, report.NotCovered)
	}
	return nil
}
