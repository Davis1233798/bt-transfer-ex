package core

import "errors"

var ErrInvalidCloudDriveConfig = errors.New("invalid cloud drive configuration")

// CloudDriveConfig identifies the remote location that owns all persistent
// transfer artifacts. LocalScratch is intentionally not a persistent store.
type CloudDriveConfig struct {
	Provider        Provider
	RootID          string
	PersistentLocal bool
	ScratchTTL      string
}

func ValidateCloudDrive(config CloudDriveConfig) error {
	if !config.Provider.Valid() || config.RootID == "" || config.PersistentLocal || config.ScratchTTL == "" {
		return ErrInvalidCloudDriveConfig
	}
	return nil
}
