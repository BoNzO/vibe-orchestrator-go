package contracts

import (
	"bytes"
)

// ExtractJSONDocument isolates the single top-level JSON object in raw
// agent output. Models wrap answers in prose or markdown fences despite
// JSON-only instructions; rejecting that outright turns every stylistic
// deviation into a blocked run. The rule stays fail-closed: the text
// must contain exactly one top-level object, which is returned verbatim
// for the usual schema + strict decoding. Zero objects, unbalanced
// braces, or more than one object (e.g. a plan followed by a second
// document) are rejected, never guessed.
func ExtractJSONDocument(data []byte) ([]byte, error) {
	text := stripFences(data)
	spans := topLevelObjects(text)
	if len(spans) == 0 {
		return nil, FieldError{Path: "$", Reason: "malformed JSON: no JSON document found"}
	}
	if len(spans) > 1 {
		return nil, FieldError{Path: "$", Reason: "multiple JSON documents: answer with a single one"}
	}
	return text[spans[0][0]:spans[0][1]], nil
}

// stripFences removes one layer of markdown code fences. The fence body
// keeps an optional language tag on its own line; a missing closing
// fence is not a fence at all and the text is returned unchanged.
func stripFences(data []byte) []byte {
	trimmed := bytes.TrimSpace(data)
	if !bytes.HasPrefix(trimmed, []byte("```")) {
		return data
	}
	rest := trimmed[3:]
	end := bytes.LastIndex(rest, []byte("```"))
	if end < 0 {
		return data
	}
	body := rest[:end]
	if i := bytes.IndexByte(body, '\n'); i >= 0 {
		body = body[i+1:]
	} else {
		body = body[len(body):]
	}
	return body
}

// topLevelObjects returns the [start, end) spans of every balanced {...}
// object at bracket depth zero, honoring JSON strings and escapes. An
// object nested inside [...] is not top-level: an array-wrapped answer
// is a different document, not a plan.
func topLevelObjects(data []byte) [][2]int {
	var spans [][2]int
	depthCurly, depthSquare := 0, 0
	inString, escaped := false, false
	start := -1
	for i := 0; i < len(data); i++ {
		c := data[i]
		if inString {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '{':
			if depthCurly == 0 && depthSquare == 0 {
				start = i
			}
			depthCurly++
		case '}':
			if depthCurly > 0 {
				depthCurly--
				if depthCurly == 0 && depthSquare == 0 && start >= 0 {
					spans = append(spans, [2]int{start, i + 1})
					start = -1
				}
			}
		case '[':
			depthSquare++
		case ']':
			if depthSquare > 0 {
				depthSquare--
			}
		}
	}
	return spans
}
