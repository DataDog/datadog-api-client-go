// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RulePolicyScopeDiagnosticsEntry The parts of the scope of one entity kind that the policy scope cannot express.
type RulePolicyScopeDiagnosticsEntry struct {
	// Query terms that the policy scope drops.
	DroppedFields []RulePolicyScopeDiagnosticsTerm `json:"dropped_fields"`
	// The entity kind.
	Kind string `json:"kind"`
	// Query terms that the policy scope cannot model, such as comparisons or ranges.
	UnsupportedNodes []RulePolicyScopeDiagnosticsTerm `json:"unsupported_nodes,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRulePolicyScopeDiagnosticsEntry instantiates a new RulePolicyScopeDiagnosticsEntry object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRulePolicyScopeDiagnosticsEntry(droppedFields []RulePolicyScopeDiagnosticsTerm, kind string) *RulePolicyScopeDiagnosticsEntry {
	this := RulePolicyScopeDiagnosticsEntry{}
	this.DroppedFields = droppedFields
	this.Kind = kind
	return &this
}

// NewRulePolicyScopeDiagnosticsEntryWithDefaults instantiates a new RulePolicyScopeDiagnosticsEntry object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRulePolicyScopeDiagnosticsEntryWithDefaults() *RulePolicyScopeDiagnosticsEntry {
	this := RulePolicyScopeDiagnosticsEntry{}
	return &this
}

// GetDroppedFields returns the DroppedFields field value.
func (o *RulePolicyScopeDiagnosticsEntry) GetDroppedFields() []RulePolicyScopeDiagnosticsTerm {
	if o == nil {
		var ret []RulePolicyScopeDiagnosticsTerm
		return ret
	}
	return o.DroppedFields
}

// GetDroppedFieldsOk returns a tuple with the DroppedFields field value
// and a boolean to check if the value has been set.
func (o *RulePolicyScopeDiagnosticsEntry) GetDroppedFieldsOk() (*[]RulePolicyScopeDiagnosticsTerm, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DroppedFields, true
}

// SetDroppedFields sets field value.
func (o *RulePolicyScopeDiagnosticsEntry) SetDroppedFields(v []RulePolicyScopeDiagnosticsTerm) {
	o.DroppedFields = v
}

// GetKind returns the Kind field value.
func (o *RulePolicyScopeDiagnosticsEntry) GetKind() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Kind
}

// GetKindOk returns a tuple with the Kind field value
// and a boolean to check if the value has been set.
func (o *RulePolicyScopeDiagnosticsEntry) GetKindOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Kind, true
}

// SetKind sets field value.
func (o *RulePolicyScopeDiagnosticsEntry) SetKind(v string) {
	o.Kind = v
}

// GetUnsupportedNodes returns the UnsupportedNodes field value if set, zero value otherwise.
func (o *RulePolicyScopeDiagnosticsEntry) GetUnsupportedNodes() []RulePolicyScopeDiagnosticsTerm {
	if o == nil || o.UnsupportedNodes == nil {
		var ret []RulePolicyScopeDiagnosticsTerm
		return ret
	}
	return o.UnsupportedNodes
}

// GetUnsupportedNodesOk returns a tuple with the UnsupportedNodes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RulePolicyScopeDiagnosticsEntry) GetUnsupportedNodesOk() (*[]RulePolicyScopeDiagnosticsTerm, bool) {
	if o == nil || o.UnsupportedNodes == nil {
		return nil, false
	}
	return &o.UnsupportedNodes, true
}

// HasUnsupportedNodes returns a boolean if a field has been set.
func (o *RulePolicyScopeDiagnosticsEntry) HasUnsupportedNodes() bool {
	return o != nil && o.UnsupportedNodes != nil
}

// SetUnsupportedNodes gets a reference to the given []RulePolicyScopeDiagnosticsTerm and assigns it to the UnsupportedNodes field.
func (o *RulePolicyScopeDiagnosticsEntry) SetUnsupportedNodes(v []RulePolicyScopeDiagnosticsTerm) {
	o.UnsupportedNodes = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RulePolicyScopeDiagnosticsEntry) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["dropped_fields"] = o.DroppedFields
	toSerialize["kind"] = o.Kind
	if o.UnsupportedNodes != nil {
		toSerialize["unsupported_nodes"] = o.UnsupportedNodes
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RulePolicyScopeDiagnosticsEntry) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DroppedFields    *[]RulePolicyScopeDiagnosticsTerm `json:"dropped_fields"`
		Kind             *string                           `json:"kind"`
		UnsupportedNodes []RulePolicyScopeDiagnosticsTerm  `json:"unsupported_nodes,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DroppedFields == nil {
		return fmt.Errorf("required field dropped_fields missing")
	}
	if all.Kind == nil {
		return fmt.Errorf("required field kind missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"dropped_fields", "kind", "unsupported_nodes"})
	} else {
		return err
	}
	o.DroppedFields = *all.DroppedFields
	o.Kind = *all.Kind
	o.UnsupportedNodes = all.UnsupportedNodes

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
