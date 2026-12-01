package compliance

import (
	_ "embed"
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"

	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
)

//go:embed level0.json
var level0_spec []byte

// Level0Compliance implements Compliance for IIIF Image API level 0, using the embedded level0.json specification.
type Level0Compliance struct {
	Compliance
	spec *ComplianceSpec
}

// NewLevel0Compliance returns a new Level0Compliance for config.
func NewLevel0Compliance(config *iiifconfig.Config) (*Level0Compliance, error) {

	spec, err := NewLevel0ComplianceSpecWithConfig(config)

	if err != nil {
		return nil, err
	}

	compliance := Level0Compliance{
		spec: spec,
	}

	return &compliance, nil
}

// NewLevel0ComplianceSpec returns the level 0 ComplianceSpec parsed from the embedded level0.json.
func NewLevel0ComplianceSpec() (*ComplianceSpec, error) {

	spec := ComplianceSpec{}
	err := json.Unmarshal(level0_spec, &spec)

	if err != nil {
		return nil, err
	}

	return &spec, nil
}

// NewLevel0ComplianceSpecWithConfig returns the level 0 ComplianceSpec. The config is currently
// ignored; unlike level 2, level 0 features cannot be customized.
func NewLevel0ComplianceSpecWithConfig(config *iiifconfig.Config) (*ComplianceSpec, error) {

	spec, err := NewLevel0ComplianceSpec()

	if err != nil {
		return nil, err
	}

	return spec, nil
}

// IsValidImageRegion returns true if region matches a supported region feature.
func (c *Level0Compliance) IsValidImageRegion(region string) (bool, error) {

	return c.isvalid("region", region)
}

// IsValidImageSize returns true if size matches a supported size feature.
func (c *Level0Compliance) IsValidImageSize(size string) (bool, error) {

	return c.isvalid("size", size)
}

// IsValidImageRotation returns true if rotation matches a supported rotation feature.
func (c *Level0Compliance) IsValidImageRotation(rotation string) (bool, error) {

	return c.isvalid("rotation", rotation)
}

// IsValidImageQuality returns true if quality matches a supported quality feature.
func (c *Level0Compliance) IsValidImageQuality(quality string) (bool, error) {

	return c.isvalid("quality", quality)
}

// IsValidImageFormat returns true if format matches a supported format feature.
func (c *Level0Compliance) IsValidImageFormat(format string) (bool, error) {

	return c.isvalid("format", format)
}

// Formats returns the names of the supported output formats.
func (c *Level0Compliance) Formats() []string {

	return c.properties(c.spec.Image.Format)
}

// Qualities returns the names of the supported qualities.
func (c *Level0Compliance) Qualities() []string {

	return c.properties(c.spec.Image.Quality)
}

// Supports returns the additional features supported by level 0, which is always an empty list.
func (c *Level0Compliance) Supports() []string {

	supports := make([]string, 0)

	/*
		for _, s := range c.properties(c.spec.Image.Region) {
			supports = append(supports, s)
		}

		for _, s := range c.properties(c.spec.Image.Size) {
			supports = append(supports, s)
		}

		for _, s := range c.properties(c.spec.Image.Rotation) {
			supports = append(supports, s)
		}

		for name, details := range c.spec.HTTP {

			if !details.Supported {
				continue
			}

			supports = append(supports, name)
		}
	*/

	return supports
}

// isvalid tests value against the "match" expressions of the named property
// ("region", "size", "rotation", "quality" or "format"). It returns an error if the
// property is unknown, the value matches no feature, or the matching feature is unsupported.
func (c *Level0Compliance) isvalid(property string, value string) (bool, error) {

	var sect map[string]ComplianceDetails

	if property == "region" {
		sect = c.spec.Image.Region
	} else if property == "size" {
		sect = c.spec.Image.Size
	} else if property == "rotation" {
		sect = c.spec.Image.Rotation
	} else if property == "quality" {
		sect = c.spec.Image.Quality
	} else if property == "format" {
		sect = c.spec.Image.Format
	} else {
		message := fmt.Sprintf("Unknown property %s", property)
		return false, errors.New(message)
	}

	ok := false

	for name, details := range sect {

		re, err := regexp.Compile(details.Match)

		if err != nil {
			return false, err
		}

		if !re.MatchString(value) {
			continue
		}

		if !details.Supported {
			message := fmt.Sprintf("Unsupported IIIF 2.1 feature (%s) %s", name, value)
			return false, errors.New(message)
		}

		ok = true
		break

	}

	if !ok {
		message := fmt.Sprintf("Invalid IIIF 2.1 feature property %s %s", property, value)
		return false, errors.New(message)
	}

	return true, nil
}

// properties returns the names of the supported features in sect.
func (c *Level0Compliance) properties(sect map[string]ComplianceDetails) []string {

	properties := make([]string, 0)

	for name, details := range sect {

		if !details.Supported {
			continue
		}

		properties = append(properties, name)
	}

	return properties
}

// Spec returns the level 0 compliance specification.
func (c *Level0Compliance) Spec() *ComplianceSpec {

	return c.spec
}

// DefaultQuality returns the supported quality marked as the default, or an error if there is none.
func (c *Level0Compliance) DefaultQuality() (string, error) {

	quality := ""

	for q, details := range c.spec.Image.Quality {

		if details.Supported && details.Default {
			quality = q
			break
		}

	}

	if quality == "" {
		return "", errors.New("Unable to determine default quality")
	}

	return quality, nil
}
