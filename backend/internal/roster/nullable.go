package roster

import "encoding/json"

// NullableUint is an optional JSON field that can tell an omitted key apart from an explicit null.
//
//	omitted        -> Set == false
//	"key": null    -> Set == true, Value == nil
//	"key": 3       -> Set == true, Value == &3
type NullableUint struct {
	Set   bool
	Value *uint
}

func (n *NullableUint) UnmarshalJSON(data []byte) error {
	n.Set = true
	if string(data) == "null" {
		n.Value = nil
		return nil
	}
	return json.Unmarshal(data, &n.Value)
}

func (n NullableUint) MarshalJSON() ([]byte, error) {
	return json.Marshal(n.Value)
}
