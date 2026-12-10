// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeSource Read-only. Where an entry Bits Security Analyst learned came from. `null` for entries saved by users and when
// the source cannot be resolved.
type SecurityAgentSituationalKnowledgeSource struct {
	// The name of the source item.
	Label datadog.NullableString `json:"label"`
	// When the source item was closed.
	ObservedAt datadog.NullableTime `json:"observed_at"`
	// The platform the entry was learned from. New values can appear without notice.
	PlatformType string `json:"platform_type"`
	// A relative link to the source item in Datadog.
	Url datadog.NullableString `json:"url"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSituationalKnowledgeSource instantiates a new SecurityAgentSituationalKnowledgeSource object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeSource(label datadog.NullableString, observedAt datadog.NullableTime, platformType string, url datadog.NullableString) *SecurityAgentSituationalKnowledgeSource {
	this := SecurityAgentSituationalKnowledgeSource{}
	this.Label = label
	this.ObservedAt = observedAt
	this.PlatformType = platformType
	this.Url = url
	return &this
}

// NewSecurityAgentSituationalKnowledgeSourceWithDefaults instantiates a new SecurityAgentSituationalKnowledgeSource object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeSourceWithDefaults() *SecurityAgentSituationalKnowledgeSource {
	this := SecurityAgentSituationalKnowledgeSource{}
	return &this
}

// GetLabel returns the Label field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityAgentSituationalKnowledgeSource) GetLabel() string {
	if o == nil || o.Label.Get() == nil {
		var ret string
		return ret
	}
	return *o.Label.Get()
}

// GetLabelOk returns a tuple with the Label field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeSource) GetLabelOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Label.Get(), o.Label.IsSet()
}

// SetLabel sets field value.
func (o *SecurityAgentSituationalKnowledgeSource) SetLabel(v string) {
	o.Label.Set(&v)
}

// GetObservedAt returns the ObservedAt field value.
// If the value is explicit nil, the zero value for time.Time will be returned.
func (o *SecurityAgentSituationalKnowledgeSource) GetObservedAt() time.Time {
	if o == nil || o.ObservedAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ObservedAt.Get()
}

// GetObservedAtOk returns a tuple with the ObservedAt field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeSource) GetObservedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ObservedAt.Get(), o.ObservedAt.IsSet()
}

// SetObservedAt sets field value.
func (o *SecurityAgentSituationalKnowledgeSource) SetObservedAt(v time.Time) {
	o.ObservedAt.Set(&v)
}

// GetPlatformType returns the PlatformType field value.
func (o *SecurityAgentSituationalKnowledgeSource) GetPlatformType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.PlatformType
}

// GetPlatformTypeOk returns a tuple with the PlatformType field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeSource) GetPlatformTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PlatformType, true
}

// SetPlatformType sets field value.
func (o *SecurityAgentSituationalKnowledgeSource) SetPlatformType(v string) {
	o.PlatformType = v
}

// GetUrl returns the Url field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityAgentSituationalKnowledgeSource) GetUrl() string {
	if o == nil || o.Url.Get() == nil {
		var ret string
		return ret
	}
	return *o.Url.Get()
}

// GetUrlOk returns a tuple with the Url field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentSituationalKnowledgeSource) GetUrlOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Url.Get(), o.Url.IsSet()
}

// SetUrl sets field value.
func (o *SecurityAgentSituationalKnowledgeSource) SetUrl(v string) {
	o.Url.Set(&v)
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeSource) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["label"] = o.Label.Get()
	toSerialize["observed_at"] = o.ObservedAt.Get()
	toSerialize["platform_type"] = o.PlatformType
	toSerialize["url"] = o.Url.Get()

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSituationalKnowledgeSource) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Label        datadog.NullableString `json:"label"`
		ObservedAt   datadog.NullableTime   `json:"observed_at"`
		PlatformType *string                `json:"platform_type"`
		Url          datadog.NullableString `json:"url"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if !all.Label.IsSet() {
		return fmt.Errorf("required field label missing")
	}
	if !all.ObservedAt.IsSet() {
		return fmt.Errorf("required field observed_at missing")
	}
	if all.PlatformType == nil {
		return fmt.Errorf("required field platform_type missing")
	}
	if !all.Url.IsSet() {
		return fmt.Errorf("required field url missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"label", "observed_at", "platform_type", "url"})
	} else {
		return err
	}
	o.Label = all.Label
	o.ObservedAt = all.ObservedAt
	o.PlatformType = *all.PlatformType
	o.Url = all.Url

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}

// NullableSecurityAgentSituationalKnowledgeSource handles when a null is used for SecurityAgentSituationalKnowledgeSource.
type NullableSecurityAgentSituationalKnowledgeSource struct {
	value *SecurityAgentSituationalKnowledgeSource
	isSet bool
}

// Get returns the associated value.
func (v NullableSecurityAgentSituationalKnowledgeSource) Get() *SecurityAgentSituationalKnowledgeSource {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableSecurityAgentSituationalKnowledgeSource) Set(val *SecurityAgentSituationalKnowledgeSource) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableSecurityAgentSituationalKnowledgeSource) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag/
func (v *NullableSecurityAgentSituationalKnowledgeSource) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableSecurityAgentSituationalKnowledgeSource initializes the struct as if Set has been called.
func NewNullableSecurityAgentSituationalKnowledgeSource(val *SecurityAgentSituationalKnowledgeSource) *NullableSecurityAgentSituationalKnowledgeSource {
	return &NullableSecurityAgentSituationalKnowledgeSource{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableSecurityAgentSituationalKnowledgeSource) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableSecurityAgentSituationalKnowledgeSource) UnmarshalJSON(src []byte) error {
	v.isSet = true

	// this object is nullable so check if the payload is null or empty string
	if string(src) == "" || string(src) == "{}" {
		return nil
	}

	return datadog.Unmarshal(src, &v.value)
}
