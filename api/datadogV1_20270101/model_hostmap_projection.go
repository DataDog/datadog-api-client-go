// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HostmapProjection Projection for the DDSQL host map request. Maps dataset columns to map dimensions: `node` identifies the entity, repeated `group` entries define the grouping hierarchy (outermost first), and `fill`/`size` drive the tile color and size.
type HostmapProjection struct {
	// Dimensions.
	Dimensions []HostmapProjectionDimensionsItem `json:"dimensions"`
	// Type discriminator.
	Type HostmapProjectionType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewHostmapProjection instantiates a new HostmapProjection object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewHostmapProjection(dimensions []HostmapProjectionDimensionsItem, typeVar HostmapProjectionType) *HostmapProjection {
	this := HostmapProjection{}
	this.Dimensions = dimensions
	this.Type = typeVar
	return &this
}

// NewHostmapProjectionWithDefaults instantiates a new HostmapProjection object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewHostmapProjectionWithDefaults() *HostmapProjection {
	this := HostmapProjection{}
	return &this
}

// GetDimensions returns the Dimensions field value.
func (o *HostmapProjection) GetDimensions() []HostmapProjectionDimensionsItem {
	if o == nil {
		var ret []HostmapProjectionDimensionsItem
		return ret
	}
	return o.Dimensions
}

// GetDimensionsOk returns a tuple with the Dimensions field value
// and a boolean to check if the value has been set.
func (o *HostmapProjection) GetDimensionsOk() (*[]HostmapProjectionDimensionsItem, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Dimensions, true
}

// SetDimensions sets field value.
func (o *HostmapProjection) SetDimensions(v []HostmapProjectionDimensionsItem) {
	o.Dimensions = v
}

// GetType returns the Type field value.
func (o *HostmapProjection) GetType() HostmapProjectionType {
	if o == nil {
		var ret HostmapProjectionType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *HostmapProjection) GetTypeOk() (*HostmapProjectionType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *HostmapProjection) SetType(v HostmapProjectionType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o HostmapProjection) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["dimensions"] = o.Dimensions
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *HostmapProjection) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Dimensions *[]HostmapProjectionDimensionsItem `json:"dimensions"`
		Type       *HostmapProjectionType             `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Dimensions == nil {
		return fmt.Errorf("required field dimensions missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}

	hasInvalidField := false
	o.Dimensions = *all.Dimensions
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
