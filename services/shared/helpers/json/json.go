package jsonHelper

import (
	"encoding/json"
	"fmt"
)

// ToJSONString serializes any value into a JSON string
func ToJSONString[T any](v T) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %w", err)
	}
	return string(data), nil
}

// FromJSONString parses a JSON string into the given generic type
func FromJSONString[T any](jsonStr string) (T, error) {
	var result T
	err := json.Unmarshal([]byte(jsonStr), &result)
	if err != nil {
		var zero T
		return zero, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}
	return result, nil
}
