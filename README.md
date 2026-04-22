# test-controller

A minimal Kubernetes controller that reconciles a `CustomData` CRD
(`vijays.com/v2`) into owned `ConfigMap` and `Secret` objects.

For each `CustomData` resource the controller walks `spec.data[]` and
partitions entries by the `sensitive` flag:

| `sensitive` | Destination                     |
|-------------|---------------------------------|
| `false`     | `ConfigMap/<name>-config`       |
| `true`      | `Secret/<name>-secret` (Opaque) |

Both objects carry an owner reference back to the `CustomData`, so
Kubernetes garbage-collects them when the CR is deleted. The controller
stores a SHA-256 content hash on each managed object, so updates only fire
when the data actually drifts. It also `Owns` both object kinds, so any
out-of-band edit to a managed `ConfigMap`/`Secret` triggers a reconcile that
restores the desired content. Every reconciliation returns a
`RequeueAfter = 30s` so the loop self-heals on a fixed cadence even if watch
events are missed.

## Layout

```
apis/v2/                 CRD Go types + DeepCopy + scheme registration
controller/              Reconciler implementation
config/crd/              CRD manifest
config/samples/          Example CustomData
main.go                  Manager entry point
```

## Run locally

```bash
# install the CRD into the target cluster
kubectl apply -f config/crd/customdatas.vijays.com.yaml

# run the controller (uses your current kubeconfig)
go run . --leader-elect=false

# in another shell, apply the sample and watch it materialize
kubectl apply -f config/samples/customdata_sample.yaml
kubectl get customdata example -o wide
kubectl get configmap example-config -o yaml
kubectl get secret    example-secret -o yaml
```

## Flags

| Flag                           | Default                 | Purpose                                |
|--------------------------------|-------------------------|----------------------------------------|
| `--metrics-bind-address`       | `:8081`                 | Prometheus scrape endpoint             |
| `--health-probe-bind-address`  | `:8080`                 | `/healthz` + `/readyz`                 |
| `--leader-elect`               | `true`                  | Enable leader election                 |
| `--leader-election-id`         | `customdata-controller` | Lease name                             |
| `--leader-election-namespace`  | *(pod namespace)*       | Lease namespace                        |
| `--max-concurrent-reconciles`  | `2`                     | Reconcile worker fan-out               |
