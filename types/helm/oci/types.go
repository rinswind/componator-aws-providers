// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

package oci

// Config represents OCI registry configuration parsed from Component spec.
// This matches the existing JSON schema for backward compatibility.
type Config struct {
	// Chart is the full OCI reference including registry, path, and version
	// Format: oci://registry.example.com/path/to/chart:version
	Chart string `json:"chart" validate:"required,oci_reference"`

	// Authentication contains optional OCI registry authentication
	// +optional
	Authentication *AuthenticationConfig `json:"authentication,omitempty"`
}

// AuthenticationConfig contains authentication configuration for OCI registries.
type AuthenticationConfig struct {
	// Method specifies the authentication method (currently only "registry" is supported)
	Method string `json:"method" validate:"required,eq=registry"`

	// SecretRef references a Kubernetes secret containing registry credentials
	SecretRef SecretRefConfig `json:"secretRef" validate:"required"`
}

// SecretRefConfig references a Kubernetes secret for credential storage.
type SecretRefConfig struct {
	// Name is the secret name
	Name string `json:"name" validate:"required"`

	// Namespace is the secret namespace
	Namespace string `json:"namespace" validate:"required"`
}
