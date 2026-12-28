// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MutedIndicatorsListMeta Pagination metadata for the muted indicators list.
type MutedIndicatorsListMeta struct {
	// Whether more results are available after this page.
	HasMore bool `json:"has_more"`
	// Number of indicators matching the query.
	Total int64 `json:"total"`
	// Number of muted indicators matching the query, broken down by scope. An indicator muted both
	// globally and by the organization counts toward `all`, `global`, and `org`.
	Totals MutedIndicatorsTotals `json:"totals"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMutedIndicatorsListMeta instantiates a new MutedIndicatorsListMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMutedIndicatorsListMeta(hasMore bool, total int64, totals MutedIndicatorsTotals) *MutedIndicatorsListMeta {
	this := MutedIndicatorsListMeta{}
	this.HasMore = hasMore
	this.Total = total
	this.Totals = totals
	return &this
}

// NewMutedIndicatorsListMetaWithDefaults instantiates a new MutedIndicatorsListMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMutedIndicatorsListMetaWithDefaults() *MutedIndicatorsListMeta {
	this := MutedIndicatorsListMeta{}
	return &this
}

// GetHasMore returns the HasMore field value.
func (o *MutedIndicatorsListMeta) GetHasMore() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.HasMore
}

// GetHasMoreOk returns a tuple with the HasMore field value
// and a boolean to check if the value has been set.
func (o *MutedIndicatorsListMeta) GetHasMoreOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.HasMore, true
}

// SetHasMore sets field value.
func (o *MutedIndicatorsListMeta) SetHasMore(v bool) {
	o.HasMore = v
}

// GetTotal returns the Total field value.
func (o *MutedIndicatorsListMeta) GetTotal() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Total
}

// GetTotalOk returns a tuple with the Total field value
// and a boolean to check if the value has been set.
func (o *MutedIndicatorsListMeta) GetTotalOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Total, true
}

// SetTotal sets field value.
func (o *MutedIndicatorsListMeta) SetTotal(v int64) {
	o.Total = v
}

// GetTotals returns the Totals field value.
func (o *MutedIndicatorsListMeta) GetTotals() MutedIndicatorsTotals {
	if o == nil {
		var ret MutedIndicatorsTotals
		return ret
	}
	return o.Totals
}

// GetTotalsOk returns a tuple with the Totals field value
// and a boolean to check if the value has been set.
func (o *MutedIndicatorsListMeta) GetTotalsOk() (*MutedIndicatorsTotals, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Totals, true
}

// SetTotals sets field value.
func (o *MutedIndicatorsListMeta) SetTotals(v MutedIndicatorsTotals) {
	o.Totals = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MutedIndicatorsListMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["has_more"] = o.HasMore
	toSerialize["total"] = o.Total
	toSerialize["totals"] = o.Totals

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MutedIndicatorsListMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		HasMore *bool                  `json:"has_more"`
		Total   *int64                 `json:"total"`
		Totals  *MutedIndicatorsTotals `json:"totals"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.HasMore == nil {
		return fmt.Errorf("required field has_more missing")
	}
	if all.Total == nil {
		return fmt.Errorf("required field total missing")
	}
	if all.Totals == nil {
		return fmt.Errorf("required field totals missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"has_more", "total", "totals"})
	} else {
		return err
	}

	hasInvalidField := false
	o.HasMore = *all.HasMore
	o.Total = *all.Total
	if all.Totals.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Totals = *all.Totals

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
