package contracts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// DecodePlanDetailSlots converts fixed retry fields to ordered criteria.
// Revalidate the canonical document before either controller accepts it.
func DecodePlanDetailSlots(data []byte) (PlanTaskDetails, error) {
	var result PlanTaskDetails
	doc, err := ExtractJSONDocument(data)
	if err != nil {
		return result, err
	}
	if err = checkSchema("plan-detail-slots", doc); err != nil {
		return result, err
	}
	if err = uniqueSlotFields(doc); err != nil {
		return result, err
	}
	var wire struct {
		Version int `json:"schema_version"`
		Tasks   []struct {
			ID          string            `json:"id"`
			Description string            `json:"description"`
			Slots       map[string]string `json:"acceptance_criteria"`
		} `json:"tasks"`
	}
	if err = strictDecode(doc, &wire); err != nil {
		return result, err
	}
	result.SchemaVersion = wire.Version
	for i, t := range wire.Tasks {
		task := PlanTaskDetail{ID: t.ID, Description: t.Description}
		for _, key := range []string{"first", "second", "third", "fourth"} {
			value, ok := t.Slots[key]
			if !ok {
				break
			}
			task.AcceptanceCriteria = append(task.AcceptanceCriteria, value)
		}
		if len(task.AcceptanceCriteria) != len(t.Slots) {
			return PlanTaskDetails{}, fmt.Errorf("/tasks/%d/acceptance_criteria: missing intermediate slot", i)
		}
		result.Tasks = append(result.Tasks, task)
	}
	canonical, err := json.Marshal(result)
	if err != nil {
		return PlanTaskDetails{}, err
	}
	return DecodePlanTaskDetails(canonical)
}

// The schema has already checked JSON syntax. Reject repeated object keys
// before decoding maps, where the last value would silently replace a check.
func uniqueSlotFields(doc []byte) error {
	d := json.NewDecoder(bytes.NewReader(doc))
	var objects []map[string]bool
	for {
		token, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch token {
		case json.Delim('{'):
			objects = append(objects, map[string]bool{})
		case json.Delim('}'):
			objects = objects[:len(objects)-1]
		default:
			key, ok := token.(string)
			if !ok || len(objects) == 0 {
				continue
			}
			rest := bytes.TrimSpace(doc[d.InputOffset():])
			if len(rest) == 0 || rest[0] != ':' {
				continue
			}
			fields := objects[len(objects)-1]
			if fields[key] {
				return fmt.Errorf("duplicate planner retry field")
			}
			fields[key] = true
		}
	}
}
