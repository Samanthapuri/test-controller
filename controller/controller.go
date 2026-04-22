/*
Package controller implements a controller-runtime Reconciler for the
CustomData CRD.

For each CustomData resource the reconciler partitions spec.data into two
groups:

  - entries with Sensitive=true  -> Secret    (<name>-secret)
  - entries with Sensitive=false -> ConfigMap (<name>-config)

The managed objects carry a controller OwnerReference back to the CustomData,
so Kubernetes garbage-collects them when the CR is deleted. Reconciliation is
idempotent: a SHA-256 content hash is stored on each owned object so we only
issue an Update when the desired content drifts from what's stored on the API
server. Owned Secret/ConfigMap changes are watched, so an out-of-band edit is
reverted on the next reconcile. Finally, every reconcile returns a
RequeueAfter so the controller re-checks its children on a fixed cadence even
if no watch event fires.
*/
package controller

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"time"

	v2 "github.com/Samanthapuri/test-controller/apis/v2"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

const (
	// ResyncPeriod is the cadence at which each CustomData is re-reconciled,
	// even in the absence of watch events. This guards against controllers
	// missing events due to cache hiccups or API unavailability.
	ResyncPeriod = 30 * time.Second

	// ErrorRequeuePeriod is how quickly we retry after a transient error.
	ErrorRequeuePeriod = 5 * time.Second

	configMapSuffix = "-config"
	secretSuffix    = "-secret"

	labelManagedBy = "app.kubernetes.io/managed-by"
	labelOwner     = "customdata.vijays.com/owner"
	labelComponent = "app.kubernetes.io/component"

	annotationContentHash = "customdata.vijays.com/content-hash"

	managerName = "customdata-controller"
)

// CustomDataReconciler reconciles CustomData resources.
type CustomDataReconciler struct {
	client client.Client
	scheme *runtime.Scheme
}

// Reconcile brings the cluster state in line with the spec of a single
// CustomData resource.
func (r *CustomDataReconciler) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	logger := log.FromContext(ctx).WithValues("customdata", req.NamespacedName)

	cd := &v2.CustomData{}
	if err := r.client.Get(ctx, req.NamespacedName, cd); err != nil {
		if apierrors.IsNotFound(err) {
			// Owned objects are cleaned up by Kubernetes GC via owner refs.
			return reconcile.Result{}, nil
		}
		return reconcile.Result{RequeueAfter: ErrorRequeuePeriod}, fmt.Errorf("fetch CustomData: %w", err)
	}

	if !cd.DeletionTimestamp.IsZero() {
		// Owner references handle deletion.
		return reconcile.Result{}, nil
	}

	cmData, secretData := partition(cd.Spec.Data)

	cmName, err := r.reconcileConfigMap(ctx, cd, cmData)
	if err != nil {
		logger.Error(err, "reconcile ConfigMap")
		return reconcile.Result{RequeueAfter: ErrorRequeuePeriod}, err
	}

	secretName, err := r.reconcileSecret(ctx, cd, secretData)
	if err != nil {
		logger.Error(err, "reconcile Secret")
		return reconcile.Result{RequeueAfter: ErrorRequeuePeriod}, err
	}

	if err := r.updateStatus(ctx, cd, cmName, secretName); err != nil {
		logger.Error(err, "update status")
		return reconcile.Result{RequeueAfter: ErrorRequeuePeriod}, err
	}

	return reconcile.Result{RequeueAfter: ResyncPeriod}, nil
}

// partition splits data entries by their Sensitive flag.
func partition(entries []v2.Data) (cm map[string]string, sec map[string][]byte) {
	cm = map[string]string{}
	sec = map[string][]byte{}
	for _, d := range entries {
		if d.Name == "" {
			continue
		}
		if d.Sensitive {
			sec[d.Name] = []byte(d.Value)
		} else {
			cm[d.Name] = d.Value
		}
	}
	return cm, sec
}

// reconcileConfigMap ensures a ConfigMap exists with the desired non-sensitive
// data. Returns the managed object's name (empty when it was deleted because
// no non-sensitive entries were requested).
func (r *CustomDataReconciler) reconcileConfigMap(ctx context.Context, cd *v2.CustomData, data map[string]string) (string, error) {
	name := cd.Name + configMapSuffix
	key := types.NamespacedName{Namespace: cd.Namespace, Name: name}
	desiredHash := hashStringMap(data)

	existing := &corev1.ConfigMap{}
	err := r.client.Get(ctx, key, existing)
	switch {
	case apierrors.IsNotFound(err):
		if len(data) == 0 {
			return "", nil
		}
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name:        name,
				Namespace:   cd.Namespace,
				Labels:      managedLabels(cd, "configmap"),
				Annotations: map[string]string{annotationContentHash: desiredHash},
			},
			Data: data,
		}
		if err := controllerutil.SetControllerReference(cd, cm, r.scheme); err != nil {
			return "", fmt.Errorf("set owner on ConfigMap: %w", err)
		}
		if err := r.client.Create(ctx, cm); err != nil {
			return "", fmt.Errorf("create ConfigMap: %w", err)
		}
		return name, nil

	case err != nil:
		return "", fmt.Errorf("get ConfigMap: %w", err)
	}

	if len(data) == 0 {
		if err := r.client.Delete(ctx, existing); err != nil && !apierrors.IsNotFound(err) {
			return "", fmt.Errorf("delete ConfigMap: %w", err)
		}
		return "", nil
	}

	// Compare the authoritative data (not just our hash annotation): an
	// out-of-band edit will change existing.Data without touching the
	// annotation, so we must inspect the real content to detect drift.
	if stringMapsEqual(existing.Data, data) &&
		hasAllLabels(existing.Labels, managedLabels(cd, "configmap")) &&
		existing.Annotations[annotationContentHash] == desiredHash {
		return name, nil
	}

	existing.Data = data
	// BinaryData could have been added out-of-band; clear it so the CR is
	// the single source of truth for the object's content.
	existing.BinaryData = nil
	setAnnotation(&existing.ObjectMeta, annotationContentHash, desiredHash)
	applyLabels(&existing.ObjectMeta, managedLabels(cd, "configmap"))
	if err := r.client.Update(ctx, existing); err != nil {
		return "", fmt.Errorf("update ConfigMap: %w", err)
	}
	return name, nil
}

// reconcileSecret mirrors reconcileConfigMap for the sensitive subset.
func (r *CustomDataReconciler) reconcileSecret(ctx context.Context, cd *v2.CustomData, data map[string][]byte) (string, error) {
	name := cd.Name + secretSuffix
	key := types.NamespacedName{Namespace: cd.Namespace, Name: name}
	desiredHash := hashBytesMap(data)

	existing := &corev1.Secret{}
	err := r.client.Get(ctx, key, existing)
	switch {
	case apierrors.IsNotFound(err):
		if len(data) == 0 {
			return "", nil
		}
		s := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:        name,
				Namespace:   cd.Namespace,
				Labels:      managedLabels(cd, "secret"),
				Annotations: map[string]string{annotationContentHash: desiredHash},
			},
			Type: corev1.SecretTypeOpaque,
			Data: data,
		}
		if err := controllerutil.SetControllerReference(cd, s, r.scheme); err != nil {
			return "", fmt.Errorf("set owner on Secret: %w", err)
		}
		if err := r.client.Create(ctx, s); err != nil {
			return "", fmt.Errorf("create Secret: %w", err)
		}
		return name, nil

	case err != nil:
		return "", fmt.Errorf("get Secret: %w", err)
	}

	if len(data) == 0 {
		if err := r.client.Delete(ctx, existing); err != nil && !apierrors.IsNotFound(err) {
			return "", fmt.Errorf("delete Secret: %w", err)
		}
		return "", nil
	}

	// Compare the authoritative data so out-of-band edits to existing.Data
	// (which leave our hash annotation untouched) are still caught.
	if bytesMapsEqual(existing.Data, data) &&
		existing.Type == corev1.SecretTypeOpaque &&
		hasAllLabels(existing.Labels, managedLabels(cd, "secret")) &&
		existing.Annotations[annotationContentHash] == desiredHash {
		return name, nil
	}

	existing.Data = data
	// StringData is merged into Data server-side; clear it so subsequent
	// GETs reflect exactly what the CR declares.
	existing.StringData = nil
	existing.Type = corev1.SecretTypeOpaque
	setAnnotation(&existing.ObjectMeta, annotationContentHash, desiredHash)
	applyLabels(&existing.ObjectMeta, managedLabels(cd, "secret"))
	if err := r.client.Update(ctx, existing); err != nil {
		return "", fmt.Errorf("update Secret: %w", err)
	}
	return name, nil
}

// updateStatus writes the observed reconciliation result back to the CR. It
// short-circuits when nothing meaningful changed to avoid write amplification.
func (r *CustomDataReconciler) updateStatus(ctx context.Context, cd *v2.CustomData, cmName, secretName string) error {
	now := metav1.NewTime(time.Now())
	desired := v2.CustomDataStatus{
		ObservedGeneration: cd.Generation,
		Processed:          true,
		ConfigMapName:      cmName,
		SecretName:         secretName,
		LastReconcileTime:  &now,
	}

	if statusEqualIgnoringTime(cd.Status, desired) {
		return nil
	}

	cd.Status = desired
	return r.client.Status().Update(ctx, cd)
}

func statusEqualIgnoringTime(a, b v2.CustomDataStatus) bool {
	return a.ObservedGeneration == b.ObservedGeneration &&
		a.Processed == b.Processed &&
		a.ConfigMapName == b.ConfigMapName &&
		a.SecretName == b.SecretName
}

// ---------- helpers ----------

func managedLabels(cd *v2.CustomData, component string) map[string]string {
	return map[string]string{
		labelManagedBy: managerName,
		labelOwner:     cd.Name,
		labelComponent: component,
	}
}

func stringMapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok || bv != v {
			return false
		}
	}
	return true
}

func bytesMapsEqual(a, b map[string][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		bv, ok := b[k]
		if !ok || !bytesEqual(v, bv) {
			return false
		}
	}
	return true
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func hasAllLabels(got, want map[string]string) bool {
	for k, v := range want {
		if got[k] != v {
			return false
		}
	}
	return true
}

func applyLabels(meta *metav1.ObjectMeta, labels map[string]string) {
	if meta.Labels == nil {
		meta.Labels = map[string]string{}
	}
	for k, v := range labels {
		meta.Labels[k] = v
	}
}

func setAnnotation(meta *metav1.ObjectMeta, k, v string) {
	if meta.Annotations == nil {
		meta.Annotations = map[string]string{}
	}
	meta.Annotations[k] = v
}

func hashStringMap(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	h := sha256.New()
	for _, k := range keys {
		_, _ = h.Write([]byte(k))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write([]byte(m[k]))
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func hashBytesMap(m map[string][]byte) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	h := sha256.New()
	for _, k := range keys {
		_, _ = h.Write([]byte(k))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write(m[k])
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// AddToManager wires the reconciler into the supplied manager. It watches
// CustomData primary resources and any ConfigMap / Secret objects that it
// owns so that tampering with a managed child triggers a reconcile.
func AddToManager(mgr manager.Manager, concurrency int) error {
	r := &CustomDataReconciler{
		client: mgr.GetClient(),
		scheme: mgr.GetScheme(),
	}

	return ctrl.NewControllerManagedBy(mgr).
		Named(managerName).
		For(&v2.CustomData{}).
		Owns(&corev1.ConfigMap{}).
		Owns(&corev1.Secret{}).
		WithOptions(controller.Options{MaxConcurrentReconciles: concurrency}).
		Complete(r)
}
