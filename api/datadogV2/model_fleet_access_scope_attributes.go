// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FleetAccessScopeAttributes Attributes of an access scope.
type FleetAccessScopeAttributes struct {
	// Time the scope was created.
	CreatedAt time.Time `json:"created_at"`
	// Handle of the user who created the scope.
	CreatedBy *string `json:"created_by,omitempty"`
	// Human-readable name of the access scope.
	Description string `json:"description"`
	// Deployment kinds governed by the access scope.
	Features FleetAccessScopeFeatures `json:"features"`
	// Fleet query defining which hosts belong to the scope. An empty string matches every Agent.
	Query string `json:"query"`
	// Time the scope was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// Handle of the user who last updated the scope.
	UpdatedBy *string `json:"updated_by,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFleetAccessScopeAttributes instantiates a new FleetAccessScopeAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFleetAccessScopeAttributes(createdAt time.Time, description string, features FleetAccessScopeFeatures, query string, updatedAt time.Time) *FleetAccessScopeAttributes {
	this := FleetAccessScopeAttributes{}
	this.CreatedAt = createdAt
	this.Description = description
	this.Features = features
	this.Query = query
	this.UpdatedAt = updatedAt
	return &this
}

// NewFleetAccessScopeAttributesWithDefaults instantiates a new FleetAccessScopeAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFleetAccessScopeAttributesWithDefaults() *FleetAccessScopeAttributes {
	this := FleetAccessScopeAttributes{}
	return &this
}

// GetCreatedAt returns the CreatedAt field value.
func (o *FleetAccessScopeAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *FleetAccessScopeAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *FleetAccessScopeAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value if set, zero value otherwise.
func (o *FleetAccessScopeAttributes) GetCreatedBy() string {
	if o == nil || o.CreatedBy == nil {
		var ret string
		return ret
	}
	return *o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetAccessScopeAttributes) GetCreatedByOk() (*string, bool) {
	if o == nil || o.CreatedBy == nil {
		return nil, false
	}
	return o.CreatedBy, true
}

// HasCreatedBy returns a boolean if a field has been set.
func (o *FleetAccessScopeAttributes) HasCreatedBy() bool {
	return o != nil && o.CreatedBy != nil
}

// SetCreatedBy gets a reference to the given string and assigns it to the CreatedBy field.
func (o *FleetAccessScopeAttributes) SetCreatedBy(v string) {
	o.CreatedBy = &v
}

// GetDescription returns the Description field value.
func (o *FleetAccessScopeAttributes) GetDescription() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Description
}

// GetDescriptionOk returns a tuple with the Description field value
// and a boolean to check if the value has been set.
func (o *FleetAccessScopeAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Description, true
}

// SetDescription sets field value.
func (o *FleetAccessScopeAttributes) SetDescription(v string) {
	o.Description = v
}

// GetFeatures returns the Features field value.
func (o *FleetAccessScopeAttributes) GetFeatures() FleetAccessScopeFeatures {
	if o == nil {
		var ret FleetAccessScopeFeatures
		return ret
	}
	return o.Features
}

// GetFeaturesOk returns a tuple with the Features field value
// and a boolean to check if the value has been set.
func (o *FleetAccessScopeAttributes) GetFeaturesOk() (*FleetAccessScopeFeatures, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Features, true
}

// SetFeatures sets field value.
func (o *FleetAccessScopeAttributes) SetFeatures(v FleetAccessScopeFeatures) {
	o.Features = v
}

// GetQuery returns the Query field value.
func (o *FleetAccessScopeAttributes) GetQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *FleetAccessScopeAttributes) GetQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *FleetAccessScopeAttributes) SetQuery(v string) {
	o.Query = v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *FleetAccessScopeAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *FleetAccessScopeAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *FleetAccessScopeAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// GetUpdatedBy returns the UpdatedBy field value if set, zero value otherwise.
func (o *FleetAccessScopeAttributes) GetUpdatedBy() string {
	if o == nil || o.UpdatedBy == nil {
		var ret string
		return ret
	}
	return *o.UpdatedBy
}

// GetUpdatedByOk returns a tuple with the UpdatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetAccessScopeAttributes) GetUpdatedByOk() (*string, bool) {
	if o == nil || o.UpdatedBy == nil {
		return nil, false
	}
	return o.UpdatedBy, true
}

// HasUpdatedBy returns a boolean if a field has been set.
func (o *FleetAccessScopeAttributes) HasUpdatedBy() bool {
	return o != nil && o.UpdatedBy != nil
}

// SetUpdatedBy gets a reference to the given string and assigns it to the UpdatedBy field.
func (o *FleetAccessScopeAttributes) SetUpdatedBy(v string) {
	o.UpdatedBy = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o FleetAccessScopeAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.CreatedBy != nil {
		toSerialize["created_by"] = o.CreatedBy
	}
	toSerialize["description"] = o.Description
	toSerialize["features"] = o.Features
	toSerialize["query"] = o.Query
	if o.UpdatedAt.Nanosecond() == 0 {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.UpdatedBy != nil {
		toSerialize["updated_by"] = o.UpdatedBy
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FleetAccessScopeAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CreatedAt   *time.Time                `json:"created_at"`
		CreatedBy   *string                   `json:"created_by,omitempty"`
		Description *string                   `json:"description"`
		Features    *FleetAccessScopeFeatures `json:"features"`
		Query       *string                   `json:"query"`
		UpdatedAt   *time.Time                `json:"updated_at"`
		UpdatedBy   *string                   `json:"updated_by,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.Description == nil {
		return fmt.Errorf("required field description missing")
	}
	if all.Features == nil {
		return fmt.Errorf("required field features missing")
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updated_at missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"created_at", "created_by", "description", "features", "query", "updated_at", "updated_by"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CreatedAt = *all.CreatedAt
	o.CreatedBy = all.CreatedBy
	o.Description = *all.Description
	if all.Features.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Features = *all.Features
	o.Query = *all.Query
	o.UpdatedAt = *all.UpdatedAt
	o.UpdatedBy = all.UpdatedBy

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
