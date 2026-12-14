package roles

import (
	"encoding/json"
	"fmt"

	"github.com/Autumn-27/norma/tool"
)

// schema helpers: minimal JSON-schema builders for tool.Spec.Schema
// (validated by the Norma harness via tool.ValidateInput).

func obj(props map[string]any, required ...string) map[string]any {
	s := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func str(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

func integer(desc string) map[string]any {
	return map[string]any{"type": "integer", "description": desc}
}

func intArray(desc string) map[string]any {
	return map[string]any{"type": "array", "description": desc, "items": map[string]any{"type": "integer"}}
}

func strArray(desc string) map[string]any {
	return map[string]any{"type": "array", "description": desc, "items": map[string]any{"type": "string"}}
}

func jsonText(v any) tool.Result {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return toolErrf("internal: %v", err)
	}
	return tool.Text(string(b))
}

func decode(in json.RawMessage, v any) error {
	if err := json.Unmarshal(in, v); err != nil {
		return fmt.Errorf("invalid input: %w", err)
	}
	return nil
}

// toolErrf is tool.Errorf with fmt support (Norma's Errorf takes a plain string).
func toolErrf(format string, args ...any) tool.Result {
	return tool.Errorf(fmt.Sprintf(format, args...))
}
