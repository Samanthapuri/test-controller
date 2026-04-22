// Hand-maintained deepcopy functions for CustomData types. In a production
// project these are typically produced by controller-gen / deepcopy-gen; the
// equivalent signatures are reproduced here so the types satisfy
// runtime.Object without requiring code generation at build time.

package v2

import (
	"k8s.io/apimachinery/pkg/runtime"
)

// DeepCopyInto copies the receiver into out.
func (in *CustomData) DeepCopyInto(out *CustomData) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	in.Spec.DeepCopyInto(&out.Spec)
	in.Status.DeepCopyInto(&out.Status)
}

// DeepCopy creates a deep copy of CustomData.
func (in *CustomData) DeepCopy() *CustomData {
	if in == nil {
		return nil
	}
	out := new(CustomData)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyObject implements runtime.Object.
func (in *CustomData) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	return in.DeepCopy()
}

// DeepCopyInto copies the receiver into out.
func (in *CustomDataList) DeepCopyInto(out *CustomDataList) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ListMeta.DeepCopyInto(&out.ListMeta)
	if in.Items != nil {
		out.Items = make([]CustomData, len(in.Items))
		for i := range in.Items {
			in.Items[i].DeepCopyInto(&out.Items[i])
		}
	}
}

// DeepCopy creates a deep copy of CustomDataList.
func (in *CustomDataList) DeepCopy() *CustomDataList {
	if in == nil {
		return nil
	}
	out := new(CustomDataList)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyObject implements runtime.Object.
func (in *CustomDataList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	return in.DeepCopy()
}

// DeepCopyInto copies the receiver into out.
func (in *CustomDataSpec) DeepCopyInto(out *CustomDataSpec) {
	*out = *in
	if in.Data != nil {
		out.Data = make([]Data, len(in.Data))
		copy(out.Data, in.Data)
	}
}

// DeepCopy creates a deep copy of CustomDataSpec.
func (in *CustomDataSpec) DeepCopy() *CustomDataSpec {
	if in == nil {
		return nil
	}
	out := new(CustomDataSpec)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into out.
func (in *CustomDataStatus) DeepCopyInto(out *CustomDataStatus) {
	*out = *in
	if in.LastReconcileTime != nil {
		out.LastReconcileTime = in.LastReconcileTime.DeepCopy()
	}
}

// DeepCopy creates a deep copy of CustomDataStatus.
func (in *CustomDataStatus) DeepCopy() *CustomDataStatus {
	if in == nil {
		return nil
	}
	out := new(CustomDataStatus)
	in.DeepCopyInto(out)
	return out
}
