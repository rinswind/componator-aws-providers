// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

// config.go contains Manifest configuration parsing and validation logic.
// This includes the ManifestConfig struct definition and related parsing functions
// that handle Component.Spec.Config unmarshaling for manifest components.

package manifest

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-playground/validator/v10"
	manifesttypes "github.com/rinswind/deployment-operator-handlers/types/manifest"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// manifestValidator is a package-level validator instance that is reused across all reconciliations.
// validator.Validator is thread-safe and designed for concurrent use, making this safe to share.
// Custom validators are registered in init() to ensure they're available before any validation occurs.
var manifestValidator = validator.New()

func init() {
	// Register custom manifest validator once at package initialization
	if err := manifestValidator.RegisterValidation("k8s_manifest", validateK8sManifest); err != nil {
		panic(fmt.Sprintf("failed to register manifest validator: %v", err))
	}
}

// validateK8sManifest validates that a manifest map contains required Kubernetes fields.
// Expected fields: apiVersion, kind, and metadata.name
func validateK8sManifest(fl validator.FieldLevel) bool {
	manifest, ok := fl.Field().Interface().(map[string]interface{})
	if !ok {
		return false
	}

	// Check for required apiVersion
	if apiVersion, ok := manifest["apiVersion"].(string); !ok || apiVersion == "" {
		return false
	}

	// Check for required kind
	if kind, ok := manifest["kind"].(string); !ok || kind == "" {
		return false
	}

	// Check for required metadata.name
	metadata, ok := manifest["metadata"].(map[string]interface{})
	if !ok {
		return false
	}

	if name, ok := metadata["name"].(string); !ok || name == "" {
		return false
	}

	return true
}

// resolveManifestConfig unmarshals Component.Spec.Config into ManifestConfig struct.
func resolveManifestConfig(ctx context.Context, rawConfig json.RawMessage) (*manifesttypes.ManifestConfig, error) {
	var config manifesttypes.ManifestConfig
	if err := json.Unmarshal(rawConfig, &config); err != nil {
		return nil, fmt.Errorf("failed to parse manifest config: %w", err)
	}

	// Validate configuration using struct tags and custom validators
	if err := manifestValidator.Struct(&config); err != nil {
		return nil, fmt.Errorf("invalid manifest config: %w", err)
	}

	log := logf.FromContext(ctx).WithValues("manifestCount", len(config.Manifests))
	log.V(1).Info("Resolved manifest config")

	return &config, nil
}

// resolveManifestStatus unmarshals Component.Status.ProviderStatus into ManifestStatus struct.
func resolveManifestStatus(ctx context.Context, rawStatus json.RawMessage) (*manifesttypes.ManifestStatus, error) {
	status := &manifesttypes.ManifestStatus{}
	if len(rawStatus) == 0 {
		logf.FromContext(ctx).V(1).Info("No existing manifest status found, starting with empty status")
		return status, nil
	}

	if err := json.Unmarshal(rawStatus, &status); err != nil {
		return nil, fmt.Errorf("failed to parse manifest status: %w", err)
	}

	return status, nil
}
