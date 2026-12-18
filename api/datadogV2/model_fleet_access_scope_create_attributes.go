// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FleetAccessScopeCreateAttributes Attributes for creating an access scope.
type FleetAccessScopeCreateAttributes struct {
	// Human-readable name of the scope. Trimmed, non-empty, at most 255 characters, no control characters.
	Description string `json:"description"`
	// Deployment kinds governed by the access scope.
	Features FleetAccessScopeFeatures `json:"features"`
	// Fleet query defining which Agents belong to the scope. At most 2048 bytes. Defaults to an empty string, which matches every Agent.
	Query *string `json:"query,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFleetAccessScopeCreateAttributes instantiates a new FleetAccessScopeCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFleetAccessScopeCreateAttributes(description string, features FleetAccessScopeFeatures) *FleetAccessScopeCreateAttributes {
	this := FleetAccessScopeCreateAttributes{}
	this.Description = description
	this.Features = features
	return &this
}

// NewFleetAccessScopeCreateAttributesWithDefaults instantiates a new FleetAccessScopeCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFleetAccessScopeCreateAttributesWithDefaults() *FleetAccessScopeCreateAttributes {
	this := FleetAccessScopeCreateAttributes{}
	return &this
}

// GetDescription returns the Description field value.
func (o *FleetAccessScopeCreateAttributes) GetDescription() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Description
}

// GetDescriptionOk returns a tuple with the Description field value
// and a boolean to check if the value has been set.
func (o *FleetAccessScopeCreateAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Description, true
}

// SetDescription sets field value.
func (o *FleetAccessScopeCreateAttributes) SetDescription(v string) {
	o.Description = v
}

// GetFeatures returns the Features field value.
func (o *FleetAccessScopeCreateAttributes) GetFeatures() FleetAccessScopeFeatures {
	if o == nil {
		var ret FleetAccessScopeFeatures
		return ret
	}
	return o.Features
}

// GetFeaturesOk returns a tuple with the Features field value
// and a boolean to check if the value has been set.
func (o *FleetAccessScopeCreateAttributes) GetFeaturesOk() (*FleetAccessScopeFeatures, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Features, true
}

// SetFeatures sets field value.
func (o *FleetAccessScopeCreateAttributes) SetFeatures(v FleetAccessScopeFeatures) {
	o.Features = v
}

// GetQuery returns the Query field value if set, zero value otherwise.
func (o *FleetAccessScopeCreateAttributes) GetQuery() string {
	if o == nil || o.Query == nil {
		var ret string
		return ret
	}
	return *o.Query
}

// GetQueryOk returns a tuple with the Query field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetAccessScopeCreateAttributes) GetQueryOk() (*string, bool) {
	if o == nil || o.Query == nil {
		return nil, false
	}
	return o.Query, true
}

// HasQuery returns a boolean if a field has been set.
func (o *FleetAccessScopeCreateAttributes) HasQuery() bool {
	return o != nil && o.Query != nil
}

// SetQuery gets a reference to the given string and assigns it to the Query field.
func (o *FleetAccessScopeCreateAttributes) SetQuery(v string) {
	o.Query = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o FleetAccessScopeCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["description"] = o.Description
	toSerialize["features"] = o.Features
	if o.Query != nil {
		toSerialize["query"] = o.Query
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FleetAccessScopeCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Description *string                   `json:"description"`
		Features    *FleetAccessScopeFeatures `json:"features"`
		Query       *string                   `json:"query,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Description == nil {
		return fmt.Errorf("required field description missing")
	}
	if all.Features == nil {
		return fmt.Errorf("required field features missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"description", "features", "query"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Description = *all.Description
	if all.Features.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Features = *all.Features
	o.Query = all.Query

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
