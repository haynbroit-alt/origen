package origen

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func (manifest *Manifest) UnmarshalJSON(data []byte) error {
	type plain Manifest
	var decoded plain
	allowed := map[string]struct{}{
		"version":   {},
		"claim":     {},
		"variables": {},
		"assertion": {},
		"budget":    {},
	}
	if err := decodeExactObject(data, allowed, &decoded); err != nil {
		return err
	}
	*manifest = Manifest(decoded)
	return nil
}

func (variable *Variable) UnmarshalJSON(data []byte) error {
	type plain Variable
	var decoded plain
	allowed := map[string]struct{}{
		"name":   {},
		"values": {},
	}
	var rawObj struct {
		Values []json.RawMessage `json:"values"`
	}
	if err := decodeExactObject(data, allowed, &rawObj); err != nil {
		return err
	}
	for i, rv := range rawObj.Values {
		if bytes.Equal(bytes.TrimSpace(rv), []byte("null")) {
			return fmt.Errorf("variable value %d must be an integer, not null", i)
		}
	}
	if err := decodeExactObject(data, allowed, &decoded); err != nil {
		return err
	}
	*variable = Variable(decoded)
	return nil
}

var _ json.Unmarshaler = (*Manifest)(nil)
var _ json.Unmarshaler = (*Variable)(nil)
