package service

import (
	"context"
	"encoding/json/v2"
	"testing"

	"github.com/aaronland/go-colours"
)

// The info.json encoder uses encoding/json/v2, which rejects an embedded interface that has no JSON name.
func TestServicesMarshalJSON(t *testing.T) {

	for _, svc := range test_services {

		t.Run(svc.Label(), func(t *testing.T) {

			body, err := json.Marshal(svc)

			if err != nil {
				t.Fatalf("Failed to marshal, %v", err)
			}

			var m map[string]any

			if err := json.Unmarshal(body, &m); err != nil {
				t.Fatalf("Failed to unmarshal %s, %v", body, err)
			}

			if m["@context"] != svc.Context() || m["profile"] != svc.Profile() || m["label"] != svc.Label() {
				t.Errorf("Unexpected output %s", body)
			}

			if _, ok := m["Service"]; ok {
				t.Errorf("Embedded Service leaked in to output %s", body)
			}
		})
	}
}

func new_test_palette() []colours.Colour {

	ctx := context.Background()

	c, err := colours.NewColour(ctx, "common://?hex=%23ffffff&name=white&ref=test")

	if err != nil {
		panic(err)
	}

	cl, err := colours.NewColour(ctx, "common://?hex=%23fefefe&name=nearly&ref=other")

	if err != nil {
		panic(err)
	}

	if err := c.AppendClosest(cl); err != nil {
		panic(err)
	}

	return []colours.Colour{c}
}

var test_services = []Service{
	&PaletteService{PaletteContext: "ctx", PaletteProfile: "prof", PaletteLabel: "palette", Palette: new_test_palette()},
	&BlurHashService{BlurHashContext: "ctx", BlurHashProfile: "prof", BlurHashLabel: "blurhash", BlurHash: "abc"},
	&ImageHashService{ImageHashContext: "ctx", ImageHashProfile: "prof", ImageHashLabel: "imagehash", ImageHashAvg: "a", ImageHashDiff: "b"},
}
