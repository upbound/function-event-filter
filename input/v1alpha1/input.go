// Package v1alpha1 contains the input type for this Function
// +kubebuilder:object:generate=true
// +groupName=filter.event.fn.upbound.io
// +versionName=v1alpha1
package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// This isn't a custom resource, in the sense that we never install its CRD.
// It is a KRM-like object, so we generate a CRD to describe its schema.

// TODO: Add your input type here! It doesn't need to be called 'Input', you can
// rename it to anything you like.

// Input can be used to provide input to this Function.
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:resource:categories=crossplane
type Input struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Type of this event (Normal, Warning).
	// +optional
	Type string `json:"type"`
	// InvolvedObject specifies properties of the Object that can be used to
	// filter incoming events.
	// +optional
	InvolvedObject corev1.ObjectReference `json:"involvedObject" protobuf:"bytes,2,opt,name=involvedObject"`
}
