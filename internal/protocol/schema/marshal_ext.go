// marshal_ext.go holds custom MarshalJSON implementations that extend the
// generated schema types. This file is NOT regenerated; it survives schema
// updates intact.
package schema

import (
	"encoding/json"
)

// MarshalJSON uses the request tags, including newly added optional fields.
func (r ThreadStartParams) MarshalJSON() ([]byte, error) {
	type wire ThreadStartParams
	return json.Marshal(wire(r))
}

// MarshalJSON encodes an empty destination as the required null sectionId.
// The server interprets null as a request to move the thread out of its section.
func (p ThreadSectionMoveParams) MarshalJSON() ([]byte, error) {
	type wire ThreadSectionMoveParams
	var sectionID *string
	if p.SectionID != "" {
		sectionID = &p.SectionID
	}
	return json.Marshal(struct {
		wire
		SectionID *string `json:"sectionId"`
	}{wire(p), sectionID})
}
