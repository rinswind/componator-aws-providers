// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

package helm

// HelmConfig represents the configuration structure for Helm components
// that gets unmarshaled from Component.Spec.Config.
//
// Note: Source configuration is now handled separately by the source registry.
// Each source parses its own configuration via ParseAndValidate.
type HelmConfig struct {
	// ReleaseName specifies the release name for Helm deployment
	ReleaseName string `json:"releaseName" validate:"required"`

	// ReleaseNamespace specifies the namespace for Helm release deployment
	ReleaseNamespace string `json:"releaseNamespace" validate:"required"`

	// ManageNamespace controls whether the handler creates and deletes the release namespace
	// When true: Creates namespace on install, deletes namespace on uninstall (if empty)
	// When false: Assumes namespace exists, leaves it untouched on uninstall
	// Default: true (sensible default for most use cases)
	// +optional
	ManageNamespace *bool `json:"manageNamespace,omitempty"`

	// Values contains key-value pairs for chart values override
	// +optional
	Values map[string]any `json:"values,omitempty"`
}

// HelmStatus contains handler-specific status data for Helm deployments.
// This data is persisted across reconciliation loops in Component.Status.ProviderStatus.
// After initial deployment, operations use the persisted values rather than spec values
// to ensure consistency with what was actually deployed.
type HelmStatus struct {
	// ReleaseVersion tracks the current Helm release version
	ReleaseVersion int `json:"releaseVersion,omitempty"`

	// LastDeployTime records when the deployment was last initiated
	LastDeployTime string `json:"lastDeployTime,omitempty"`

	// ChartVersion tracks the deployed chart version
	ChartVersion string `json:"chartVersion,omitempty"`

	// ReleaseName tracks the actual release name used for deployment
	// Once set, all subsequent operations (upgrade, delete, status checks) use this name
	// instead of the spec value to ensure consistency with the deployed release
	ReleaseName string `json:"releaseName,omitempty"`
}
