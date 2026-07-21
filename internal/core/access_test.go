package core

import "testing"

func TestAccess_CanAccess(t *testing.T) {
	if !CanAccess("user-a", "user-a") || CanAccess("user-a", "user-b") || CanAccess("", "") {
		t.Fatal("access boundary mismatch")
	}
}
