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

	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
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
		for _, name := range []string{"plan", "developer", "review"} {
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
		for _, name := range []string{"plan", "developer", "review"} {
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
// contract ("plan", "developer" or "review"). CLIs materialize these
// next to the workspace so agents can read the file the prompts point
// at; the bytes always match the schemas validation enforces.
func SchemaText(name string) ([]byte, error) {
	switch name {
	case "plan", "developer", "review":
	default:
		return nil, fmt.Errorf("contracts: unknown schema %q", name)
	}
	data, err := schemaFS.ReadFile("schema/" + name + ".schema.json")
	if err != nil {
		return nil, fmt.Errorf("contracts: read %s schema: %w", name, err)
	}
	return data, nil
}

// EnsureSchemas materializes the embedded agent schemas under the
// workspace so prompts can point agents at a readable file. Existing
// stale files are refreshed; the returned map links schema names to
// workspace relative paths. Bytes match what validation enforces.
func EnsureSchemas(workspace string) (map[string]string, error) {
	out := map[string]string{}
	for _, name := range []string{"plan", "developer", "review"} {
		data, err := SchemaText(name)
		if err != nil {
			return nil, err
		}
		rel := filepath.Join(".vibe", "schemas", name+".schema.json")
		full := filepath.Join(workspace, rel)
		if _, err := fsx.Contain(workspace, full); err != nil {
			return nil, err
		}
		existing, err := os.ReadFile(full)
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		if !bytes.Equal(existing, data) {
			if err := fsx.WriteFileAtomic(full, data, 0o600); err != nil {
				return nil, err
			}
		}
		out[name] = rel
	}
	return out, nil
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
