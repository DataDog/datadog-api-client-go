// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRulePublishAttributes The publication state to set.
type SecurityIaCCustomRulePublishAttributes struct {
	// `true` to publish the rule, so that scans run it.
	// `false` to unpublish it, so that scans skip it.
	IsPublished bool `json:"is_published"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityIaCCustomRulePublishAttributes instantiates a new SecurityIaCCustomRulePublishAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityIaCCustomRulePublishAttributes(isPublished bool) *SecurityIaCCustomRulePublishAttributes {
	this := SecurityIaCCustomRulePublishAttributes{}
	this.IsPublished = isPublished
	return &this
}

// NewSecurityIaCCustomRulePublishAttributesWithDefaults instantiates a new SecurityIaCCustomRulePublishAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityIaCCustomRulePublishAttributesWithDefaults() *SecurityIaCCustomRulePublishAttributes {
	this := SecurityIaCCustomRulePublishAttributes{}
	return &this
}

// GetIsPublished returns the IsPublished field value.
func (o *SecurityIaCCustomRulePublishAttributes) GetIsPublished() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsPublished
}

// GetIsPublishedOk returns a tuple with the IsPublished field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRulePublishAttributes) GetIsPublishedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsPublished, true
}

// SetIsPublished sets field value.
func (o *SecurityIaCCustomRulePublishAttributes) SetIsPublished(v bool) {
	o.IsPublished = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityIaCCustomRulePublishAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["is_published"] = o.IsPublished

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityIaCCustomRulePublishAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		IsPublished *bool `json:"is_published"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.IsPublished == nil {
		return fmt.Errorf("required field is_published missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"is_published"})
	} else {
		return err
	}
	o.IsPublished = *all.IsPublished

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
