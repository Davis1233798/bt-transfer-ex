package core

import "testing"

func TestSource_ParseMagnetInfoHash(t *testing.T) {
	hash, err := ParseMagnetInfoHash("magnet:?dn=example&xt=urn:btih:ABC123")
	if err != nil || hash != "abc123" {
		t.Fatalf("hash=%q err=%v", hash, err)
	}
	if _, err := ParseMagnetInfoHash("magnet:?xt=urn:btih:"); err == nil {
		t.Fatal("empty infohash accepted")
	}
	if _, err := ParseMagnetInfoHash("https://example.test"); err == nil {
		t.Fatal("invalid source accepted")
	}
}
