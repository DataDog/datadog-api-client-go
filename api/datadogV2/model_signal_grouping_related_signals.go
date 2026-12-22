// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingRelatedSignals The security signals that can join a group.
type SignalGroupingRelatedSignals struct {
	// The period, in seconds, used to search for related security signals. Must be between 3600 (1 hour) and 604800 (7 days). If it is omitted, the API stores 14400 (4 hours) and returns it in later responses.
	Lookback *int64 `json:"lookback,omitempty"`
	// The Event Platform query that a related security signal must match. Cannot contain `${` placeholders.
	Query string `json:"query"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSignalGroupingRelatedSignals instantiates a new SignalGroupingRelatedSignals object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSignalGroupingRelatedSignals(query string) *SignalGroupingRelatedSignals {
	this := SignalGroupingRelatedSignals{}
	var lookback int64 = 14400
	this.Lookback = &lookback
	this.Query = query
	return &this
}

// NewSignalGroupingRelatedSignalsWithDefaults instantiates a new SignalGroupingRelatedSignals object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSignalGroupingRelatedSignalsWithDefaults() *SignalGroupingRelatedSignals {
	this := SignalGroupingRelatedSignals{}
	var lookback int64 = 14400
	this.Lookback = &lookback
	return &this
}

// GetLookback returns the Lookback field value if set, zero value otherwise.
func (o *SignalGroupingRelatedSignals) GetLookback() int64 {
	if o == nil || o.Lookback == nil {
		var ret int64
		return ret
	}
	return *o.Lookback
}

// GetLookbackOk returns a tuple with the Lookback field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingRelatedSignals) GetLookbackOk() (*int64, bool) {
	if o == nil || o.Lookback == nil {
		return nil, false
	}
	return o.Lookback, true
}

// HasLookback returns a boolean if a field has been set.
func (o *SignalGroupingRelatedSignals) HasLookback() bool {
	return o != nil && o.Lookback != nil
}

// SetLookback gets a reference to the given int64 and assigns it to the Lookback field.
func (o *SignalGroupingRelatedSignals) SetLookback(v int64) {
	o.Lookback = &v
}

// GetQuery returns the Query field value.
func (o *SignalGroupingRelatedSignals) GetQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingRelatedSignals) GetQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *SignalGroupingRelatedSignals) SetQuery(v string) {
	o.Query = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SignalGroupingRelatedSignals) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Lookback != nil {
		toSerialize["lookback"] = o.Lookback
	}
	toSerialize["query"] = o.Query

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SignalGroupingRelatedSignals) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Lookback *int64  `json:"lookback,omitempty"`
		Query    *string `json:"query"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"lookback", "query"})
	} else {
		return err
	}
	o.Lookback = all.Lookback
	o.Query = *all.Query

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
