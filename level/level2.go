package level

import (
	iiifcompliance "github.com/go-iiif/go-iiif/v8/compliance"
	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
)

// Level2 is the IIIF Image API level 2 Level. It is serialized as the profile
// description in an info.json record.
type Level2 struct {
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

// NewLevel2 returns a new level 2 Level for endpoint using the features in config.
func NewLevel2(config *iiifconfig.Config, endpoint string) (*Level2, error) {

	compliance, err := iiifcompliance.NewLevel2Compliance(config)

	if err != nil {
		return nil, err
	}

	l := Level2{
		Formats:    compliance.Formats(),
		Qualities:  compliance.Qualities(),
		Supports:   compliance.Supports(),
		compliance: compliance,
		endpoint:   endpoint,
	}

	return &l, nil
}

// Endpoint returns the base URI of the image service.
func (l *Level2) Endpoint() string {
	return l.endpoint
}

// Compliance returns the level 2 Compliance.
func (l *Level2) Compliance() iiifcompliance.Compliance {
	return l.compliance
}

// Profile returns the URI of the IIIF Image API 2 level 2 profile.
func (l *Level2) Profile() string {
	return "http://iiif.io/api/image/2/level2.json"
}
