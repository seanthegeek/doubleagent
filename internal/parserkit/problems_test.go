package parserkit

import "testing"

func TestNotObjectRecordNamesThePosition(t *testing.T) {
	if got, want := NotObjectRecord(3), "unparseable record 3 (not a JSON object)"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
