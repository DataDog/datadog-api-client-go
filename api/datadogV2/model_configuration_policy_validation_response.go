// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConfigurationPolicyValidationResponse Result of validating a notification rule change.
type ConfigurationPolicyValidationResponse struct {
	// Enforced configuration policies the change would break. The notification rules API rejects the change with `403` unless the caller has the `on_call_admin` permission.
	Data []ConfigurationPolicyData `json:"data"`
	// Related resources requested with the `include` query parameter.
	Included []TeamReference `json:"included,omitempty"`
	// Suggested configuration policies the change would break. These warn but don't block.
	Meta ConfigurationPolicyValidationResponseMeta `json:"meta"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewConfigurationPolicyValidationResponse instantiates a new ConfigurationPolicyValidationResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewConfigurationPolicyValidationResponse(data []ConfigurationPolicyData, meta ConfigurationPolicyValidationResponseMeta) *ConfigurationPolicyValidationResponse {
	this := ConfigurationPolicyValidationResponse{}
	this.Data = data
	this.Meta = meta
	return &this
}

// NewConfigurationPolicyValidationResponseWithDefaults instantiates a new ConfigurationPolicyValidationResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewConfigurationPolicyValidationResponseWithDefaults() *ConfigurationPolicyValidationResponse {
	this := ConfigurationPolicyValidationResponse{}
	return &this
}

// GetData returns the Data field value.
func (o *ConfigurationPolicyValidationResponse) GetData() []ConfigurationPolicyData {
	if o == nil {
		var ret []ConfigurationPolicyData
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyValidationResponse) GetDataOk() (*[]ConfigurationPolicyData, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Data, true
}

// SetData sets field value.
func (o *ConfigurationPolicyValidationResponse) SetData(v []ConfigurationPolicyData) {
	o.Data = v
}

// GetIncluded returns the Included field value if set, zero value otherwise.
func (o *ConfigurationPolicyValidationResponse) GetIncluded() []TeamReference {
	if o == nil || o.Included == nil {
		var ret []TeamReference
		return ret
	}
	return o.Included
}

// GetIncludedOk returns a tuple with the Included field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyValidationResponse) GetIncludedOk() (*[]TeamReference, bool) {
	if o == nil || o.Included == nil {
		return nil, false
	}
	return &o.Included, true
}

// HasIncluded returns a boolean if a field has been set.
func (o *ConfigurationPolicyValidationResponse) HasIncluded() bool {
	return o != nil && o.Included != nil
}

// SetIncluded gets a reference to the given []TeamReference and assigns it to the Included field.
func (o *ConfigurationPolicyValidationResponse) SetIncluded(v []TeamReference) {
	o.Included = v
}

// GetMeta returns the Meta field value.
func (o *ConfigurationPolicyValidationResponse) GetMeta() ConfigurationPolicyValidationResponseMeta {
	if o == nil {
		var ret ConfigurationPolicyValidationResponseMeta
		return ret
	}
	return o.Meta
}

// GetMetaOk returns a tuple with the Meta field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyValidationResponse) GetMetaOk() (*ConfigurationPolicyValidationResponseMeta, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Meta, true
}

// SetMeta sets field value.
func (o *ConfigurationPolicyValidationResponse) SetMeta(v ConfigurationPolicyValidationResponseMeta) {
	o.Meta = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ConfigurationPolicyValidationResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data"] = o.Data
	if o.Included != nil {
		toSerialize["included"] = o.Included
	}
	toSerialize["meta"] = o.Meta

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ConfigurationPolicyValidationResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data     *[]ConfigurationPolicyData                 `json:"data"`
		Included []TeamReference                            `json:"included,omitempty"`
		Meta     *ConfigurationPolicyValidationResponseMeta `json:"meta"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Data == nil {
		return fmt.Errorf("required field data missing")
	}
	if all.Meta == nil {
		return fmt.Errorf("required field meta missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"data", "included", "meta"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Data = *all.Data
	o.Included = all.Included
	if all.Meta.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Meta = *all.Meta

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
