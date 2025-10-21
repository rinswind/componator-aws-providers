// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

package configreader

import (
	"context"
	"encoding/json"
	"fmt"

	configreadertypes "github.com/rinswind/deployment-operator-handlers/types/configreader"
	"github.com/rinswind/deployment-operator/componentkit/controller"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// ConfigReaderOperationsFactory implements the ComponentOperationsFactory interface for config-reader components.
type ConfigReaderOperationsFactory struct {
	// apiReader provides direct API access bypassing cache for fresh ConfigMap reads
	apiReader client.Reader
}

// NewConfigReaderOperationsFactory creates a new ConfigReaderOperationsFactory.
// apiReader should be the manager's APIReader for non-cached ConfigMap access.
func NewConfigReaderOperationsFactory(apiReader client.Reader) *ConfigReaderOperationsFactory {
	return &ConfigReaderOperationsFactory{
		apiReader: apiReader,
	}
}

// NewOperations creates a new ConfigReaderOperations instance with pre-parsed configuration and status.
func (f *ConfigReaderOperationsFactory) NewOperations(
	ctx context.Context, rawConfig json.RawMessage, rawStatus json.RawMessage) (controller.ComponentOperations, error) {

	// Parse the config-reader config
	config, err := resolveConfigReaderConfig(ctx, rawConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config-reader configuration: %w", err)
	}

	// Parse the config-reader status
	status, err := resolveConfigReaderStatus(ctx, rawStatus)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config-reader status: %w", err)
	}

	return &ConfigReaderOperations{
		config:    config,
		status:    status,
		apiReader: f.apiReader,
	}, nil
}

// ConfigReaderOperations implements the ComponentOperations interface for config-reader components.
type ConfigReaderOperations struct {
	config    *configreadertypes.ConfigReaderConfig
	status    configreadertypes.ConfigReaderStatus
	apiReader client.Reader
}
