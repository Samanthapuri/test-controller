package v2

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

const (
	GroupName    = "vijays.com"
	GroupVersion = "v2"

	CustomDataKind         = "CustomData"
	CustomDataResource     = "customdatas"
	CustomDataResourceFull = CustomDataResource + "." + GroupName
)

var (
	SchemeGroupVersion = schema.GroupVersion{Group: GroupName, Version: GroupVersion}
	SchemeBuilder      = &scheme.Builder{GroupVersion: SchemeGroupVersion}
	AddToScheme        = SchemeBuilder.AddToScheme
)

func init() {
	SchemeBuilder.Register(&CustomData{}, &CustomDataList{})
}

// Resource returns the GroupResource for a given resource name. Useful for
// building API errors that reference this group.
func Resource(resource string) schema.GroupResource {
	return SchemeGroupVersion.WithResource(resource).GroupResource()
}
