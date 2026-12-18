// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricServerFilteringRuleReplaceData Server filtering rule replace data.
type MetricServerFilteringRuleReplaceData struct {
	// Server filtering rule replace attributes. The name is kept when omitted.
	Attributes MetricServerFilteringRuleReplaceAttributes `json:"attributes"`
	// Rule ID.
	Id string `json:"id"`
	// Server filtering rule resource type.
	Type MetricServerFilteringRuleType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricServerFilteringRuleReplaceData instantiates a new MetricServerFilteringRuleReplaceData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricServerFilteringRuleReplaceData(attributes MetricServerFilteringRuleReplaceAttributes, id string, typeVar MetricServerFilteringRuleType) *MetricServerFilteringRuleReplaceData {
	this := MetricServerFilteringRuleReplaceData{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewMetricServerFilteringRuleReplaceDataWithDefaults instantiates a new MetricServerFilteringRuleReplaceData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricServerFilteringRuleReplaceDataWithDefaults() *MetricServerFilteringRuleReplaceData {
	this := MetricServerFilteringRuleReplaceData{}
	var typeVar MetricServerFilteringRuleType = METRICSERVERFILTERINGRULETYPE_METRIC_SERVER_FILTERING_RULES
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *MetricServerFilteringRuleReplaceData) GetAttributes() MetricServerFilteringRuleReplaceAttributes {
	if o == nil {
		var ret MetricServerFilteringRuleReplaceAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringRuleReplaceData) GetAttributesOk() (*MetricServerFilteringRuleReplaceAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *MetricServerFilteringRuleReplaceData) SetAttributes(v MetricServerFilteringRuleReplaceAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *MetricServerFilteringRuleReplaceData) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringRuleReplaceData) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *MetricServerFilteringRuleReplaceData) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *MetricServerFilteringRuleReplaceData) GetType() MetricServerFilteringRuleType {
	if o == nil {
		var ret MetricServerFilteringRuleType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringRuleReplaceData) GetTypeOk() (*MetricServerFilteringRuleType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *MetricServerFilteringRuleReplaceData) SetType(v MetricServerFilteringRuleType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricServerFilteringRuleReplaceData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	toSerialize["id"] = o.Id
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricServerFilteringRuleReplaceData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *MetricServerFilteringRuleReplaceAttributes `json:"attributes"`
		Id         *string                                     `json:"id"`
		Type       *MetricServerFilteringRuleType              `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Attributes == nil {
		return fmt.Errorf("required field attributes missing")
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "id", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = *all.Attributes
	o.Id = *all.Id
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
