// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LogsPatternsQueryTimeRange Time range of the query, with relative bounds such as `now-15m` resolved when the query
// started. The time buckets split it into equal intervals: with `n` buckets, bucket `i`
// (from `0`) starts at `from + i * (to - from) / n`.
type LogsPatternsQueryTimeRange struct {
	// Start of the time range, inclusive.
	From time.Time `json:"from"`
	// End of the time range, exclusive.
	To time.Time `json:"to"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLogsPatternsQueryTimeRange instantiates a new LogsPatternsQueryTimeRange object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLogsPatternsQueryTimeRange(from time.Time, to time.Time) *LogsPatternsQueryTimeRange {
	this := LogsPatternsQueryTimeRange{}
	this.From = from
	this.To = to
	return &this
}

// NewLogsPatternsQueryTimeRangeWithDefaults instantiates a new LogsPatternsQueryTimeRange object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLogsPatternsQueryTimeRangeWithDefaults() *LogsPatternsQueryTimeRange {
	this := LogsPatternsQueryTimeRange{}
	return &this
}

// GetFrom returns the From field value.
func (o *LogsPatternsQueryTimeRange) GetFrom() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.From
}

// GetFromOk returns a tuple with the From field value
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryTimeRange) GetFromOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.From, true
}

// SetFrom sets field value.
func (o *LogsPatternsQueryTimeRange) SetFrom(v time.Time) {
	o.From = v
}

// GetTo returns the To field value.
func (o *LogsPatternsQueryTimeRange) GetTo() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.To
}

// GetToOk returns a tuple with the To field value
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryTimeRange) GetToOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.To, true
}

// SetTo sets field value.
func (o *LogsPatternsQueryTimeRange) SetTo(v time.Time) {
	o.To = v
}

// MarshalJSON serializes the struct using spec logic.
func (o LogsPatternsQueryTimeRange) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.From.Nanosecond() == 0 {
		toSerialize["from"] = o.From.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["from"] = o.From.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.To.Nanosecond() == 0 {
		toSerialize["to"] = o.To.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["to"] = o.To.Format("2006-01-02T15:04:05.000Z07:00")
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LogsPatternsQueryTimeRange) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		From *time.Time `json:"from"`
		To   *time.Time `json:"to"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.From == nil {
		return fmt.Errorf("required field from missing")
	}
	if all.To == nil {
		return fmt.Errorf("required field to missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"from", "to"})
	} else {
		return err
	}
	o.From = *all.From
	o.To = *all.To

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
