// +kubebuilder:object:generate=true
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

type NamespaceClassSpec struct {
	Resources []unstructured.Unstructured `json:"resources,omitempty"`
}

type NamespaceClassStatus struct {
}

//////////////////////////////////////////////////////
// ROOT OBJECT
//////////////////////////////////////////////////////

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
type NamespaceClass struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   NamespaceClassSpec   `json:"spec,omitempty"`
	Status NamespaceClassStatus `json:"status,omitempty"`
}

//////////////////////////////////////////////////////
// LIST
//////////////////////////////////////////////////////

// +kubebuilder:object:root=true
type NamespaceClassList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []NamespaceClass `json:"items"`
}
