// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

package configreader

import (
	"context"
	"encoding/json"

	"github.com/rinswind/deployment-operator/componentkit/controller"
)

// Delete is a no-op for config-reader - no resources to clean up.
// Config-reader only reads values, it doesn't create any Kubernetes resources.
func (o *ConfigReaderOperations) Delete(ctx context.Context) (*controller.OperationResult, error) {
	updatedStatus, _ := json.Marshal(o.status)
	return &controller.OperationResult{
		UpdatedStatus: updatedStatus,
		Success:       true,
	}, nil
}

// CheckDeletion always returns success immediately since there's nothing to clean up.
// Config-reader has no resources to wait for deletion.
func (o *ConfigReaderOperations) CheckDeletion(ctx context.Context) (*controller.OperationResult, error) {
	updatedStatus, _ := json.Marshal(o.status)
	return &controller.OperationResult{
		UpdatedStatus: updatedStatus,
		Success:       true,
	}, nil
}
