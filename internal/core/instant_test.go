package core

import "testing"

func TestInstant_DecideTransfer(t *testing.T) {
	cases := []struct {
		name       string
		entry      CatalogueEntry
		authorized bool
		want       TransferMode
	}{
		{"complete authorized content", CatalogueEntry{true, true, true}, true, InstantReuse},
		{"incomplete content", CatalogueEntry{false, true, true}, true, DownloadNeeded},
		{"manifest mismatch", CatalogueEntry{true, true, false}, true, DownloadNeeded},
		{"unauthorized content", CatalogueEntry{true, true, true}, false, DownloadNeeded},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DecideTransfer(tc.entry, tc.authorized); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}
