// Package internal implements the workflow-plugin-volunteer-science plugin.
package internal

import (
	sdk "github.com/GoCodeAlone/workflow/plugin/external/sdk"
)

// Version is set at build time via -ldflags
// "-X github.com/GoCodeAlone/workflow-plugin-volunteer-science/internal.Version=X.Y.Z".
// Default is a bare semver so plugin loaders that validate semver accept
// unreleased dev builds; goreleaser overrides with the real release tag.
var Version = "0.0.0"

// VolunteerSciencePlugin exposes volunteer science provider catalog metadata.
type VolunteerSciencePlugin struct{}

// NewPlugin returns a new plugin instance. main.go calls sdk.Serve(NewPlugin()).
func NewPlugin() sdk.PluginProvider {
	return &VolunteerSciencePlugin{}
}

// Manifest returns the plugin metadata used by the workflow engine for
// discovery and capability negotiation.
func (p *VolunteerSciencePlugin) Manifest() sdk.PluginManifest {
	return sdk.PluginManifest{
		Name:        "workflow-plugin-volunteer-science",
		Version:     Version,
		Author:      "GoCodeAlone",
		Description: "Volunteer science provider catalog plugin for workflow-compute.",
	}
}
