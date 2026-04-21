package v2

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

const (
	CustomDataCRDResourceKind   = "CustomData"
	CustomDataCRDResourcePlural = "CustomDatas"

	GroupVersion = "v2"
	GroupName    = "vijays.com"
	Group        = GroupName + "/" + GroupVersion

	CustomDataCRDName = CustomDataCRDResourcePlural + "." + GroupName
)

var (
	SchemeGroupVersion = schema.GroupVersion{Group: GroupName, Version: GroupVersion}

	SchemeBuilder = &scheme.Builder{GroupVersion: SchemeGroupVersion}

	AddToScheme = SchemeBuilder.AddToScheme
)

func init() {
	SchemeBuilder.Register(&CustomData{}, &CustomDataList{})
}

func Resource(resource string) schema.GroupResource {
	switch resource {
	case "customdata":
		return schema.GroupResource{Group: GroupName, Resource: CustomDataCRDResourceKind}
	default:
		return schema.GroupResource{}
	}
}
