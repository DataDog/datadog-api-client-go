// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CSMThreatsAgentEventsQueryOptions Global query options that are used during the query.
type CSMThreatsAgentEventsQueryOptions struct {
	// Time offset from UTC (in seconds) used to resolve date math rounding in `from` and `to`
	// (such as `now/d`) and dates without an explicit timezone. It can be combined with relative
	// `from` and `to` values, but it does not shift durations such as `now-15m`. Defaults to 0 (UTC).
	// Must be between -64800 and 64800 (±18 hours).
	TimeOffset *int64 `json:"time_offset,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCSMThreatsAgentEventsQueryOptions instantiates a new CSMThreatsAgentEventsQueryOptions object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCSMThreatsAgentEventsQueryOptions() *CSMThreatsAgentEventsQueryOptions {
	this := CSMThreatsAgentEventsQueryOptions{}
	var timeOffset int64 = 0
	this.TimeOffset = &timeOffset
	return &this
}

// NewCSMThreatsAgentEventsQueryOptionsWithDefaults instantiates a new CSMThreatsAgentEventsQueryOptions object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCSMThreatsAgentEventsQueryOptionsWithDefaults() *CSMThreatsAgentEventsQueryOptions {
	this := CSMThreatsAgentEventsQueryOptions{}
	var timeOffset int64 = 0
	this.TimeOffset = &timeOffset
	return &this
}

// GetTimeOffset returns the TimeOffset field value if set, zero value otherwise.
func (o *CSMThreatsAgentEventsQueryOptions) GetTimeOffset() int64 {
	if o == nil || o.TimeOffset == nil {
		var ret int64
		return ret
	}
	return *o.TimeOffset
}

// GetTimeOffsetOk returns a tuple with the TimeOffset field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CSMThreatsAgentEventsQueryOptions) GetTimeOffsetOk() (*int64, bool) {
	if o == nil || o.TimeOffset == nil {
		return nil, false
	}
	return o.TimeOffset, true
}

// HasTimeOffset returns a boolean if a field has been set.
func (o *CSMThreatsAgentEventsQueryOptions) HasTimeOffset() bool {
	return o != nil && o.TimeOffset != nil
}

// SetTimeOffset gets a reference to the given int64 and assigns it to the TimeOffset field.
func (o *CSMThreatsAgentEventsQueryOptions) SetTimeOffset(v int64) {
	o.TimeOffset = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CSMThreatsAgentEventsQueryOptions) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.TimeOffset != nil {
		toSerialize["time_offset"] = o.TimeOffset
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CSMThreatsAgentEventsQueryOptions) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		TimeOffset *int64 `json:"time_offset,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"time_offset"})
	} else {
		return err
	}
	o.TimeOffset = all.TimeOffset

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
