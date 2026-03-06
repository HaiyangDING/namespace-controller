package controllers

import (
	"context"
	"fmt"

	v1alpha1 "namespaceclass-controller/api/v1alpha1"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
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
		// Namespace no longer has a NamespaceClass label – remove any resources
		// previously applied by any NamespaceClass.
		if err := r.cleanupAllNamespaceClasses(ctx, &ns); err != nil {
			return ctrl.Result{}, err
		}

		return ctrl.Result{}, nil
	}

	var nsClass v1alpha1.NamespaceClass
	err := r.Get(ctx, client.ObjectKey{Name: className}, &nsClass)
	if err != nil {
		if apierrors.IsNotFound(err) {
			// The referenced NamespaceClass no longer exists – ensure all
			// class-applied resources are removed.
			if err := r.cleanupAllNamespaceClasses(ctx, &ns); err != nil {
				return ctrl.Result{}, err
			}

			return ctrl.Result{}, nil
		}

		return ctrl.Result{}, err
	}

	// Ensure resources from any other NamespaceClass are removed when the
	// namespace is (re)assigned to a new class.
	if err := r.cleanupOtherNamespaceClasses(ctx, &ns, nsClass.Name); err != nil {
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

func (r *NamespaceReconciler) deleteResource(
	ctx context.Context,
	obj *unstructured.Unstructured,
) error {

	var existing unstructured.Unstructured
	existing.SetGroupVersionKind(obj.GroupVersionKind())

	key := client.ObjectKey{
		Namespace: obj.GetNamespace(),
		Name:      obj.GetName(),
	}

	if err := r.Get(ctx, key, &existing); err != nil {
		return client.IgnoreNotFound(err)
	}

	return r.Delete(ctx, &existing)
}

// cleanupAllNamespaceClasses removes any resources that would be applied by any
// NamespaceClass for the given namespace.
func (r *NamespaceReconciler) cleanupAllNamespaceClasses(
	ctx context.Context,
	ns *corev1.Namespace,
) error {

	var classList v1alpha1.NamespaceClassList
	if err := r.List(ctx, &classList); err != nil {
		return err
	}

	for _, nsClass := range classList.Items {
		for _, template := range nsClass.Spec.Resources {
			obj := template.DeepCopy()
			obj.SetNamespace(ns.Name)

			if err := r.deleteResource(ctx, obj); err != nil {
				return err
			}
		}
	}

	return nil
}

// cleanupOtherNamespaceClasses removes resources for all NamespaceClasses
// except the one identified by keepClassName for the given namespace.
func (r *NamespaceReconciler) cleanupOtherNamespaceClasses(
	ctx context.Context,
	ns *corev1.Namespace,
	keepClassName string,
) error {

	var classList v1alpha1.NamespaceClassList
	if err := r.List(ctx, &classList); err != nil {
		return err
	}

	// Build a set of resources declared by the kept class to avoid deleting them.
	keepSet := make(map[string]struct{})
	for _, cls := range classList.Items {
		if cls.Name == keepClassName {
			for _, t := range cls.Spec.Resources {
				obj := t.DeepCopy()
				keepSet[resourceKey(obj)] = struct{}{}
			}
			break
		}
	}

	for _, nsClass := range classList.Items {
		if nsClass.Name == keepClassName {
			continue
		}

		for _, template := range nsClass.Spec.Resources {
			obj := template.DeepCopy()
			obj.SetNamespace(ns.Name)

			// skip deletion if the kept class also declares this resource
			if _, ok := keepSet[resourceKey(obj)]; ok {
				continue
			}

			if err := r.deleteResource(ctx, obj); err != nil {
				return err
			}
		}
	}

	return nil
}

// resourceKey returns a stable key for a resource based on its GVK and name.
func resourceKey(obj *unstructured.Unstructured) string {
	gvk := obj.GroupVersionKind()
	return fmt.Sprintf("%s|%s|%s|%s", gvk.Group, gvk.Version, gvk.Kind, obj.GetName())
}

// enqueueNamespacesForClass enqueues reconcile requests for all namespaces that
// reference the given NamespaceClass via the NamespaceClass label.
func (r *NamespaceReconciler) enqueueNamespacesForClass(
	ctx context.Context,
	obj client.Object,
) []reconcile.Request {

	nsClass, ok := obj.(*v1alpha1.NamespaceClass)
	if !ok {
		return nil
	}

	var nsList corev1.NamespaceList
	if err := r.List(
		ctx,
		&nsList,
		client.MatchingLabels{
			NamespaceClassLabel: nsClass.Name,
		},
	); err != nil {
		return nil
	}

	requests := make([]reconcile.Request, 0, len(nsList.Items))

	for _, ns := range nsList.Items {
		requests = append(
			requests,
			reconcile.Request{
				NamespacedName: types.NamespacedName{
					Name: ns.Name,
				},
			},
		)
	}

	return requests
}

func (r *NamespaceReconciler) SetupWithManager(
	mgr ctrl.Manager,
) error {

	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.Namespace{}).
		Watches(
			&v1alpha1.NamespaceClass{},
			handler.EnqueueRequestsFromMapFunc(r.enqueueNamespacesForClass),
		).
		Complete(r)
}
