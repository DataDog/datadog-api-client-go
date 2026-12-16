// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RoutingRuleAddTagsTransformation Adds tags to a Page. A maximum of 25 tags can be added across all add_tags transformations in one rule.
type RoutingRuleAddTagsTransformation struct {
	// Tags to add to the Page.
	Tags []string `json:"tags"`
	// Indicates that the transformation adds tags to a Page.
	Type RoutingRuleAddTagsTransformationType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRoutingRuleAddTagsTransformation instantiates a new RoutingRuleAddTagsTransformation object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRoutingRuleAddTagsTransformation(tags []string, typeVar RoutingRuleAddTagsTransformationType) *RoutingRuleAddTagsTransformation {
	this := RoutingRuleAddTagsTransformation{}
	this.Tags = tags
	this.Type = typeVar
	return &this
}

// NewRoutingRuleAddTagsTransformationWithDefaults instantiates a new RoutingRuleAddTagsTransformation object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRoutingRuleAddTagsTransformationWithDefaults() *RoutingRuleAddTagsTransformation {
	this := RoutingRuleAddTagsTransformation{}
	var typeVar RoutingRuleAddTagsTransformationType = ROUTINGRULEADDTAGSTRANSFORMATIONTYPE_ADD_TAGS
	this.Type = typeVar
	return &this
}

// GetTags returns the Tags field value.
func (o *RoutingRuleAddTagsTransformation) GetTags() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value
// and a boolean to check if the value has been set.
func (o *RoutingRuleAddTagsTransformation) GetTagsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Tags, true
}

// SetTags sets field value.
func (o *RoutingRuleAddTagsTransformation) SetTags(v []string) {
	o.Tags = v
}

// GetType returns the Type field value.
func (o *RoutingRuleAddTagsTransformation) GetType() RoutingRuleAddTagsTransformationType {
	if o == nil {
		var ret RoutingRuleAddTagsTransformationType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *RoutingRuleAddTagsTransformation) GetTypeOk() (*RoutingRuleAddTagsTransformationType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *RoutingRuleAddTagsTransformation) SetType(v RoutingRuleAddTagsTransformationType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RoutingRuleAddTagsTransformation) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["tags"] = o.Tags
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RoutingRuleAddTagsTransformation) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Tags *[]string                             `json:"tags"`
		Type *RoutingRuleAddTagsTransformationType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Tags == nil {
		return fmt.Errorf("required field tags missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"tags", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Tags = *all.Tags
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
