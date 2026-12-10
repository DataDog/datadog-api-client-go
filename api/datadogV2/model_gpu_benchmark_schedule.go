// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSchedule Starts a run of the benchmark on a cron, evaluated in UTC, at most once an hour. Runs
// start within a few minutes of each firing, as the user who last set the schedule, and a
// firing is skipped while the benchmark already has an active run or sweep. Not part of
// the run definition.
type GpuBenchmarkSchedule struct {
	// A 5-field cron expression (minute, hour, day of month, month, day of week).
	Cron string `json:"cron"`
	// Keeps the cron without starting runs.
	Paused bool `json:"paused"`
	// UUID of the user who last set the schedule. Scheduled runs are created as theirs.
	SetBy *string `json:"set_by,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkSchedule instantiates a new GpuBenchmarkSchedule object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkSchedule(cron string, paused bool) *GpuBenchmarkSchedule {
	this := GpuBenchmarkSchedule{}
	this.Cron = cron
	this.Paused = paused
	return &this
}

// NewGpuBenchmarkScheduleWithDefaults instantiates a new GpuBenchmarkSchedule object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkScheduleWithDefaults() *GpuBenchmarkSchedule {
	this := GpuBenchmarkSchedule{}
	return &this
}

// GetCron returns the Cron field value.
func (o *GpuBenchmarkSchedule) GetCron() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Cron
}

// GetCronOk returns a tuple with the Cron field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSchedule) GetCronOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Cron, true
}

// SetCron sets field value.
func (o *GpuBenchmarkSchedule) SetCron(v string) {
	o.Cron = v
}

// GetPaused returns the Paused field value.
func (o *GpuBenchmarkSchedule) GetPaused() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Paused
}

// GetPausedOk returns a tuple with the Paused field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSchedule) GetPausedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Paused, true
}

// SetPaused sets field value.
func (o *GpuBenchmarkSchedule) SetPaused(v bool) {
	o.Paused = v
}

// GetSetBy returns the SetBy field value if set, zero value otherwise.
func (o *GpuBenchmarkSchedule) GetSetBy() string {
	if o == nil || o.SetBy == nil {
		var ret string
		return ret
	}
	return *o.SetBy
}

// GetSetByOk returns a tuple with the SetBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSchedule) GetSetByOk() (*string, bool) {
	if o == nil || o.SetBy == nil {
		return nil, false
	}
	return o.SetBy, true
}

// HasSetBy returns a boolean if a field has been set.
func (o *GpuBenchmarkSchedule) HasSetBy() bool {
	return o != nil && o.SetBy != nil
}

// SetSetBy gets a reference to the given string and assigns it to the SetBy field.
func (o *GpuBenchmarkSchedule) SetSetBy(v string) {
	o.SetBy = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkSchedule) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["cron"] = o.Cron
	toSerialize["paused"] = o.Paused
	if o.SetBy != nil {
		toSerialize["set_by"] = o.SetBy
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkSchedule) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Cron   *string `json:"cron"`
		Paused *bool   `json:"paused"`
		SetBy  *string `json:"set_by,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Cron == nil {
		return fmt.Errorf("required field cron missing")
	}
	if all.Paused == nil {
		return fmt.Errorf("required field paused missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cron", "paused", "set_by"})
	} else {
		return err
	}
	o.Cron = *all.Cron
	o.Paused = *all.Paused
	o.SetBy = all.SetBy

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
