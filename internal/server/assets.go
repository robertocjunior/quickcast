package server

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"regexp"
)

var staticRefPattern = regexp.MustCompile(`"/static/([A-Za-z0-9._-]+)"`)

// versionAssets appends a content hash to every /static/ URL in the page, so
// a CDN or proxy that ignores Cache-Control can never pair a new page with
// old CSS or JS.
func versionAssets(page []byte, staticFS fs.FS) []byte {
	return staticRefPattern.ReplaceAllFunc(page, func(ref []byte) []byte {
		name := string(staticRefPattern.FindSubmatch(ref)[1])
		data, err := fs.ReadFile(staticFS, name)
		if err != nil {
			return ref
		}
		sum := sha256.Sum256(data)
		return []byte(`"/static/` + name + `?v=` + hex.EncodeToString(sum[:5]) + `"`)
	})
}
