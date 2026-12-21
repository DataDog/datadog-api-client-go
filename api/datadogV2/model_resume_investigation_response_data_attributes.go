// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ResumeInvestigationResponseDataAttributes Attributes for the resume investigation response.
type ResumeInvestigationResponseDataAttributes struct {
	// The number of the resumed attempt. The original run is attempt `0`, and resumed attempts are numbered from `1`.
	AttemptNumber int32 `json:"attempt_number"`
	// The identifier of the job that runs the resumed attempt.
	JobId string `json:"job_id"`
	// The unique identifier of the follow-up message that starts the resumed attempt.
	SteerRequestUuid string `json:"steer_request_uuid"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewResumeInvestigationResponseDataAttributes instantiates a new ResumeInvestigationResponseDataAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewResumeInvestigationResponseDataAttributes(attemptNumber int32, jobId string, steerRequestUuid string) *ResumeInvestigationResponseDataAttributes {
	this := ResumeInvestigationResponseDataAttributes{}
	this.AttemptNumber = attemptNumber
	this.JobId = jobId
	this.SteerRequestUuid = steerRequestUuid
	return &this
}

// NewResumeInvestigationResponseDataAttributesWithDefaults instantiates a new ResumeInvestigationResponseDataAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewResumeInvestigationResponseDataAttributesWithDefaults() *ResumeInvestigationResponseDataAttributes {
	this := ResumeInvestigationResponseDataAttributes{}
	return &this
}

// GetAttemptNumber returns the AttemptNumber field value.
func (o *ResumeInvestigationResponseDataAttributes) GetAttemptNumber() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.AttemptNumber
}

// GetAttemptNumberOk returns a tuple with the AttemptNumber field value
// and a boolean to check if the value has been set.
func (o *ResumeInvestigationResponseDataAttributes) GetAttemptNumberOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AttemptNumber, true
}

// SetAttemptNumber sets field value.
func (o *ResumeInvestigationResponseDataAttributes) SetAttemptNumber(v int32) {
	o.AttemptNumber = v
}

// GetJobId returns the JobId field value.
func (o *ResumeInvestigationResponseDataAttributes) GetJobId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.JobId
}

// GetJobIdOk returns a tuple with the JobId field value
// and a boolean to check if the value has been set.
func (o *ResumeInvestigationResponseDataAttributes) GetJobIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.JobId, true
}

// SetJobId sets field value.
func (o *ResumeInvestigationResponseDataAttributes) SetJobId(v string) {
	o.JobId = v
}

// GetSteerRequestUuid returns the SteerRequestUuid field value.
func (o *ResumeInvestigationResponseDataAttributes) GetSteerRequestUuid() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.SteerRequestUuid
}

// GetSteerRequestUuidOk returns a tuple with the SteerRequestUuid field value
// and a boolean to check if the value has been set.
func (o *ResumeInvestigationResponseDataAttributes) GetSteerRequestUuidOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SteerRequestUuid, true
}

// SetSteerRequestUuid sets field value.
func (o *ResumeInvestigationResponseDataAttributes) SetSteerRequestUuid(v string) {
	o.SteerRequestUuid = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ResumeInvestigationResponseDataAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attempt_number"] = o.AttemptNumber
	toSerialize["job_id"] = o.JobId
	toSerialize["steer_request_uuid"] = o.SteerRequestUuid

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ResumeInvestigationResponseDataAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AttemptNumber    *int32  `json:"attempt_number"`
		JobId            *string `json:"job_id"`
		SteerRequestUuid *string `json:"steer_request_uuid"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.AttemptNumber == nil {
		return fmt.Errorf("required field attempt_number missing")
	}
	if all.JobId == nil {
		return fmt.Errorf("required field job_id missing")
	}
	if all.SteerRequestUuid == nil {
		return fmt.Errorf("required field steer_request_uuid missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attempt_number", "job_id", "steer_request_uuid"})
	} else {
		return err
	}
	o.AttemptNumber = *all.AttemptNumber
	o.JobId = *all.JobId
	o.SteerRequestUuid = *all.SteerRequestUuid

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
