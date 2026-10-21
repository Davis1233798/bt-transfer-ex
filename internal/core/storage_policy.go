package core

import (
	"errors"
	"time"
)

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
	ttl, err := time.ParseDuration(config.ScratchTTL)
	if err != nil || ttl < 0 {
		return ErrInvalidCloudDriveConfig
	}
	return nil
}
