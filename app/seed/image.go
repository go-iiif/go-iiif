package seed

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	iiifuri "github.com/go-iiif/go-iiif/v8/uri"
)

// TiledImage pairs the source image to be tiled with the target (destination) path its tiles are written to.
type TiledImage struct {
	// Source is the origin of the image to tile.
	Source string `json:"source"`
	// Target is the path tiles are written to in the derivatives cache.
	Target string `json:"target"`
}

// TiledImageFromString creates a TiledImage from str_uri, which is parsed with iiifuri.NewURI.
// See TiledImageFromURI for the meaning of no_extension.
func TiledImageFromString(str_uri string, no_extension bool) (*TiledImage, error) {

	ctx := context.Background()
	u, err := iiifuri.NewURI(ctx, str_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive tiled_im from URI %s, %w", str_uri, err)
	}

	return TiledImageFromURI(u, no_extension)
}

// TiledImageFromURI creates a TiledImage whose source is the origin of u and whose target is u's target.
// If no_extension is true any file extension is removed from the target.
func TiledImageFromURI(u iiifuri.URI, no_extension bool) (*TiledImage, error) {

	origin := u.Origin()
	target, err := u.Target(nil)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive target from URI, %w", err)
	}

	if no_extension {
		target = strings.TrimSuffix(target, filepath.Ext(target))
	}

	slog.Debug("New tiled image", "origin", origin, "target", target)

	tiled_im := &TiledImage{
		Source: origin,
		Target: target,
	}

	return tiled_im, nil
}
