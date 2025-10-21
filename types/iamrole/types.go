// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

package iamrole

// IamRoleConfig represents the configuration structure for IAM role components
// that gets unmarshaled from Component.Spec.Config
type IamRoleConfig struct {
	// RoleName is the name of the IAM role to create/update
	RoleName string `json:"roleName"`

	// AssumeRolePolicy is the trust policy JSON document that defines which entities can assume the role
	AssumeRolePolicy string `json:"assumeRolePolicy"`

	// Description is an optional description for the role
	Description string `json:"description,omitempty"`

	// MaxSessionDuration is the maximum session duration in seconds (3600-43200)
	MaxSessionDuration int32 `json:"maxSessionDuration,omitempty"`

	// Path is the path for the role (defaults to "/")
	Path string `json:"path,omitempty"`

	// ManagedPolicyArns is the list of managed policy ARNs to attach to the role
	ManagedPolicyArns []string `json:"managedPolicyArns"`

	// Tags are optional key-value pairs to tag the IAM role
	Tags map[string]string `json:"tags,omitempty"`
}

// IamRoleStatus contains handler-specific status data for IAM role deployments.
// This data is persisted across reconciliation loops in Component.Status.ProviderStatus.
type IamRoleStatus struct {
	// RoleArn is the AWS ARN of the created IAM role
	RoleArn string `json:"roleArn,omitempty"`

	// RoleId is the AWS-assigned unique identifier for the role
	RoleId string `json:"roleId,omitempty"`

	// RoleName is the name of the role as created in AWS
	RoleName string `json:"roleName,omitempty"`

	// AttachedPolicies is the list of managed policy ARNs currently attached to the role
	AttachedPolicies []string `json:"attachedPolicies,omitempty"`
}
