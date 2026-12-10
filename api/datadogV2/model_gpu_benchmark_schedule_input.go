// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkScheduleInput Sets the benchmark's schedule, as the caller. On update, it replaces the schedule as a
// whole, and `{}` removes it.
type GpuBenchmarkScheduleInput struct {
	// A 5-field cron expression, evaluated in UTC, that fires at most once an hour. Empty
	// removes the schedule.
	Cron *string `json:"cron,omitempty"`
	// Keeps the cron without starting runs.
	Paused *bool `json:"paused,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkScheduleInput instantiates a new GpuBenchmarkScheduleInput object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkScheduleInput() *GpuBenchmarkScheduleInput {
	this := GpuBenchmarkScheduleInput{}
	var paused bool = false
	this.Paused = &paused
	return &this
}

// NewGpuBenchmarkScheduleInputWithDefaults instantiates a new GpuBenchmarkScheduleInput object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkScheduleInputWithDefaults() *GpuBenchmarkScheduleInput {
	this := GpuBenchmarkScheduleInput{}
	var paused bool = false
	this.Paused = &paused
	return &this
}

// GetCron returns the Cron field value if set, zero value otherwise.
func (o *GpuBenchmarkScheduleInput) GetCron() string {
	if o == nil || o.Cron == nil {
		var ret string
		return ret
	}
	return *o.Cron
}

// GetCronOk returns a tuple with the Cron field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkScheduleInput) GetCronOk() (*string, bool) {
	if o == nil || o.Cron == nil {
		return nil, false
	}
	return o.Cron, true
}

// HasCron returns a boolean if a field has been set.
func (o *GpuBenchmarkScheduleInput) HasCron() bool {
	return o != nil && o.Cron != nil
}

// SetCron gets a reference to the given string and assigns it to the Cron field.
func (o *GpuBenchmarkScheduleInput) SetCron(v string) {
	o.Cron = &v
}

// GetPaused returns the Paused field value if set, zero value otherwise.
func (o *GpuBenchmarkScheduleInput) GetPaused() bool {
	if o == nil || o.Paused == nil {
		var ret bool
		return ret
	}
	return *o.Paused
}

// GetPausedOk returns a tuple with the Paused field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkScheduleInput) GetPausedOk() (*bool, bool) {
	if o == nil || o.Paused == nil {
		return nil, false
	}
	return o.Paused, true
}

// HasPaused returns a boolean if a field has been set.
func (o *GpuBenchmarkScheduleInput) HasPaused() bool {
	return o != nil && o.Paused != nil
}

// SetPaused gets a reference to the given bool and assigns it to the Paused field.
func (o *GpuBenchmarkScheduleInput) SetPaused(v bool) {
	o.Paused = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkScheduleInput) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Cron != nil {
		toSerialize["cron"] = o.Cron
	}
	if o.Paused != nil {
		toSerialize["paused"] = o.Paused
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkScheduleInput) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Cron   *string `json:"cron,omitempty"`
		Paused *bool   `json:"paused,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cron", "paused"})
	} else {
		return err
	}
	o.Cron = all.Cron
	o.Paused = all.Paused

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
