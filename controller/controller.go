package controller

import (
	"context"
	"time"

	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/controller-runtime/pkg/source"
)

// log is the logger for this module.

// CouchbaseClusterReconciler is a reconciler object that implements to Reconciler interface
// as defined by the controller-runtime.
type CustomDataReconciler struct {
	client            client.Client
	operatorStartTime time.Time
}

// CouchbaseEncryptionKeyReconciler reconciles CouchbaseEncryptionKey resources to remove
// per-cluster finalizers when their corresponding cluster no longer exists.

func (r *CustomDataReconciler) Reconcile(_ context.Context, request reconcile.Request) (reconcile.Result, error) {

	requeueResult := reconcile.Result{
		RequeueAfter: 10 * time.Second,
	}
	return requeueResult, nil
}

func AddToManager(mgr manager.Manager, concurrency int) error {
	r := &CustomDataReconciler{
		client:            mgr.GetClient(),
		operatorStartTime: time.Now(),
	}

	options := controller.Options{
		Reconciler:              r,
		MaxConcurrentReconciles: concurrency,
	}

	c, err := controller.New("test-controller", mgr, options)
	if err != nil {
		return err
	}

	// Register Cluster controller to handle cluster reconciliation
	src := source.Kind(mgr.GetCache(), &v2.CustomData{})
	if err := c.Watch(src, &handler.EnqueueRequestForObject{}); err != nil {
		return err
	}
	return c.Watch(src, &handler.EnqueueRequestForObject{})
}
