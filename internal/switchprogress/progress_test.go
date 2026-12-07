package switchprogress

import "testing"

func TestCancellationBoundary(t *testing.T) {
	Begin()
	defer End()
	if !Cancel() || Advance("commit") == nil {
		t.Fatal("cancelled switch committed")
	}
	Begin()
	if Advance("commit") != nil || Cancel() {
		t.Fatal("interrupted session write")
	}
}
