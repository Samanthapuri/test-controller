package v2

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,shortName=cdata
// +kubebuilder:printcolumn:name="Processed",type=boolean,JSONPath=`.status.processed`
// +kubebuilder:printcolumn:name="ConfigMap",type=string,JSONPath=`.status.configMapName`
// +kubebuilder:printcolumn:name="Secret",type=string,JSONPath=`.status.secretName`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// CustomData is the Schema for the customdatas API. It declares a set of key/value
// pairs; non-sensitive entries are materialized into a ConfigMap, while entries
// marked as Sensitive=true are materialized into a Secret.
type CustomData struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   CustomDataSpec   `json:"spec"`
	Status CustomDataStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// CustomDataList contains a list of CustomData.
type CustomDataList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []CustomData `json:"items"`
}

// CustomDataSpec defines the desired state of CustomData.
type CustomDataSpec struct {
	// Data is the list of key/value entries projected to a ConfigMap or Secret.
	// +optional
	Data []Data `json:"data,omitempty"`
}

// Data is a single key/value entry.
type Data struct {
	// Name is the key used in the resulting ConfigMap / Secret. Must be a valid
	// Kubernetes data key (alphanumerics, '-', '_', '.').
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// Value is the data associated with Name. Stored as a string; for Secrets it
	// is automatically base64-encoded by the API server.
	// +optional
	Value string `json:"value,omitempty"`

	// Sensitive, when true, causes the entry to be projected into the owned
	// Secret rather than the ConfigMap.
	// +optional
	Sensitive bool `json:"sensitive,omitempty"`
}

// CustomDataStatus captures the observed state of CustomData.
type CustomDataStatus struct {
	// ObservedGeneration is the .metadata.generation observed by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Processed indicates the last reconciliation finished without error.
	// +optional
	Processed bool `json:"processed,omitempty"`

	// ConfigMapName is the name of the managed ConfigMap (empty if not needed).
	// +optional
	ConfigMapName string `json:"configMapName,omitempty"`

	// SecretName is the name of the managed Secret (empty if not needed).
	// +optional
	SecretName string `json:"secretName,omitempty"`

	// LastReconcileTime is the timestamp of the last successful reconciliation.
	// +optional
	LastReconcileTime *metav1.Time `json:"lastReconcileTime,omitempty"`
}
