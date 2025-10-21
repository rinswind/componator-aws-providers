// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

package iampolicy

// IamPolicyConfig represents the configuration structure for IAM policy components
// that gets unmarshaled from Component.Spec.Config
type IamPolicyConfig struct {
	// PolicyName is the name of the IAM policy to create/update
	PolicyName string `json:"policyName"`

	// PolicyDocument is the JSON policy document following AWS IAM policy syntax
	PolicyDocument string `json:"policyDocument"`

	// Description is an optional description for the policy
	Description string `json:"description,omitempty"`

	// Path is the path for the policy (defaults to "/")
	Path string `json:"path,omitempty"`

	// Tags are optional key-value pairs to tag the IAM policy
	Tags map[string]string `json:"tags,omitempty"`
}

// IamPolicyStatus contains handler-specific status data for IAM policy deployments.
// This data is persisted across reconciliation loops in Component.Status.ProviderStatus.
type IamPolicyStatus struct {
	// PolicyArn is the AWS ARN of the created IAM policy
	PolicyArn string `json:"policyArn,omitempty"`

	// PolicyId is the AWS-assigned unique identifier for the policy
	PolicyId string `json:"policyId,omitempty"`

	// PolicyName is the name of the policy as created in AWS
	PolicyName string `json:"policyName,omitempty"`

	// CurrentVersionId is the version ID of the current default policy version
	CurrentVersionId string `json:"currentVersionId,omitempty"`
}
