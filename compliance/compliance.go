// Package compliance describes the features of the IIIF Image API (version 2.1) that are
// supported at a given level of compliance and validates image request parameters against them.
package compliance

/*

Things I am not sure about include the relationship of level/*.go and compliance/*.go which are
very much related but somehow seem like they should be in separate namespaces. I'm not sure...
(20160912/thisisaaronland)

*/

// ComplianceDetails describes a single IIIF Image API feature (for example the "full" region
// or the "gray" quality).
type ComplianceDetails struct {
	// Name is the name of the feature.
	Name string `json:"name"`
	// Syntax is the URI syntax of the feature as defined by the IIIF Image API.
	Syntax string `json:"syntax"`
	// Required is true if the feature is required by the IIIF compliance level.
	Required bool `json:"required"`
	// Supported is true if the feature is supported (and enabled) by this server.
	Supported bool `json:"supported"`
	// Match is a regular expression used to test whether a parameter value uses this feature.
	Match string `json:"match,omitempty"`
	// Default is true if this feature is the default (used for quality).
	Default bool `json:"default,omitempty"`
}

// ComplianceSpec describes the image and HTTP features of a IIIF compliance level.
type ComplianceSpec struct {
	// Image describes the supported image request features.
	Image ImageCompliance `json:"image"`
	// HTTP describes the supported HTTP features.
	HTTP HTTPCompliance `json:"http"`
}

// HTTPComplianceDetails describes a single HTTP feature of a IIIF compliance level.
type HTTPComplianceDetails struct {
	// Name is the name of the HTTP feature.
	Name string `json:"name"`
	// Required is true if the feature is required by the IIIF compliance level.
	Required bool `json:"required"`
	// Supported is true if the feature is supported by this server.
	Supported bool `json:"supported"`
}

/*

This (HTTP stuff) is here mostly to make the profile description comprehensive. If
we ever need to do more with then I suppose it warrants a more detailed data model.
(20160917/thisisaaronland)

*/

// HTTPCompliance maps HTTP feature names to their details.
type HTTPCompliance map[string]HTTPComplianceDetails

// ImageCompliance groups the features for each IIIF Image API request parameter, keyed by feature name.
type ImageCompliance struct {
	// Region holds the region features (for example "full", "square", "regionByPx", "regionByPct").
	Region map[string]ComplianceDetails `json:"region"`
	// Size holds the size features.
	Size map[string]ComplianceDetails `json:"size"`
	// Rotation holds the rotation features.
	Rotation map[string]ComplianceDetails `json:"rotation"`
	// Quality holds the quality features.
	Quality map[string]ComplianceDetails `json:"quality"`
	// Format holds the output format features.
	Format map[string]ComplianceDetails `json:"format"`
}

// Compliance is the interface implemented by each level of IIIF compliance.
type Compliance interface {
	// Formats returns the names of the supported output formats.
	Formats() []string
	// Qualities returns the names of the supported qualities.
	Qualities() []string
	// DefaultQuality returns the supported quality marked as the default, or an error if there is none.
	DefaultQuality() (string, error)
	// IsValidImageRegion returns true if the region parameter matches a supported feature, otherwise false and an error.
	IsValidImageRegion(string) (bool, error)
	// IsValidImageSize returns true if the size parameter matches a supported feature, otherwise false and an error.
	IsValidImageSize(string) (bool, error)
	// IsValidImageRotation returns true if the rotation parameter matches a supported feature, otherwise false and an error.
	IsValidImageRotation(string) (bool, error)
	// IsValidImageQuality returns true if the quality parameter matches a supported feature, otherwise false and an error.
	IsValidImageQuality(string) (bool, error)
	// IsValidImageFormat returns true if the format parameter matches a supported feature, otherwise false and an error.
	IsValidImageFormat(string) (bool, error)
	// Spec returns the underlying compliance specification.
	Spec() *ComplianceSpec
}
