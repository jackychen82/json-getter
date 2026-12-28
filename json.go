package jsongetter

import (
	"encoding/json"
	"fmt"
	"strings"
)

func GetNodeValue(path string, in []byte) any {
	if path == "" || len(in) == 0 {
		return nil
	}

	input, err := jsonToMap(in)
	if err != nil || input == nil {
		return nil
	}

	paths := strings.Split(path, ".")
	if len(paths) == 1 {
		if v, ok := input[paths[0]]; ok {
			return v
		}
		return nil
	}

	next, ok := input[paths[0]]
	if !ok {
		return nil
	}

	n, err := json.Marshal(next)
	if err != nil {
		return nil
	}

	return GetNodeValue(strings.Join(paths[1:], "."), n)
}

func jsonToMap(in []byte) (map[string]any, error) {
	var out any
	if err := json.Unmarshal(in, &out); err != nil {
		return nil, err
	}

	switch v := out.(type) {
	case map[string]any:
		return v, nil
	case []any:
		m := make(map[string]any, len(v))
		for i, item := range v {
			m[fmt.Sprintf("[%d]", i)] = item
		}
		return m, nil
	}

	// null and scalar values have no children.
	return nil, nil
}
