// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CompositeReferentialDataQueryComputeItem Composite Referential Data Query Compute Item.
type CompositeReferentialDataQueryComputeItem struct {
	// Composite Referential Data Query Compute Item Aggregation.
	Aggregation CompositeReferentialDataQueryComputeItemAggregation `json:"aggregation"`
	// Column configuration.
	Column *string `json:"column,omitempty"`
	// Name.
	Name string `json:"name"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewCompositeReferentialDataQueryComputeItem instantiates a new CompositeReferentialDataQueryComputeItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCompositeReferentialDataQueryComputeItem(aggregation CompositeReferentialDataQueryComputeItemAggregation, name string) *CompositeReferentialDataQueryComputeItem {
	this := CompositeReferentialDataQueryComputeItem{}
	this.Aggregation = aggregation
	this.Name = name
	return &this
}

// NewCompositeReferentialDataQueryComputeItemWithDefaults instantiates a new CompositeReferentialDataQueryComputeItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCompositeReferentialDataQueryComputeItemWithDefaults() *CompositeReferentialDataQueryComputeItem {
	this := CompositeReferentialDataQueryComputeItem{}
	return &this
}

// GetAggregation returns the Aggregation field value.
func (o *CompositeReferentialDataQueryComputeItem) GetAggregation() CompositeReferentialDataQueryComputeItemAggregation {
	if o == nil {
		var ret CompositeReferentialDataQueryComputeItemAggregation
		return ret
	}
	return o.Aggregation
}

// GetAggregationOk returns a tuple with the Aggregation field value
// and a boolean to check if the value has been set.
func (o *CompositeReferentialDataQueryComputeItem) GetAggregationOk() (*CompositeReferentialDataQueryComputeItemAggregation, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Aggregation, true
}

// SetAggregation sets field value.
func (o *CompositeReferentialDataQueryComputeItem) SetAggregation(v CompositeReferentialDataQueryComputeItemAggregation) {
	o.Aggregation = v
}

// GetColumn returns the Column field value if set, zero value otherwise.
func (o *CompositeReferentialDataQueryComputeItem) GetColumn() string {
	if o == nil || o.Column == nil {
		var ret string
		return ret
	}
	return *o.Column
}

// GetColumnOk returns a tuple with the Column field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CompositeReferentialDataQueryComputeItem) GetColumnOk() (*string, bool) {
	if o == nil || o.Column == nil {
		return nil, false
	}
	return o.Column, true
}

// HasColumn returns a boolean if a field has been set.
func (o *CompositeReferentialDataQueryComputeItem) HasColumn() bool {
	return o != nil && o.Column != nil
}

// SetColumn gets a reference to the given string and assigns it to the Column field.
func (o *CompositeReferentialDataQueryComputeItem) SetColumn(v string) {
	o.Column = &v
}

// GetName returns the Name field value.
func (o *CompositeReferentialDataQueryComputeItem) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *CompositeReferentialDataQueryComputeItem) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *CompositeReferentialDataQueryComputeItem) SetName(v string) {
	o.Name = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CompositeReferentialDataQueryComputeItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["aggregation"] = o.Aggregation
	if o.Column != nil {
		toSerialize["column"] = o.Column
	}
	toSerialize["name"] = o.Name
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CompositeReferentialDataQueryComputeItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Aggregation *CompositeReferentialDataQueryComputeItemAggregation `json:"aggregation"`
		Column      *string                                              `json:"column,omitempty"`
		Name        *string                                              `json:"name"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Aggregation == nil {
		return fmt.Errorf("required field aggregation missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}

	hasInvalidField := false
	if !all.Aggregation.IsValid() {
		hasInvalidField = true
	} else {
		o.Aggregation = *all.Aggregation
	}
	o.Column = all.Column
	o.Name = *all.Name

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
