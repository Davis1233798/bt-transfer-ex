package core

import "testing"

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
