package core

type TransferMode string

const (
	InstantReuse   TransferMode = "instant_reuse"
	DownloadNeeded TransferMode = "download_needed"
)

type CatalogueEntry struct {
	Complete        bool
	Readable        bool
	ManifestMatches bool
}

func DecideTransfer(entry CatalogueEntry, authorized bool) TransferMode {
	if authorized && entry.Complete && entry.Readable && entry.ManifestMatches {
		return InstantReuse
	}
	return DownloadNeeded
}
