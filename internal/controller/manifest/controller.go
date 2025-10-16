// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

package manifest

import (
	"github.com/rinswind/deployment-operator/componentkit/controller"
	"github.com/rinswind/deployment-operator/componentkit/util"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/client-go/dynamic"
	ctrl "sigs.k8s.io/controller-runtime"
)

//+kubebuilder:rbac:groups=deployment-orchestrator.io,resources=components,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=deployment-orchestrator.io,resources=components/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=deployment-orchestrator.io,resources=components/finalizers,verbs=update
//+kubebuilder:rbac:groups="*",resources="*",verbs="*"

// ComponentReconciler reconciles a Component object for manifest handler using the generic
// controller base with Manifest-specific operations factory.
//
// This embeds the base controller directly, eliminating unnecessary delegation
// while maintaining protocol compliance and using the factory pattern for
// efficient configuration parsing.
type ComponentReconciler struct {
	*controller.ComponentReconciler
}

// NewComponentReconciler creates a new Manifest Component controller with the generic base using factory pattern.
// The dynamicClient is used for applying arbitrary Kubernetes resources.
// The mapper is used for GVK to GVR conversion.
func NewComponentReconciler(dynamicClient dynamic.Interface, mapper meta.RESTMapper) *ComponentReconciler {
	operationsFactory := NewManifestOperationsFactory(dynamicClient, mapper)
	config := controller.DefaultComponentReconcilerConfig("manifest")

	return &ComponentReconciler{controller.NewComponentReconciler(operationsFactory, util.IsTransientK8SError, config)}
}

// SetupWithManager sets up the controller with the Manager.
func (r *ComponentReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return r.ComponentReconciler.NewDefaultController(mgr).
		Complete(r.ComponentReconciler)
}
