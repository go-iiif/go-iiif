package level

// https://iiif.io/api/image/1.1/compliance/#level0
// https://github.com/glenrobson/glenrobson.github.io/blob/master/iiif/welsh_book/page001/info.json

import (
	"fmt"

	iiifcompliance "github.com/go-iiif/go-iiif/v8/compliance"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
)

// Level0 is the IIIF Image API level 0 Level. It is serialized as the profile
// description in an info.json record.
type Level0 struct {
	Level `json:"-"`
	// Formats lists the supported output formats.
	Formats []string `json:"formats"`
	// Qualities lists the supported qualities.
	Qualities []string `json:"qualities"`
	// Supports lists the additional supported features.
	Supports   []string `json:"supports"`
	compliance iiifcompliance.Compliance
	endpoint   string
}

// NewLevel0 returns a new level 0 Level for endpoint using the features in config.
func NewLevel0(config *iiifconfig.Config, endpoint string) (Level, error) {

	compliance, err := iiifcompliance.NewLevel0Compliance(config)

	if err != nil {
		return nil, fmt.Errorf("Failed to create new level 0 compliance, %w", err)
	}

	l := Level0{
		Formats:    compliance.Formats(),
		Qualities:  compliance.Qualities(),
		Supports:   compliance.Supports(),
		compliance: compliance,
		endpoint:   endpoint,
	}

	return &l, nil
}

// Compliance returns the level 0 Compliance.
func (l *Level0) Compliance() iiifcompliance.Compliance {
	return l.compliance
}

// Endpoint returns the base URI of the image service.
func (l *Level0) Endpoint() string {
	return l.endpoint
}

// Profile returns the URI of the IIIF Image API 2 level 0 profile.
func (l *Level0) Profile() string {
	return "http://iiif.io/api/image/2/level0.json"
}
