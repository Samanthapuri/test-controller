package apis

import (
	v2 "github.com/Samanthapuri/test-controller/apis/v2"

	"k8s.io/apimachinery/pkg/runtime"
)

func AddToScheme(s *runtime.Scheme) error {
	schemeBuilders := runtime.SchemeBuilder{
		v2.AddToScheme,
	}

	return schemeBuilders.AddToScheme(s)
}
