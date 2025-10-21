// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

// config.go contains config-reader configuration parsing and validation logic.

package configreader

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-playground/validator/v10"
	configreadertypes "github.com/rinswind/deployment-operator-handlers/types/configreader"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// configReaderConfigValidator is a package-level validator instance that is reused across all reconciliations.
// validator.Validator is thread-safe and designed for concurrent use, making this safe to share.
var configReaderConfigValidator = validator.New()

// resolveConfigReaderConfig unmarshals and validates Component.Spec.Config into ConfigReaderConfig struct.
func resolveConfigReaderConfig(ctx context.Context, rawConfig json.RawMessage) (*configreadertypes.ConfigReaderConfig, error) {
	log := logf.FromContext(ctx)

	var config configreadertypes.ConfigReaderConfig
	if err := json.Unmarshal(rawConfig, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config-reader config: %w", err)
	}

	// Validate configuration using shared validator instance
	if err := configReaderConfigValidator.Struct(&config); err != nil {
		return nil, fmt.Errorf("config-reader config validation failed: %w", err)
	}

	log.V(1).Info("Resolved config-reader config",
		"sourceCount", len(config.Sources))

	return &config, nil
}

// resolveConfigReaderStatus unmarshals Component.Status.ProviderStatus into ConfigReaderStatus.
func resolveConfigReaderStatus(ctx context.Context, rawStatus json.RawMessage) (configreadertypes.ConfigReaderStatus, error) {
	status := make(configreadertypes.ConfigReaderStatus)
	if len(rawStatus) == 0 {
		logf.FromContext(ctx).V(1).Info("No existing config-reader status found, starting with empty status")
		return status, nil
	}

	if err := json.Unmarshal(rawStatus, &status); err != nil {
		return nil, fmt.Errorf("failed to parse config-reader status: %w", err)
	}

	return status, nil
}
