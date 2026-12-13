package origen

import "encoding/json"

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
	if err := decodeExactObject(data, allowed, &decoded); err != nil {
		return err
	}
	*variable = Variable(decoded)
	return nil
}

var _ json.Unmarshaler = (*Manifest)(nil)
var _ json.Unmarshaler = (*Variable)(nil)
