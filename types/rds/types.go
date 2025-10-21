// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

package rds

// RdsConfig represents the configuration structure for RDS components
// that gets unmarshaled from Component.Spec.Config
type RdsConfig struct {
	// Instance Configuration - Required
	InstanceID string `json:"instanceID"`

	// Core Database Configuration
	DatabaseEngine string `json:"databaseEngine"`
	EngineVersion  string `json:"engineVersion"`
	InstanceClass  string `json:"instanceClass"`
	DatabaseName   string `json:"databaseName"`

	// AWS Configuration
	Region string `json:"region"`

	// Storage Configuration
	AllocatedStorage int32  `json:"allocatedStorage"`
	StorageType      string `json:"storageType,omitempty"`
	StorageEncrypted *bool  `json:"storageEncrypted,omitempty"`
	KmsKeyId         string `json:"kmsKeyId,omitempty"`

	// Database Credentials
	MasterUsername           string `json:"masterUsername"`
	ManageMasterUserPassword *bool  `json:"manageMasterUserPassword,omitempty"`
	MasterUserSecretKmsKeyId string `json:"masterUserSecretKmsKeyId,omitempty"`

	// Networking Configuration
	VpcSecurityGroupIds []string `json:"vpcSecurityGroupIds,omitempty"`
	SubnetGroupName     string   `json:"subnetGroupName,omitempty"`
	PubliclyAccessible  *bool    `json:"publiclyAccessible,omitempty"`
	Port                *int32   `json:"port,omitempty"`

	// Backup Configuration
	BackupRetentionPeriod *int32 `json:"backupRetentionPeriod,omitempty"`
	PreferredBackupWindow string `json:"preferredBackupWindow,omitempty"`

	// Maintenance Configuration
	PreferredMaintenanceWindow string `json:"preferredMaintenanceWindow,omitempty"`
	AutoMinorVersionUpgrade    *bool  `json:"autoMinorVersionUpgrade,omitempty"`

	// Performance Configuration
	MultiAZ                    *bool  `json:"multiAZ,omitempty"`
	PerformanceInsightsEnabled *bool  `json:"performanceInsightsEnabled,omitempty"`
	MonitoringInterval         *int32 `json:"monitoringInterval,omitempty"`

	// Deletion Protection
	DeletionProtection        *bool  `json:"deletionProtection,omitempty"`
	SkipFinalSnapshot         *bool  `json:"skipFinalSnapshot,omitempty"`
	FinalDBSnapshotIdentifier string `json:"finalDBSnapshotIdentifier,omitempty"`
}

// RdsStatus contains handler-specific status data for RDS deployments.
// This data is persisted across reconciliation loops in Component.Status.ProviderStatus.
type RdsStatus struct {
	// Instance identification and state
	InstanceStatus string `json:"instanceStatus,omitempty"`
	InstanceARN    string `json:"instanceARN,omitempty"`

	// Network information
	Endpoint         string `json:"endpoint,omitempty"`
	Port             int32  `json:"port,omitempty"`
	AvailabilityZone string `json:"availabilityZone,omitempty"`

	// Credentials information
	MasterUserSecretArn string `json:"masterUserSecretArn,omitempty"`
}
