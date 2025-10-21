// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

// config.go contains Helm configuration parsing and validation logic.
// This includes the HelmConfig struct definition and related parsing functions
// that handle Component.Spec.Config unmarshaling for helm components.

package helm

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-playground/validator/v10"
	helmtypes "github.com/rinswind/deployment-operator-handlers/types/helm"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// helmConfigValidator is a package-level validator instance that is reused across all reconciliations.
// validator.Validator is thread-safe and designed for concurrent use, making this safe to share.
var helmConfigValidator = validator.New()

// resolveHelmConfig unmarshals Component.Spec.Config into HelmConfig struct.
// Source configuration is handled separately by the source registry via ParseAndValidate.
func resolveHelmConfig(ctx context.Context, rawConfig json.RawMessage) (*helmtypes.HelmConfig, error) {
	// Parse config fields (source is handled separately)
	var config helmtypes.HelmConfig
	if err := json.Unmarshal(rawConfig, &config); err != nil {
		return nil, fmt.Errorf("failed to parse helm config: %w", err)
	}

	// Validate configuration using shared validator instance
	if err := helmConfigValidator.Struct(&config); err != nil {
		return nil, fmt.Errorf("helm config validation failed: %w", err)
	}

	// Set sensible default for namespace management
	// Default to true - most users want full namespace lifecycle management
	if config.ManageNamespace == nil {
		defaultManageNamespace := true
		config.ManageNamespace = &defaultManageNamespace
	}

	log := logf.FromContext(ctx).WithValues(
		"releaseName", config.ReleaseName,
		"namespace", config.ReleaseNamespace,
		"valuesCount", len(config.Values))
	log.V(1).Info("Resolved helm config")

	return &config, nil
}

func resolveHelmStatus(ctx context.Context, rawStatus json.RawMessage) (*helmtypes.HelmStatus, error) {
	status := &helmtypes.HelmStatus{}
	if len(rawStatus) == 0 {
		logf.FromContext(ctx).V(1).Info("No existing helm status found, starting with empty status")
		return status, nil
	}

	if err := json.Unmarshal(rawStatus, &status); err != nil {
		return nil, err
	}

	return status, nil
}
