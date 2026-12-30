package server

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"sync"
)

//go:embed assets/build/*
var assetsEmbed embed.FS

var assetVersionCache sync.Map

// Content hashes keep cached assets in sync with templates after an upgrade.
func assetVersion(path string) (string, error) {
	if v, ok := assetVersionCache.Load(path); ok {
		return v.(string), nil
	}
	data, err := assetsEmbed.ReadFile("assets/build/" + path)
	if err != nil {
		return "", err
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(data))
	assetVersionCache.Store(path, sum)
	return sum, nil
}
