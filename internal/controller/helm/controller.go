// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

package helm

import (
	"encoding/json"
	"time"

	"github.com/rinswind/deployment-operator-handlers/internal/controller/helm/sources/composite"
	httpsource "github.com/rinswind/deployment-operator-handlers/internal/controller/helm/sources/http"
	ocisource "github.com/rinswind/deployment-operator-handlers/internal/controller/helm/sources/oci"
	"github.com/rinswind/deployment-operator/componentkit/controller"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// isTransientError classifies all Helm errors as transient.
//
// Unlike RDS and Manifest handlers, Helm treats ALL errors as transient because the Helm SDK
// abstracts away error details making reliable classification impractical. Helm operations involve
// multiple layers (chart sources, file I/O, Helm actions, Kubernetes API) with errors wrapped by
// the SDK. Conservative approach: retry all errors rather than risk marking transient issues permanent.
func isTransientError(err error, handlerStatus json.RawMessage) bool {
	// All errors are transient for Helm operations
	return err != nil
}

const (
	// Configuration values for Helm chart source
	helmBasePath         = "/helm"
	indexCacheSize       = 10
	indexCacheTTL        = 1 * time.Hour
	indexRefreshInterval = 5 * time.Minute
	fileLockTimeout      = 30 * time.Second
)

//+kubebuilder:rbac:groups=deployment-orchestrator.io,resources=components,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=deployment-orchestrator.io,resources=components/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=deployment-orchestrator.io,resources=components/finalizers,verbs=update
//+kubebuilder:rbac:groups="*",resources="*",verbs="*"

// ComponentReconciler reconciles a Component object for helm handler using the generic
// controller base with Helm-specific operations factory.
//
// This embeds the base controller directly, eliminating unnecessary delegation
// while maintaining protocol compliance and using the factory pattern for
// efficient configuration parsing.
type ComponentReconciler struct {
	*controller.ComponentReconciler
}

// NewComponentReconciler creates a new Helm Component controller with the generic base using factory pattern.
// Returns error if initialization fails (e.g., unable to create required directories).
// Note: k8sClient parameter added for OCI registry credential resolution.
func NewComponentReconciler(k8sClient client.Client) (*ComponentReconciler, error) {
	// Use /helm/repository for all chart downloads and cache (HTTP and OCI)
	repositoryCachePath := helmBasePath + "/repository"

	httpRepo, err := httpsource.NewCachingRepository(
		helmBasePath,
		indexCacheSize,
		indexCacheTTL,
		indexRefreshInterval,
		fileLockTimeout,
	)
	if err != nil {
		return nil, err
	}

	httpFactory := httpsource.NewFactory(httpRepo)
	ociFactory := ocisource.NewFactory(k8sClient, repositoryCachePath, fileLockTimeout)

	registry := composite.NewFactory()
	registry.Register(httpFactory)
	registry.Register(ociFactory)

	operationsFactory := NewHelmOperationsFactory(registry)

	config := controller.DefaultComponentReconcilerConfig("helm")

	return &ComponentReconciler{controller.NewComponentReconciler(operationsFactory, isTransientError, config)}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *ComponentReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return r.ComponentReconciler.
		NewDefaultController(mgr).
		Complete(r.ComponentReconciler)
}
