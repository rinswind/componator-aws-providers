// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

// config.go contains IAM policy configuration parsing and status logic.
// This includes the IamPolicyConfig struct definition and related parsing functions
// that handle Component.Spec.Config unmarshaling for IAM policy components.

package iampolicy

import (
	"context"
	"encoding/json"
	"fmt"

	iampolicytypes "github.com/rinswind/deployment-operator-handlers/types/iampolicy"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// resolveIamPolicyConfig unmarshals Component.Spec.Config into IamPolicyConfig struct
// and applies sensible defaults for optional fields
func resolveIamPolicyConfig(ctx context.Context, rawConfig json.RawMessage) (*iampolicytypes.IamPolicyConfig, error) {
	var config iampolicytypes.IamPolicyConfig
	if err := json.Unmarshal(rawConfig, &config); err != nil {
		return nil, fmt.Errorf("failed to parse iam-policy config: %w", err)
	}

	// Validate required fields
	if config.PolicyName == "" {
		return nil, fmt.Errorf("policyName is required and cannot be empty")
	}
	if config.PolicyDocument == "" {
		return nil, fmt.Errorf("policyDocument is required and cannot be empty")
	}

	// Validate policyDocument is valid JSON
	if !json.Valid([]byte(config.PolicyDocument)) {
		return nil, fmt.Errorf("policyDocument must be valid JSON")
	}

	// Apply defaults for optional fields
	if err := applyIamPolicyConfigDefaults(&config); err != nil {
		return nil, fmt.Errorf("failed to apply configuration defaults: %w", err)
	}

	log := logf.FromContext(ctx)
	log.V(1).Info("Resolved iam-policy config",
		"policyName", config.PolicyName,
		"path", config.Path,
		"hasDescription", config.Description != "",
		"tagCount", len(config.Tags))

	return &config, nil
}

// resolveIamPolicyStatus unmarshals existing handler status or returns empty status
func resolveIamPolicyStatus(ctx context.Context, rawStatus json.RawMessage) (*iampolicytypes.IamPolicyStatus, error) {
	status := &iampolicytypes.IamPolicyStatus{}
	if len(rawStatus) == 0 {
		logf.FromContext(ctx).V(1).Info("No existing iam-policy status found, starting with empty status")
		return status, nil
	}

	if err := json.Unmarshal(rawStatus, &status); err != nil {
		return nil, fmt.Errorf("failed to parse iam-policy status: %w", err)
	}

	return status, nil
}

// applyIamPolicyConfigDefaults sets sensible defaults for optional IAM policy configuration fields
func applyIamPolicyConfigDefaults(config *iampolicytypes.IamPolicyConfig) error {
	// Default path to root if not specified
	if config.Path == "" {
		config.Path = "/"
	}

	return nil
}
