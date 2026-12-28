package jsongetter

import (
	"encoding/json"
	"strconv"
	"strings"
)

// GetNodeValue returns the value at the dot-separated path in the JSON data,
// or nil if the JSON is invalid or the path does not exist. Array elements are
// addressed as "[index]", e.g. "users.[0].name".
func GetNodeValue(path string, in []byte) any {
	// A trailing dot leaves an empty final segment, which never matches.
	if path == "" || strings.HasSuffix(path, ".") || len(in) == 0 {
		return nil
	}

	var node any
	if err := json.Unmarshal(in, &node); err != nil {
		return nil
	}

	for _, key := range strings.Split(path, ".") {
		var ok bool
		if node, ok = child(node, key); !ok {
			return nil
		}
	}
	return node
}

// child returns the direct child of node identified by a single path segment.
func child(node any, key string) (any, bool) {
	switch v := node.(type) {
	case map[string]any:
		value, ok := v[key]
		return value, ok
	case []any:
		i, ok := parseIndex(key)
		if !ok || i >= len(v) {
			return nil, false
		}
		return v[i], true
	}

	// null and scalar values have no children.
	return nil, false
}

// parseIndex parses an array segment such as "[0]". Only the canonical form is
// accepted, so "[-1]", "[+1]" and "[01]" are rejected.
func parseIndex(key string) (int, bool) {
	if len(key) < 3 || key[0] != '[' || key[len(key)-1] != ']' {
		return 0, false
	}
	digits := key[1 : len(key)-1]
	i, err := strconv.Atoi(digits)
	if err != nil || i < 0 || strconv.Itoa(i) != digits {
		return 0, false
	}
	return i, true
}
