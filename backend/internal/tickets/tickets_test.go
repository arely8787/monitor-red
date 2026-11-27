package tickets

import (
	"encoding/json"
	"testing"
)

func TestAssignmentPatchDistinguishesClearFromOmission(t *testing.T) {
	for _, tc := range []struct {
		body    string
		present bool
		wantID  int64
		valid   bool
	}{
		{`{"titulo":"Cambiar"}`, false, 0, true},
		{`{"asignadoA":null}`, true, 0, true},
		{`{"asignadoA":17}`, true, 17, true},
		{`{"asignadoA":0}`, true, 0, false},
		{`{"estado":"Resuelto"}`, false, 0, false},
		{`{}`, false, 0, false},
	} {
		var patch Changes
		if err := json.Unmarshal([]byte(tc.body), &patch); err != nil {
			t.Fatal(err)
		}
		if patch.Assignment.Present != tc.present || (patch.Validate() == nil) != tc.valid {
			t.Fatalf("unexpected patch for %s", tc.body)
		}
		if tc.wantID > 0 && (patch.Assignment.ID == nil || *patch.Assignment.ID != tc.wantID) {
			t.Fatalf("unexpected assignee for %s", tc.body)
		}
		if tc.body == `{"asignadoA":null}` && patch.Assignment.ID != nil {
			t.Fatal("null did not clear the assignee")
		}
	}
}
