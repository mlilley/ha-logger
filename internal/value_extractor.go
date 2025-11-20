package internal

import (
	"encoding/json"
	"fmt"
	"regexp"
)

// StateClass -> Value Type
// - measurement -> number
// - total_increasing -> number
// - total -> number

var (
	plainMatcher     = regexp.MustCompile(`{\{\s*value\s*\}\}`)
	jsonValueMatcher = regexp.MustCompile(`{\{\s*value_json\.([a-zA-Z0-9_]+)\s*\}\}`)
)

// A ValueExtractor's job is to return a value (as a string)
// from a statusUpdate payload, by applying the value_template.
type ValueExtractor interface {
	ExtractValue(stateUpdate []byte) (interface{}, error)
}

func ValueExtractorFor(valueTemplate string) (ValueExtractor, error) {
	if plainMatcher.MatchString(valueTemplate) {
		return NewPlainValueExtractor(), nil
	}
	if matches := jsonValueMatcher.FindStringSubmatch(valueTemplate); len(matches) > 1 {
		propertyName := matches[1]
		return NewJsonValueExtractor(propertyName), nil
	}
	//return nil, fmt.Errorf("unsupported form '%s'", valueTemplate)
	return nil, nil
}

type PlainValueExtractor struct {
}

func NewPlainValueExtractor() *PlainValueExtractor {
	return &PlainValueExtractor{}
}

func (e *PlainValueExtractor) ExtractValue(stateUpdate []byte) (interface{}, error) {
	return string(stateUpdate), nil
}

type JsonValueExtractor struct {
	Property string
}

func NewJsonValueExtractor(propertyName string) *JsonValueExtractor {
	return &JsonValueExtractor{Property: propertyName}
}

func (e *JsonValueExtractor) ExtractValue(stateUpdate []byte) (interface{}, error) {
	var raw map[string]json.RawMessage
	err := json.Unmarshal(stateUpdate, &raw)
	if err != nil {
		return "", fmt.Errorf("error unmarshalling state update: %w", err)
	}

	var jsonValue interface{}
	err = json.Unmarshal(raw[e.Property], &jsonValue)
	if err != nil {
		return "", fmt.Errorf("error unmarshalling state update property '%s': %w", e.Property, err)
	}

	return jsonValue, nil
}
