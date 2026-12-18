package actions

import (
	"encoding/json"
	"testing"
)

func TestAtomicRecordInternalField(t *testing.T) {
	record := AtomicRecord{Value: 1, PrimaryKey: "id", Fields: []AtomicField{
		{Name: "status", Value: AtomicString("saved")},
		{Name: "audience", Value: AtomicValue{Ints: []int64{2, 3}}, Internal: true},
	}}
	body, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		t.Fatal(err)
	}
	if _, found := fields["audience"]; found || string(fields["status"]) != `"saved"` {
		t.Fatalf("unexpected public fields: %s", body)
	}
	if audience, ok := record.Field("audience"); !ok || len(audience.Ints) != 2 {
		t.Fatal("publisher must still see the audience")
	}
}
