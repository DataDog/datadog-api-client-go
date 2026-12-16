// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FleetConfigPolicyV2ReconciliationSummary Summary of the latest reconciliation job for the configuration policy, or `null` if none
// has run.
type FleetConfigPolicyV2ReconciliationSummary struct {
	// Number of hosts in each reconciliation status.
	CountsPerStatus map[string]int64 `json:"counts_per_status"`
	// Unix timestamp in seconds when the reconciliation job finished, or `null` if still
	// running.
	EndTimeUnix datadog.NullableInt64 `json:"end_time_unix"`
	// High-level execution status of the reconciliation job.
	HighLevelStatus string `json:"high_level_status"`
	// Unique identifier of the latest reconciliation job.
	JobId string `json:"job_id"`
	// Unix timestamp in seconds when the reconciliation job started.
	StartTimeUnix int64 `json:"start_time_unix"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFleetConfigPolicyV2ReconciliationSummary instantiates a new FleetConfigPolicyV2ReconciliationSummary object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFleetConfigPolicyV2ReconciliationSummary(countsPerStatus map[string]int64, endTimeUnix datadog.NullableInt64, highLevelStatus string, jobId string, startTimeUnix int64) *FleetConfigPolicyV2ReconciliationSummary {
	this := FleetConfigPolicyV2ReconciliationSummary{}
	this.CountsPerStatus = countsPerStatus
	this.EndTimeUnix = endTimeUnix
	this.HighLevelStatus = highLevelStatus
	this.JobId = jobId
	this.StartTimeUnix = startTimeUnix
	return &this
}

// NewFleetConfigPolicyV2ReconciliationSummaryWithDefaults instantiates a new FleetConfigPolicyV2ReconciliationSummary object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFleetConfigPolicyV2ReconciliationSummaryWithDefaults() *FleetConfigPolicyV2ReconciliationSummary {
	this := FleetConfigPolicyV2ReconciliationSummary{}
	return &this
}

// GetCountsPerStatus returns the CountsPerStatus field value.
func (o *FleetConfigPolicyV2ReconciliationSummary) GetCountsPerStatus() map[string]int64 {
	if o == nil {
		var ret map[string]int64
		return ret
	}
	return o.CountsPerStatus
}

// GetCountsPerStatusOk returns a tuple with the CountsPerStatus field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2ReconciliationSummary) GetCountsPerStatusOk() (*map[string]int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CountsPerStatus, true
}

// SetCountsPerStatus sets field value.
func (o *FleetConfigPolicyV2ReconciliationSummary) SetCountsPerStatus(v map[string]int64) {
	o.CountsPerStatus = v
}

// GetEndTimeUnix returns the EndTimeUnix field value.
// If the value is explicit nil, the zero value for int64 will be returned.
func (o *FleetConfigPolicyV2ReconciliationSummary) GetEndTimeUnix() int64 {
	if o == nil || o.EndTimeUnix.Get() == nil {
		var ret int64
		return ret
	}
	return *o.EndTimeUnix.Get()
}

// GetEndTimeUnixOk returns a tuple with the EndTimeUnix field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FleetConfigPolicyV2ReconciliationSummary) GetEndTimeUnixOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return o.EndTimeUnix.Get(), o.EndTimeUnix.IsSet()
}

// SetEndTimeUnix sets field value.
func (o *FleetConfigPolicyV2ReconciliationSummary) SetEndTimeUnix(v int64) {
	o.EndTimeUnix.Set(&v)
}

// GetHighLevelStatus returns the HighLevelStatus field value.
func (o *FleetConfigPolicyV2ReconciliationSummary) GetHighLevelStatus() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.HighLevelStatus
}

// GetHighLevelStatusOk returns a tuple with the HighLevelStatus field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2ReconciliationSummary) GetHighLevelStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.HighLevelStatus, true
}

// SetHighLevelStatus sets field value.
func (o *FleetConfigPolicyV2ReconciliationSummary) SetHighLevelStatus(v string) {
	o.HighLevelStatus = v
}

// GetJobId returns the JobId field value.
func (o *FleetConfigPolicyV2ReconciliationSummary) GetJobId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.JobId
}

// GetJobIdOk returns a tuple with the JobId field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2ReconciliationSummary) GetJobIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.JobId, true
}

// SetJobId sets field value.
func (o *FleetConfigPolicyV2ReconciliationSummary) SetJobId(v string) {
	o.JobId = v
}

// GetStartTimeUnix returns the StartTimeUnix field value.
func (o *FleetConfigPolicyV2ReconciliationSummary) GetStartTimeUnix() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.StartTimeUnix
}

// GetStartTimeUnixOk returns a tuple with the StartTimeUnix field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2ReconciliationSummary) GetStartTimeUnixOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.StartTimeUnix, true
}

// SetStartTimeUnix sets field value.
func (o *FleetConfigPolicyV2ReconciliationSummary) SetStartTimeUnix(v int64) {
	o.StartTimeUnix = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FleetConfigPolicyV2ReconciliationSummary) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["counts_per_status"] = o.CountsPerStatus
	toSerialize["end_time_unix"] = o.EndTimeUnix.Get()
	toSerialize["high_level_status"] = o.HighLevelStatus
	toSerialize["job_id"] = o.JobId
	toSerialize["start_time_unix"] = o.StartTimeUnix

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FleetConfigPolicyV2ReconciliationSummary) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CountsPerStatus *map[string]int64     `json:"counts_per_status"`
		EndTimeUnix     datadog.NullableInt64 `json:"end_time_unix"`
		HighLevelStatus *string               `json:"high_level_status"`
		JobId           *string               `json:"job_id"`
		StartTimeUnix   *int64                `json:"start_time_unix"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CountsPerStatus == nil {
		return fmt.Errorf("required field counts_per_status missing")
	}
	if !all.EndTimeUnix.IsSet() {
		return fmt.Errorf("required field end_time_unix missing")
	}
	if all.HighLevelStatus == nil {
		return fmt.Errorf("required field high_level_status missing")
	}
	if all.JobId == nil {
		return fmt.Errorf("required field job_id missing")
	}
	if all.StartTimeUnix == nil {
		return fmt.Errorf("required field start_time_unix missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"counts_per_status", "end_time_unix", "high_level_status", "job_id", "start_time_unix"})
	} else {
		return err
	}
	o.CountsPerStatus = *all.CountsPerStatus
	o.EndTimeUnix = all.EndTimeUnix
	o.HighLevelStatus = *all.HighLevelStatus
	o.JobId = *all.JobId
	o.StartTimeUnix = *all.StartTimeUnix

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}

// NullableFleetConfigPolicyV2ReconciliationSummary handles when a null is used for FleetConfigPolicyV2ReconciliationSummary.
type NullableFleetConfigPolicyV2ReconciliationSummary struct {
	value *FleetConfigPolicyV2ReconciliationSummary
	isSet bool
}

// Get returns the associated value.
func (v NullableFleetConfigPolicyV2ReconciliationSummary) Get() *FleetConfigPolicyV2ReconciliationSummary {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableFleetConfigPolicyV2ReconciliationSummary) Set(val *FleetConfigPolicyV2ReconciliationSummary) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableFleetConfigPolicyV2ReconciliationSummary) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag/
func (v *NullableFleetConfigPolicyV2ReconciliationSummary) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableFleetConfigPolicyV2ReconciliationSummary initializes the struct as if Set has been called.
func NewNullableFleetConfigPolicyV2ReconciliationSummary(val *FleetConfigPolicyV2ReconciliationSummary) *NullableFleetConfigPolicyV2ReconciliationSummary {
	return &NullableFleetConfigPolicyV2ReconciliationSummary{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableFleetConfigPolicyV2ReconciliationSummary) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableFleetConfigPolicyV2ReconciliationSummary) UnmarshalJSON(src []byte) error {
	v.isSet = true

	// this object is nullable so check if the payload is null or empty string
	if string(src) == "" || string(src) == "{}" {
		return nil
	}

	return datadog.Unmarshal(src, &v.value)
}
