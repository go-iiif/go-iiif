package compliance

import (
	_ "embed"
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"

	iiifconfig "github.com/go-iiif/go-iiif/v8/config"
)

// http://iiif.io/api/image/2.1/
// http://iiif.io/api/image/2.1/compliance/

//go:embed level2.json
var level2_spec []byte

// Level2Compliance implements Compliance for IIIF Image API level 2, using the embedded
// level2.json specification adjusted by the features in the config.
type Level2Compliance struct {
	Compliance
	spec *ComplianceSpec
}

// NewLevel2Compliance returns a new Level2Compliance for config.
func NewLevel2Compliance(config *iiifconfig.Config) (*Level2Compliance, error) {

	spec, err := NewLevel2ComplianceSpecWithConfig(config)

	if err != nil {
		return nil, err
	}

	compliance := Level2Compliance{
		spec: spec,
	}

	return &compliance, nil
}

// NewLevel2ComplianceSpec returns the level 2 ComplianceSpec parsed from the embedded level2.json.
func NewLevel2ComplianceSpec() (*ComplianceSpec, error) {

	spec := ComplianceSpec{}
	err := json.Unmarshal(level2_spec, &spec)

	if err != nil {
		return nil, err
	}

	return &spec, nil
}

// NewLevel2ComplianceSpecWithConfig returns the level 2 ComplianceSpec customized by config.
// Features in config.Features.Append are added first, then those in Enable are marked as
// supported and those in Disable as unsupported. An error is returned if a block is not one of
// region, size, rotation, quality or format, or if an enabled or disabled feature is undefined.
func NewLevel2ComplianceSpecWithConfig(config *iiifconfig.Config) (*ComplianceSpec, error) {

	spec, err := NewLevel2ComplianceSpec()

	if err != nil {
		return nil, err
	}

	feature_block := func(block string) (map[string]ComplianceDetails, error) {

		var possible map[string]ComplianceDetails

		if block == "region" {
			possible = spec.Image.Region
		} else if block == "size" {
			possible = spec.Image.Size
		} else if block == "rotation" {
			possible = spec.Image.Rotation
		} else if block == "quality" {
			possible = spec.Image.Quality
		} else if block == "format" {
			possible = spec.Image.Format
		} else {
			message := fmt.Sprintf("Unknown block %s", block)
			return nil, errors.New(message)
		}

		return possible, nil
	}

	toggle_features := func(stuff iiifconfig.FeaturesToggle, toggle bool) error {

		for block, features := range stuff {

			possible, err := feature_block(block)

			if err != nil {
				return err
			}

			for _, f := range features {

				details, ok := possible[f]

				if !ok {
					message := fmt.Sprintf("Undefined feature %s for block (%s)", f, block)
					return errors.New(message)
				}

				details.Supported = toggle
				possible[f] = details
			}
		}

		return nil
	}

	append_features := func(stuff iiifconfig.FeaturesAppend) error {

		for block, features := range stuff {

			possible, err := feature_block(block)

			if err != nil {
				return err
			}

			for name, details := range features {

				possible[name] = ComplianceDetails{
					Syntax:    details.Syntax,
					Required:  details.Required,
					Supported: details.Supported,
					Match:     details.Match,
				}
			}
		}

		return nil
	}

	err = append_features(config.Features.Append)

	if err != nil {
		return nil, err
	}

	err = toggle_features(config.Features.Enable, true)

	if err != nil {
		return nil, err
	}

	err = toggle_features(config.Features.Disable, false)

	if err != nil {
		return nil, err
	}

	return spec, err
}

// IsValidImageRegion returns true if region matches a supported region feature.
func (c *Level2Compliance) IsValidImageRegion(region string) (bool, error) {

	return c.isvalid("region", region)
}

// IsValidImageSize returns true if size matches a supported size feature.
func (c *Level2Compliance) IsValidImageSize(size string) (bool, error) {

	return c.isvalid("size", size)
}

// IsValidImageRotation returns true if rotation matches a supported rotation feature.
func (c *Level2Compliance) IsValidImageRotation(rotation string) (bool, error) {

	return c.isvalid("rotation", rotation)
}

// IsValidImageQuality returns true if quality matches a supported quality feature.
func (c *Level2Compliance) IsValidImageQuality(quality string) (bool, error) {

	return c.isvalid("quality", quality)
}

// IsValidImageFormat returns true if format matches a supported format feature.
func (c *Level2Compliance) IsValidImageFormat(format string) (bool, error) {

	return c.isvalid("format", format)
}

// Formats returns the names of the supported output formats.
func (c *Level2Compliance) Formats() []string {

	return c.properties(c.spec.Image.Format)
}

// Qualities returns the names of the supported qualities.
func (c *Level2Compliance) Qualities() []string {

	return c.properties(c.spec.Image.Quality)
}

// Supports returns the names of the supported region, size and rotation features and
// supported HTTP features, as listed in the "supports" property of an info.json profile.
func (c *Level2Compliance) Supports() []string {

	supports := make([]string, 0)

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

	return supports
}

// isvalid tests value against the "match" expressions of the named property
// ("region", "size", "rotation", "quality" or "format"). It returns an error if the
// property is unknown, the value matches no feature, or the matching feature is unsupported.
func (c *Level2Compliance) isvalid(property string, value string) (bool, error) {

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
			message := fmt.Sprintf("Unsupported IIIF 2.1 feature (%s) '%s'", name, value)
			return false, errors.New(message)
		}

		ok = true
		break

	}

	if !ok {
		message := fmt.Sprintf("Invalid IIIF 2.1 feature property (%s) : '%s'", property, value)
		return false, errors.New(message)
	}

	return true, nil
}

// properties returns the names of the supported features in sect.
func (c *Level2Compliance) properties(sect map[string]ComplianceDetails) []string {

	properties := make([]string, 0)

	for name, details := range sect {

		if !details.Supported {
			continue
		}

		properties = append(properties, name)
	}

	return properties
}

// Spec returns the level 2 compliance specification.
func (c *Level2Compliance) Spec() *ComplianceSpec {

	return c.spec
}

// DefaultQuality returns the supported quality marked as the default, or an error if there is none.
func (c *Level2Compliance) DefaultQuality() (string, error) {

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
