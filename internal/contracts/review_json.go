package contracts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ReviewDecodeKind classifies why a review answer was rejected. The class is
// produced while the raw document evidence is still available; callers never
// infer it by searching rendered model text.
type ReviewDecodeKind string

const (
	ReviewErrorFormat    ReviewDecodeKind = "format_invalid"
	ReviewErrorAmbiguous ReviewDecodeKind = "ambiguous"
	ReviewErrorSchema    ReviewDecodeKind = "schema_invalid"
)

// ReviewDecodeError carries the deterministic parser classification.
type ReviewDecodeError struct {
	Kind   ReviewDecodeKind
	Reason string
}

func (e *ReviewDecodeError) Error() string {
	return "review " + string(e.Kind) + ": " + e.Reason
}

// ReviewErrorKind returns the parser classification for err, if any.
func ReviewErrorKind(err error) (ReviewDecodeKind, bool) {
	var de *ReviewDecodeError
	if errors.As(err, &de) {
		return de.Kind, true
	}
	return "", false
}

// DecodeReviewStrict accepts exactly one complete review JSON object, either
// bare or wrapped in one plain/json Markdown fence, with only surrounding
// whitespace. It rejects duplicate keys at any depth before schema decoding.
func DecodeReviewStrict(data []byte) (Review, error) {
	var r Review
	doc, err := strictReviewDocument(data)
	if err != nil {
		return r, err
	}
	if err := checkSchema("review", doc); err != nil {
		return r, &ReviewDecodeError{Kind: ReviewErrorSchema, Reason: err.Error()}
	}
	if err := strictDecode(doc, &r); err != nil {
		return r, &ReviewDecodeError{Kind: ReviewErrorSchema, Reason: err.Error()}
	}
	if err := ValidateReview(r); err != nil {
		return r, &ReviewDecodeError{Kind: ReviewErrorSchema, Reason: err.Error()}
	}
	return r, nil
}

func strictReviewDocument(data []byte) ([]byte, error) {
	if !utf8.Valid(data) {
		return nil, &ReviewDecodeError{Kind: ReviewErrorFormat, Reason: "invalid UTF-8"}
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, &ReviewDecodeError{Kind: ReviewErrorFormat, Reason: "empty document"}
	}
	doc := trimmed
	if bytes.HasPrefix(trimmed, []byte("```")) {
		if bytes.Count(trimmed, []byte("```")) > 2 {
			return nil, &ReviewDecodeError{Kind: ReviewErrorAmbiguous, Reason: "multiple review fences"}
		}
		lines := bytes.Split(trimmed, []byte("\n"))
		first := strings.TrimSuffix(string(lines[0]), "\r")
		if first != "```" && first != "```json" {
			return nil, &ReviewDecodeError{Kind: ReviewErrorFormat, Reason: "invalid opening fence"}
		}
		if len(lines) < 3 {
			return nil, &ReviewDecodeError{Kind: ReviewErrorFormat, Reason: "incomplete fence"}
		}
		last := strings.TrimSuffix(string(lines[len(lines)-1]), "\r")
		if last != "```" {
			return nil, &ReviewDecodeError{Kind: ReviewErrorAmbiguous, Reason: "missing closing fence or external content"}
		}
		body := bytes.Join(lines[1:len(lines)-1], []byte("\n"))
		if len(bytes.TrimSpace(body)) == 0 || bytes.Contains(body, []byte("```")) {
			return nil, &ReviewDecodeError{Kind: ReviewErrorFormat, Reason: "invalid fenced content"}
		}
		doc = bytes.TrimSpace(body)
	}
	if !bytes.HasPrefix(doc, []byte("{")) {
		return nil, &ReviewDecodeError{Kind: ReviewErrorFormat, Reason: "expected a single JSON object"}
	}
	dec := json.NewDecoder(bytes.NewReader(doc))
	dec.UseNumber()
	kind, reason, err := scanReviewValue(dec, true)
	if err != nil {
		return nil, &ReviewDecodeError{Kind: kind, Reason: reason + ": " + err.Error()}
	}
	rest := bytes.TrimSpace(doc[dec.InputOffset():])
	if len(rest) != 0 {
		return nil, &ReviewDecodeError{Kind: ReviewErrorAmbiguous, Reason: "trailing content after review object"}
	}
	return doc, nil
}

func scanReviewValue(dec *json.Decoder, root bool) (ReviewDecodeKind, string, error) {
	tok, err := dec.Token()
	if err != nil {
		return ReviewErrorFormat, "malformed JSON", err
	}
	switch v := tok.(type) {
	case json.Delim:
		switch v {
		case '{':
			if err := scanReviewObject(dec); err != nil {
				if errors.Is(err, errReviewDuplicateKey) {
					return ReviewErrorAmbiguous, "duplicate object key", err
				}
				return ReviewErrorFormat, "malformed JSON object", err
			}
			return ReviewErrorFormat, "", nil
		case '[':
			if root {
				return ReviewErrorFormat, "expected a single JSON object", errors.New("array root")
			}
			if err := scanReviewArray(dec); err != nil {
				if errors.Is(err, errReviewDuplicateKey) {
					return ReviewErrorAmbiguous, "duplicate object key", err
				}
				return ReviewErrorFormat, "malformed JSON array", err
			}
			return ReviewErrorFormat, "", nil
		default:
			return ReviewErrorFormat, "unexpected delimiter", fmt.Errorf("delimiter %q", v)
		}
	default:
		if root {
			return ReviewErrorFormat, "expected a single JSON object", errors.New("scalar root")
		}
		return ReviewErrorFormat, "", nil
	}
}

var errReviewDuplicateKey = errors.New("duplicate JSON object key")

func scanReviewObject(dec *json.Decoder) error {
	seen := map[string]bool{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := tok.(string)
		if !ok {
			return errors.New("object key is not a string")
		}
		if seen[key] {
			return errReviewDuplicateKey
		}
		seen[key] = true
		if _, _, err := scanReviewValue(dec, false); err != nil {
			return err
		}
	}
	_, err := dec.Token()
	if err != nil {
		return err
	}
	return nil
}

func scanReviewArray(dec *json.Decoder) error {
	for dec.More() {
		if _, _, err := scanReviewValue(dec, false); err != nil {
			return err
		}
	}
	_, err := dec.Token()
	if err != nil {
		return err
	}
	return nil
}

// ValidateJSONObject rejects duplicate keys recursively and trailing data before
// any caller can lose information by decoding into a map.
func ValidateJSONObject(raw []byte) error {
	if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
		return errors.New("expected JSON object")
	}
	_, err := strictReviewDocument(raw)
	return err
}
