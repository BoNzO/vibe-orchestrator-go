package contracts

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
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

// checkSchema validates raw JSON against the named embedded schema.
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
