package core

import "testing"

func TestDestination_Valid(t *testing.T) {
	if !OneDrive.Valid() || !GoogleDrive.Valid() || Provider("dropbox").Valid() {
		t.Fatal("provider validation mismatch")
	}
}
