package engine

import "encoding/json"

// jsonMarshal wraps json.Marshal so the engine files that only need the
// serializer do not each repeat the import.
func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }
