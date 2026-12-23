// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MutedIndicatorsTotals Number of muted indicators matching the query, broken down by scope. An indicator muted both
// globally and by the organization counts toward `all`, `global`, and `org`.
type MutedIndicatorsTotals struct {
	// Number of matching indicators, regardless of scope.
	All int64 `json:"all"`
	// Number of matching indicators on the global known-good list.
	Global int64 `json:"global"`
	// Number of matching indicators muted by the organization.
	Org int64 `json:"org"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMutedIndicatorsTotals instantiates a new MutedIndicatorsTotals object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMutedIndicatorsTotals(all int64, global int64, org int64) *MutedIndicatorsTotals {
	this := MutedIndicatorsTotals{}
	this.All = all
	this.Global = global
	this.Org = org
	return &this
}

// NewMutedIndicatorsTotalsWithDefaults instantiates a new MutedIndicatorsTotals object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMutedIndicatorsTotalsWithDefaults() *MutedIndicatorsTotals {
	this := MutedIndicatorsTotals{}
	return &this
}

// GetAll returns the All field value.
func (o *MutedIndicatorsTotals) GetAll() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.All
}

// GetAllOk returns a tuple with the All field value
// and a boolean to check if the value has been set.
func (o *MutedIndicatorsTotals) GetAllOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.All, true
}

// SetAll sets field value.
func (o *MutedIndicatorsTotals) SetAll(v int64) {
	o.All = v
}

// GetGlobal returns the Global field value.
func (o *MutedIndicatorsTotals) GetGlobal() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Global
}

// GetGlobalOk returns a tuple with the Global field value
// and a boolean to check if the value has been set.
func (o *MutedIndicatorsTotals) GetGlobalOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Global, true
}

// SetGlobal sets field value.
func (o *MutedIndicatorsTotals) SetGlobal(v int64) {
	o.Global = v
}

// GetOrg returns the Org field value.
func (o *MutedIndicatorsTotals) GetOrg() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Org
}

// GetOrgOk returns a tuple with the Org field value
// and a boolean to check if the value has been set.
func (o *MutedIndicatorsTotals) GetOrgOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Org, true
}

// SetOrg sets field value.
func (o *MutedIndicatorsTotals) SetOrg(v int64) {
	o.Org = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MutedIndicatorsTotals) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["all"] = o.All
	toSerialize["global"] = o.Global
	toSerialize["org"] = o.Org

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MutedIndicatorsTotals) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		All    *int64 `json:"all"`
		Global *int64 `json:"global"`
		Org    *int64 `json:"org"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.All == nil {
		return fmt.Errorf("required field all missing")
	}
	if all.Global == nil {
		return fmt.Errorf("required field global missing")
	}
	if all.Org == nil {
		return fmt.Errorf("required field org missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"all", "global", "org"})
	} else {
		return err
	}
	o.All = *all.All
	o.Global = *all.Global
	o.Org = *all.Org

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
