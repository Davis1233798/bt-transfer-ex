package core

type Provider string

const (
	OneDrive    Provider = "onedrive"
	GoogleDrive Provider = "google_drive"
)

func (p Provider) Valid() bool { return p == OneDrive || p == GoogleDrive }
