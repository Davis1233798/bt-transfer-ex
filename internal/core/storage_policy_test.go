package core

import (
	"errors"
	"testing"
)

func TestCloudDrive_ScratchTTL(t *testing.T) {
	for _, tt := range []struct {
		ttl     string
		wantErr bool
	}{
		{ttl: "24h"},
		{ttl: "1h30m"},
		{ttl: "0"},
		{ttl: "0s"},
		{ttl: "-1h", wantErr: true},
		{ttl: "not-a-duration", wantErr: true},
		{ttl: "", wantErr: true},
	} {
		t.Run(tt.ttl, func(t *testing.T) {
			config := CloudDriveConfig{Provider: OneDrive, RootID: "root-1", ScratchTTL: tt.ttl}
			err := ValidateCloudDrive(config)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidCloudDriveConfig) {
					t.Fatalf("ValidateCloudDrive() = %v, want ErrInvalidCloudDriveConfig", err)
				}
			} else if err != nil {
				t.Fatalf("valid scratch TTL rejected: %v", err)
			}
		})
	}
}

func TestCloudDrive_ValidateCloudDrive(t *testing.T) {
	valid := CloudDriveConfig{Provider: OneDrive, RootID: "root-1", ScratchTTL: "24h"}
	if err := ValidateCloudDrive(valid); err != nil {
		t.Fatalf("valid cloud drive rejected: %v", err)
	}
	for _, config := range []CloudDriveConfig{
		{Provider: Provider("other"), RootID: "root", ScratchTTL: "24h"},
		{Provider: GoogleDrive, ScratchTTL: "24h"},
		{Provider: GoogleDrive, RootID: "root", PersistentLocal: true, ScratchTTL: "24h"},
		{Provider: GoogleDrive, RootID: "root"},
	} {
		if err := ValidateCloudDrive(config); err == nil {
			t.Fatalf("invalid config accepted: %#v", config)
		}
	}
}
