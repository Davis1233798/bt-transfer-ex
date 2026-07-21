package core

import (
	"errors"
	"strings"
)

var ErrInvalidMagnet = errors.New("invalid magnet URI")

// ParseMagnetInfoHash extracts the BTIH value from a magnet URI. The caller
// performs full v1/v2 metainfo validation in the intake adapter.
func ParseMagnetInfoHash(raw string) (string, error) {
	const marker = "xt=urn:btih:"
	if !strings.HasPrefix(raw, "magnet:?") {
		return "", ErrInvalidMagnet
	}
	for _, item := range strings.Split(strings.TrimPrefix(raw, "magnet:?"), "&") {
		if strings.HasPrefix(strings.ToLower(item), marker) {
			hash := strings.TrimPrefix(item, item[:len(marker)])
			if hash != "" {
				return strings.ToLower(hash), nil
			}
		}
	}
	return "", ErrInvalidMagnet
}
