// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentKnowledgeProvenance Read-only provenance information for a learned situational knowledge entry, or `null` for manually authored entries.
type SecurityAgentKnowledgeProvenance struct {
	// Human-readable key or label of the originating case, if applicable.
	CaseKey datadog.NullableString `json:"case_key,omitempty"`
	// Relative Datadog URL path to the originating case, if applicable.
	CasePath datadog.NullableString `json:"case_path,omitempty"`
	// Identifier of the learning run or source item, if available.
	SourceId datadog.NullableString `json:"source_id,omitempty"`
	// Origin of the learned entry. Always `analyst_learning`.
	SourceType string `json:"source_type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentKnowledgeProvenance instantiates a new SecurityAgentKnowledgeProvenance object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentKnowledgeProvenance(sourceType string) *SecurityAgentKnowledgeProvenance {
	this := SecurityAgentKnowledgeProvenance{}
	this.SourceType = sourceType
	return &this
}

// NewSecurityAgentKnowledgeProvenanceWithDefaults instantiates a new SecurityAgentKnowledgeProvenance object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentKnowledgeProvenanceWithDefaults() *SecurityAgentKnowledgeProvenance {
	this := SecurityAgentKnowledgeProvenance{}
	return &this
}

// GetCaseKey returns the CaseKey field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentKnowledgeProvenance) GetCaseKey() string {
	if o == nil || o.CaseKey.Get() == nil {
		var ret string
		return ret
	}
	return *o.CaseKey.Get()
}

// GetCaseKeyOk returns a tuple with the CaseKey field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentKnowledgeProvenance) GetCaseKeyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.CaseKey.Get(), o.CaseKey.IsSet()
}

// HasCaseKey returns a boolean if a field has been set.
func (o *SecurityAgentKnowledgeProvenance) HasCaseKey() bool {
	return o != nil && o.CaseKey.IsSet()
}

// SetCaseKey gets a reference to the given datadog.NullableString and assigns it to the CaseKey field.
func (o *SecurityAgentKnowledgeProvenance) SetCaseKey(v string) {
	o.CaseKey.Set(&v)
}

// SetCaseKeyNil sets the value for CaseKey to be an explicit nil.
func (o *SecurityAgentKnowledgeProvenance) SetCaseKeyNil() {
	o.CaseKey.Set(nil)
}

// UnsetCaseKey ensures that no value is present for CaseKey, not even an explicit nil.
func (o *SecurityAgentKnowledgeProvenance) UnsetCaseKey() {
	o.CaseKey.Unset()
}

// GetCasePath returns the CasePath field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentKnowledgeProvenance) GetCasePath() string {
	if o == nil || o.CasePath.Get() == nil {
		var ret string
		return ret
	}
	return *o.CasePath.Get()
}

// GetCasePathOk returns a tuple with the CasePath field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentKnowledgeProvenance) GetCasePathOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.CasePath.Get(), o.CasePath.IsSet()
}

// HasCasePath returns a boolean if a field has been set.
func (o *SecurityAgentKnowledgeProvenance) HasCasePath() bool {
	return o != nil && o.CasePath.IsSet()
}

// SetCasePath gets a reference to the given datadog.NullableString and assigns it to the CasePath field.
func (o *SecurityAgentKnowledgeProvenance) SetCasePath(v string) {
	o.CasePath.Set(&v)
}

// SetCasePathNil sets the value for CasePath to be an explicit nil.
func (o *SecurityAgentKnowledgeProvenance) SetCasePathNil() {
	o.CasePath.Set(nil)
}

// UnsetCasePath ensures that no value is present for CasePath, not even an explicit nil.
func (o *SecurityAgentKnowledgeProvenance) UnsetCasePath() {
	o.CasePath.Unset()
}

// GetSourceId returns the SourceId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentKnowledgeProvenance) GetSourceId() string {
	if o == nil || o.SourceId.Get() == nil {
		var ret string
		return ret
	}
	return *o.SourceId.Get()
}

// GetSourceIdOk returns a tuple with the SourceId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentKnowledgeProvenance) GetSourceIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.SourceId.Get(), o.SourceId.IsSet()
}

// HasSourceId returns a boolean if a field has been set.
func (o *SecurityAgentKnowledgeProvenance) HasSourceId() bool {
	return o != nil && o.SourceId.IsSet()
}

// SetSourceId gets a reference to the given datadog.NullableString and assigns it to the SourceId field.
func (o *SecurityAgentKnowledgeProvenance) SetSourceId(v string) {
	o.SourceId.Set(&v)
}

// SetSourceIdNil sets the value for SourceId to be an explicit nil.
func (o *SecurityAgentKnowledgeProvenance) SetSourceIdNil() {
	o.SourceId.Set(nil)
}

// UnsetSourceId ensures that no value is present for SourceId, not even an explicit nil.
func (o *SecurityAgentKnowledgeProvenance) UnsetSourceId() {
	o.SourceId.Unset()
}

// GetSourceType returns the SourceType field value.
func (o *SecurityAgentKnowledgeProvenance) GetSourceType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.SourceType
}

// GetSourceTypeOk returns a tuple with the SourceType field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentKnowledgeProvenance) GetSourceTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceType, true
}

// SetSourceType sets field value.
func (o *SecurityAgentKnowledgeProvenance) SetSourceType(v string) {
	o.SourceType = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentKnowledgeProvenance) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CaseKey.IsSet() {
		toSerialize["case_key"] = o.CaseKey.Get()
	}
	if o.CasePath.IsSet() {
		toSerialize["case_path"] = o.CasePath.Get()
	}
	if o.SourceId.IsSet() {
		toSerialize["source_id"] = o.SourceId.Get()
	}
	toSerialize["source_type"] = o.SourceType

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentKnowledgeProvenance) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CaseKey    datadog.NullableString `json:"case_key,omitempty"`
		CasePath   datadog.NullableString `json:"case_path,omitempty"`
		SourceId   datadog.NullableString `json:"source_id,omitempty"`
		SourceType *string                `json:"source_type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.SourceType == nil {
		return fmt.Errorf("required field source_type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"case_key", "case_path", "source_id", "source_type"})
	} else {
		return err
	}
	o.CaseKey = all.CaseKey
	o.CasePath = all.CasePath
	o.SourceId = all.SourceId
	o.SourceType = *all.SourceType

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}

// NullableSecurityAgentKnowledgeProvenance handles when a null is used for SecurityAgentKnowledgeProvenance.
type NullableSecurityAgentKnowledgeProvenance struct {
	value *SecurityAgentKnowledgeProvenance
	isSet bool
}

// Get returns the associated value.
func (v NullableSecurityAgentKnowledgeProvenance) Get() *SecurityAgentKnowledgeProvenance {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableSecurityAgentKnowledgeProvenance) Set(val *SecurityAgentKnowledgeProvenance) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableSecurityAgentKnowledgeProvenance) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag/
func (v *NullableSecurityAgentKnowledgeProvenance) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableSecurityAgentKnowledgeProvenance initializes the struct as if Set has been called.
func NewNullableSecurityAgentKnowledgeProvenance(val *SecurityAgentKnowledgeProvenance) *NullableSecurityAgentKnowledgeProvenance {
	return &NullableSecurityAgentKnowledgeProvenance{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableSecurityAgentKnowledgeProvenance) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableSecurityAgentKnowledgeProvenance) UnmarshalJSON(src []byte) error {
	v.isSet = true

	// this object is nullable so check if the payload is null or empty string
	if string(src) == "" || string(src) == "{}" {
		return nil
	}

	return datadog.Unmarshal(src, &v.value)
}
