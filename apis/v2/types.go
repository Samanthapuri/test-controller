package v2

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type CustomData struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              CustomDataSpec   `json:"spec"`
	Status            CustomDataStatus `json:"status,omitempty"`
}

type CustomDataList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	CustomDataList  []CustomData `json:"items"`
}

type CustomDataSpec struct {
	// Add custom spec fields here
	Data []Data `json:"data,omitempty"`
}

type Data struct {
	// Add custom data fields here
	Name      string `json:"name,omitempty"`
	Value     string `json:"value,omitempty"`
	Sensitive bool   `json:"sensitive,omitempty"`
}

type CustomDataStatus struct {
	// Add custom status fields here
	Processed bool `json:"processed,omitempty"`
}
