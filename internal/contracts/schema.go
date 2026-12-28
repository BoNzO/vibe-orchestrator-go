package contracts

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

//go:embed schema/*.json
var schemaFS embed.FS

var (
	compileOnce sync.Once
	compiled    = map[string]*jsonschema.Schema{}
	compileErr  error
)

func schemas() (map[string]*jsonschema.Schema, error) {
	compileOnce.Do(func() {
		c := jsonschema.NewCompiler()
		for _, name := range []string{"plan", "plan-outline", "plan-details", "plan-detail-slots", "developer", "review"} {
			path := "schema/" + name + ".schema.json"
			data, err := schemaFS.ReadFile(path)
			if err != nil {
				compileErr = fmt.Errorf("contracts: read %s: %w", path, err)
				return
			}
			doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
			if err != nil {
				compileErr = fmt.Errorf("contracts: parse %s: %w", path, err)
				return
			}
			if err := c.AddResource(name+".json", doc); err != nil {
				compileErr = fmt.Errorf("contracts: add %s: %w", path, err)
				return
			}
		}
		for _, name := range []string{"plan", "plan-outline", "plan-details", "plan-detail-slots", "developer", "review"} {
			sch, err := c.Compile(name + ".json")
			if err != nil {
				compileErr = fmt.Errorf("contracts: compile %s: %w", name, err)
				return
			}
			compiled[name] = sch
		}
	})
	return compiled, compileErr
}

// SchemaText returns the embedded JSON schema document for one agent
// contract ("plan", "developer" or "review"). Runtimes materialize these
// into a directory outside the worktree (MaterializeSchemas) so agents
// can read the file the prompts point at; the bytes always match the
// schemas validation enforces.
func SchemaText(name string) ([]byte, error) {
	switch name {
	case "plan", "plan-outline", "plan-details", "plan-detail-slots", "developer", "review":
	default:
		return nil, fmt.Errorf("contracts: unknown schema %q", name)
	}
	data, err := schemaFS.ReadFile("schema/" + name + ".schema.json")
	if err != nil {
		return nil, fmt.Errorf("contracts: read %s schema: %w", name, err)
	}
	return data, nil
}

// MaterializeSchemas writes the embedded agent schemas into a fresh
// temporary directory outside the worktree and returns the directory
// plus a name-to-absolute-path map for prompts. Schemas must not live
// under .vibe: the snapshot hashes worktree files, so rewriting them
// mid-run would invalidate an in-flight attempt.
func MaterializeSchemas() (string, map[string]string, error) {
	dir, err := os.MkdirTemp("", "vibe-schemas-*")
	if err != nil {
		return "", nil, fmt.Errorf("contracts: schemas temp dir: %w", err)
	}
	out := map[string]string{}
	for _, name := range []string{"plan", "developer", "review"} {
		data, err := SchemaText(name)
		if err != nil {
			return "", nil, err
		}
		full := filepath.Join(dir, name+".schema.json")
		if err := os.WriteFile(full, data, 0o600); err != nil {
			return "", nil, fmt.Errorf("contracts: write %s schema: %w", name, err)
		}
		out[name] = full
	}
	return dir, out, nil
}

// Numbers decode as float64; the schemas use integer/minimum accordingly.
func checkSchema(name string, data []byte) error {
	schs, err := schemas()
	if err != nil {
		return err
	}
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return FieldError{Path: "$", Reason: "not valid JSON: " + err.Error()}
	}
	if err := schs[name].Validate(v); err != nil {
		return FieldError{Path: "$", Reason: "schema violation: " + err.Error()}
	}
	return nil
}
