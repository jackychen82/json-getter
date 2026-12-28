package jsongetter

import (
	"reflect"
	"strings"
	"testing"
)

func TestGetNodeValue(t *testing.T) {
	type testCase struct {
		name         string
		path         string
		input        []byte
		expected     interface{}
		expectedType reflect.Kind
	}

	tests := []testCase{
		{
			name:     "Simple Path",
			path:     "name",
			input:    []byte(`{"name": "John"}`),
			expected: "John",
		},
		{
			name:     "Nested Path",
			path:     "info.address.city",
			input:    []byte(`{"info": {"address": {"city": "New York"}}}`),
			expected: "New York",
		},
		{
			name:     "Array Path",
			path:     "users.[0].name",
			input:    []byte(`{"users": [{"name": "Alice"}, {"name": "Bob"}]}`),
			expected: "Alice",
		},
		{
			name:     "Array Path 2",
			path:     "[1].name",
			input:    []byte(`[{"name": "Alice"}, {"name": "Bob"}, {"name": "Charlie"}]`),
			expected: "Bob",
		},
		{
			name:     "Boolean Path",
			path:     "info.boolean",
			input:    []byte(`{"info": {"boolean": false}}`),
			expected: false,
		},
		{
			name:     "Number Path",
			path:     "info.number",
			input:    []byte(`{"info": {"number": 2}}`),
			expected: float64(2),
		},
		{
			name:         "Invalid Path",
			path:         "info.address.city",
			input:        []byte(`{"info": {"address": "not an object"}}`),
			expected:     nil,
			expectedType: reflect.Invalid,
		},
		{
			name:     "Null Value",
			path:     "info",
			input:    []byte(`{"info": null}`),
			expected: nil,
		},
		{
			name:     "Path Through Null",
			path:     "info.address",
			input:    []byte(`{"info": null}`),
			expected: nil,
		},
		{
			name:     "Null Root",
			path:     "info",
			input:    []byte(`null`),
			expected: nil,
		},
		{
			name:     "Array Index Out Of Range",
			path:     "users.[5]",
			input:    []byte(`{"users": ["Alice"]}`),
			expected: nil,
		},
		{
			name:     "Nested Arrays",
			path:     "[1].[0]",
			input:    []byte(`[[1], [2]]`),
			expected: float64(2),
		},
		{
			name:     "Non-Canonical Array Index",
			path:     "[01]",
			input:    []byte(`[1, 2]`),
			expected: nil,
		},
		{
			name:     "Negative Array Index",
			path:     "[-1]",
			input:    []byte(`[1, 2]`),
			expected: nil,
		},
		{
			name:     "Bracketed Object Key",
			path:     "a.[0]",
			input:    []byte(`{"a": {"[0]": "x"}}`),
			expected: "x",
		},
		{
			name:     "Trailing Dot",
			path:     "a.",
			input:    []byte(`{"a": {"": 1}}`),
			expected: nil,
		},
		{
			name:     "Malformed JSON",
			path:     "info",
			input:    []byte(`{"info":`),
			expected: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := GetNodeValue(tc.path, tc.input)
			if !reflect.DeepEqual(result, tc.expected) {
				t.Errorf("Expected result %v, but got %v", tc.expected, result)
			}

			if tc.expectedType != reflect.Invalid {
				resultType := reflect.TypeOf(result).Kind()
				if resultType != tc.expectedType {
					t.Errorf("Expected result type %v, but got %v", tc.expectedType, resultType)
				}
			}
		})
	}
}

func BenchmarkGetNodeValue(b *testing.B) {
	items := strings.Repeat(`{"name": "Alice", "tags": ["x", "y"]},`, 1000)
	input := []byte(`{"a": {"b": {"c": {"users": [` + items + `{"name": "Bob"}]}}}}`)

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if got := GetNodeValue("a.b.c.users.[1000].name", input); got != "Bob" {
			b.Fatalf("Expected Bob, but got %v", got)
		}
	}
}
