/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

SPDX-License-Identifier: Apache-2.0
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// TriggerDefinition is the CUE template of a trigger source, found by its
// name, the source's type, in vela-system. Its template declares what to
// watch, poll or schedule, decides on each event whether the trigger fires,
// and gives an output that the trigger records.
// +kubebuilder:object:root=true
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
type TriggerDefinition struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec TriggerDefinitionSpec `json:"spec"`
}

// TriggerDefinitionSpec is a TriggerDefinition's templates.
type TriggerDefinitionSpec struct {
	// Templates by file name; main.cue is the one run.
	Templates map[string]string `json:"templates"`
	// +optional
	// +nullable
	// +kubebuilder:pruning:PreserveUnknownFields
	Attributes *runtime.RawExtension `json:"attributes,omitempty"`
}

// +kubebuilder:object:root=true

// TriggerDefinitionList is a list of TriggerDefinitions.
type TriggerDefinitionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TriggerDefinition `json:"items"`
}
