// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

package rds

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/rinswind/deployment-operator/componentkit/controller"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// Deploy handles all RDS-specific deployment operations using pre-parsed configuration
// Implements ComponentOperations.Deploy interface method.
func (r *RdsOperations) Deploy(ctx context.Context) (*controller.OperationResult, error) {
	instanceID := r.config.InstanceID

	log := logf.FromContext(ctx).WithValues("instanceId", instanceID)

	log.Info("Starting RDS deployment")

	// Check if the instance exists
	instance, err := r.getInstanceData(ctx, instanceID)
	if err != nil {
		return nil, fmt.Errorf("failed to check RDS instance existence: %w", err)
	}

	if instance == nil {
		log.Info("RDS instance does not exist, creating new instance")
		return r.createInstance(ctx)
	} else {
		log.Info("RDS instance exists, modifying existing instance")
		return r.modifyInstance(ctx)
	}
}

// CheckDeployment verifies the current deployment status using pre-parsed configuration
// Implements ComponentOperations.CheckDeployment interface method.
func (r *RdsOperations) CheckDeployment(ctx context.Context) (*controller.OperationResult, error) {
	instanceID := r.config.InstanceID

	log := logf.FromContext(ctx).WithValues("instanceId", instanceID)

	log.Info("Checking RDS deployment status")

	// Query RDS instance status
	instance, err := r.getInstanceData(ctx, instanceID)
	if err != nil {
		return nil, fmt.Errorf("failed to describe RDS instance: %w", err)
	}

	if instance == nil {
		notFoundErr := fmt.Errorf("RDS instance %s not found during deployment check", instanceID)
		return nil, fmt.Errorf("instance not found: %w", notFoundErr)
	}

	// Update status with current instance information
	r.updateStatus(instance)

	// Check if deployment is complete
	log = log.WithValues("status", r.status.InstanceStatus)

	switch r.status.InstanceStatus {
	case "available":
		log.Info("RDS instance deployment completed successfully",
			"endpoint", r.status.Endpoint,
			"port", r.status.Port)

		updatedStatus, _ := json.Marshal(r.status)
		return &controller.OperationResult{
			UpdatedStatus: updatedStatus,
			Success:       true,
		}, nil

	case "creating", "backing-up", "modifying":
		// Still in progress
		log.Info("RDS instance deployment in progress")
		updatedStatus, _ := json.Marshal(r.status)
		return &controller.OperationResult{
			UpdatedStatus: updatedStatus,
			Success:       false,
		}, nil

	case "failed", "incompatible-restore", "incompatible-network":
		// Failed states
		failureErr := fmt.Errorf("RDS instance deployment failed with status: %s", r.status.InstanceStatus)
		return nil, fmt.Errorf("deployment failed: %w", failureErr)

	default:
		// Unknown status - log and continue checking
		log.Info("RDS instance in unknown status, continuing to monitor")
		updatedStatus, _ := json.Marshal(r.status)
		return &controller.OperationResult{
			UpdatedStatus: updatedStatus,
			Success:       false,
		}, nil
	}
}

// createInstance handles RDS instance creation using pre-parsed configuration
func (r *RdsOperations) createInstance(ctx context.Context) (*controller.OperationResult, error) {
	config := r.config
	instanceID := config.InstanceID

	log := logf.FromContext(ctx).WithValues("instanceId", instanceID)

	log.Info("Creating RDS instance",
		"instanceID", instanceID,
		"databaseName", config.DatabaseName,
		"instanceClass", config.InstanceClass,
		"databaseEngine", config.DatabaseEngine,
		"region", config.Region)

	// Create RDS instance
	createInput := &rds.CreateDBInstanceInput{
		// Required fields - always convert to pointers
		DBInstanceIdentifier: stringPtr(instanceID),
		DBInstanceClass:      stringPtr(config.InstanceClass),
		Engine:               stringPtr(config.DatabaseEngine),
		EngineVersion:        stringPtr(config.EngineVersion),
		AllocatedStorage:     int32Ptr(config.AllocatedStorage),
		MasterUsername:       stringPtr(config.MasterUsername),
		MasterUserPassword:   stringPtr(config.MasterPassword),
		DBName:               stringPtr(config.DatabaseName),

		// Optional storage configuration
		StorageType:      optionalStringPtr(config.StorageType),
		StorageEncrypted: passthroughBoolPtr(config.StorageEncrypted),
		KmsKeyId:         optionalStringPtr(config.KmsKeyId),

		// Optional networking configuration
		VpcSecurityGroupIds: config.VpcSecurityGroupIds, // Already []string type
		DBSubnetGroupName:   optionalStringPtr(config.SubnetGroupName),
		PubliclyAccessible:  passthroughBoolPtr(config.PubliclyAccessible),
		Port:                passthroughInt32Ptr(config.Port),

		// Optional backup configuration
		BackupRetentionPeriod: passthroughInt32Ptr(config.BackupRetentionPeriod),
		PreferredBackupWindow: optionalStringPtr(config.PreferredBackupWindow),

		// Optional maintenance configuration
		PreferredMaintenanceWindow: optionalStringPtr(config.PreferredMaintenanceWindow),
		AutoMinorVersionUpgrade:    passthroughBoolPtr(config.AutoMinorVersionUpgrade),

		// Optional performance configuration
		MultiAZ:                   passthroughBoolPtr(config.MultiAZ),
		EnablePerformanceInsights: passthroughBoolPtr(config.PerformanceInsightsEnabled),
		MonitoringInterval:        passthroughPositiveInt32Ptr(config.MonitoringInterval),

		// Deletion protection
		DeletionProtection: passthroughBoolPtr(config.DeletionProtection),
	}

	result, err := r.rdsClient.CreateDBInstance(ctx, createInput)
	if err != nil {
		return nil, fmt.Errorf("failed to create RDS instance: %w", err)
	}

	// Update status with deployment information
	r.updateStatus(result.DBInstance)

	log.Info("RDS instance create request submitted successfully")

	updatedStatus, _ := json.Marshal(r.status)
	return &controller.OperationResult{
		UpdatedStatus: updatedStatus,
		Success:       false,
	}, nil // Still creating, need to check status
}

// modifyInstance handles RDS instance modification using pre-parsed configuration// modifyInstance handles RDS instance modification using pre-parsed configuration
func (r *RdsOperations) modifyInstance(ctx context.Context) (*controller.OperationResult, error) {
	config := r.config
	instanceID := r.config.InstanceID

	log := logf.FromContext(ctx).WithValues("instanceId", instanceID)

	log.Info("Modifying RDS instance")

	// Build modify input with all config values - AWS RDS handles idempotency
	input := &rds.ModifyDBInstanceInput{
		DBInstanceIdentifier:       stringPtr(instanceID),
		DBInstanceClass:            stringPtr(config.InstanceClass),
		AllocatedStorage:           int32Ptr(config.AllocatedStorage),
		EngineVersion:              stringPtr(config.EngineVersion),
		BackupRetentionPeriod:      passthroughInt32Ptr(config.BackupRetentionPeriod),
		MultiAZ:                    passthroughBoolPtr(config.MultiAZ),
		PreferredBackupWindow:      optionalStringPtr(config.PreferredBackupWindow),
		PreferredMaintenanceWindow: optionalStringPtr(config.PreferredMaintenanceWindow),
		AutoMinorVersionUpgrade:    passthroughBoolPtr(config.AutoMinorVersionUpgrade),
		DeletionProtection:         passthroughBoolPtr(config.DeletionProtection),
		// TODO: Figure out how to make this configurable.
		// Right now we need this to be immediate because users need to take down deletion protection fast prior to cleanup
		ApplyImmediately: boolPtr(true),
	}

	result, err := r.rdsClient.ModifyDBInstance(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to modify RDS instance: %w", err)
	}

	// Update status with modification information
	r.updateStatus(result.DBInstance)

	log.Info("RDS instance modification initiated successfully", "status", r.status.InstanceStatus)

	updatedStatus, _ := json.Marshal(r.status)
	return &controller.OperationResult{
		UpdatedStatus: updatedStatus,
		Success:       false,
	}, nil // Still modifying, need to check status
}
