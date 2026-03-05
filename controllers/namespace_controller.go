package controllers

import (
	"context"

	v1alpha1 "namespaceclass-controller/api/v1alpha1"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"k8s.io/apimachinery/pkg/runtime"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type NamespaceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func (r *NamespaceReconciler) Reconcile(
	ctx context.Context,
	req ctrl.Request,
) (ctrl.Result, error) {

	var ns corev1.Namespace
	if err := r.Get(ctx, req.NamespacedName, &ns); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	className, ok := ns.Labels[NamespaceClassLabel]
	if !ok {
		return ctrl.Result{}, nil
	}

	var nsClass v1alpha1.NamespaceClass
	err := r.Get(ctx, client.ObjectKey{Name: className}, &nsClass)
	if err != nil {
		return ctrl.Result{}, err
	}

	for _, template := range nsClass.Spec.Resources {

		obj := template.DeepCopy()

		obj.SetNamespace(ns.Name)

		if err := r.applyResource(ctx, obj); err != nil {
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

func (r *NamespaceReconciler) applyResource(
	ctx context.Context,
	obj *unstructured.Unstructured,
) error {

	var existing unstructured.Unstructured
	existing.SetGroupVersionKind(obj.GroupVersionKind())

	key := client.ObjectKey{
		Namespace: obj.GetNamespace(),
		Name:      obj.GetName(),
	}

	err := r.Get(ctx, key, &existing)

	if err != nil {
		return r.Create(ctx, obj)
	}

	obj.SetResourceVersion(existing.GetResourceVersion())

	return r.Update(ctx, obj)
}

func (r *NamespaceReconciler) SetupWithManager(
	mgr ctrl.Manager,
) error {

	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.Namespace{}).
		Complete(r)
}
