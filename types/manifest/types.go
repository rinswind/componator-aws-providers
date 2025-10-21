// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

package manifest

// ManifestConfig represents the configuration structure for Manifest components
// that gets unmarshaled from Component.Spec.Config.
type ManifestConfig struct {
	// Manifests contains an array of Kubernetes resource manifests to apply.
	// Each manifest is represented as a map[string]interface{} containing the
	// parsed YAML/JSON structure (apiVersion, kind, metadata, spec, etc.).
	Manifests []map[string]interface{} `json:"manifests" validate:"required,min=1,dive,k8s_manifest"`
}

// ManifestStatus contains handler-specific status data for Manifest deployments.
// This data is persisted across reconciliation loops in Component.Status.ProviderStatus.
type ManifestStatus struct {
	// AppliedResources tracks the resources that have been applied to the cluster.
	// This list is used during deletion to clean up all created resources.
	AppliedResources []ResourceReference `json:"appliedResources,omitempty"`
}

// ResourceReference identifies a specific Kubernetes resource.
type ResourceReference struct {
	// APIVersion is the API version of the resource (e.g., "v1", "cert-manager.io/v1")
	APIVersion string `json:"apiVersion"`

	// Kind is the kind of the resource (e.g., "Secret", "ClusterIssuer")
	Kind string `json:"kind"`

	// Name is the name of the resource
	Name string `json:"name"`

	// Namespace is the namespace of the resource (empty for cluster-scoped resources)
	Namespace string `json:"namespace,omitempty"`
}
