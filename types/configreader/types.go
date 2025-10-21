// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

package configreader

// ConfigReaderConfig represents the configuration structure for config-reader components
// that gets unmarshaled from Component.Spec.Config.
type ConfigReaderConfig struct {
	// Sources specifies the ConfigMaps to read from
	Sources []ConfigMapSource `json:"sources" validate:"required,min=1,dive"`
}

// ConfigMapSource defines a single ConfigMap source with export mappings
type ConfigMapSource struct {
	// Name is the ConfigMap name
	Name string `json:"name" validate:"required"`

	// Namespace is the ConfigMap namespace
	Namespace string `json:"namespace" validate:"required"`

	// Exports defines which keys to extract and optionally rename
	Exports []ExportMapping `json:"exports" validate:"required,min=1,dive"`
}

// ExportMapping defines a key export with optional renaming
type ExportMapping struct {
	// Key is the ConfigMap data key to export
	Key string `json:"key" validate:"required"`

	// As is the optional output name (defaults to Key if not specified)
	As string `json:"as,omitempty"`
}

// ConfigReaderStatus contains handler-specific status data for config-reader components.
// This is a simple map of exported values that gets persisted in Component.Status.ProviderStatus.
type ConfigReaderStatus map[string]string
