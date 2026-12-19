// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineDatabaseSourceQuery A SQL query that the source runs on a schedule.
type ObservabilityPipelineDatabaseSourceQuery struct {
	// How the query runs and where it resumes between executions.
	Execution ObservabilityPipelineDatabaseSourceQueryExecution `json:"execution"`
	// Relative path to the `.sql` file that holds the query, resolved under the Worker's configuration directory.
	FilePath string `json:"file_path"`
	// The name of the query. Only alphanumeric characters, underscores, and hyphens are allowed.
	Name string `json:"name"`
	// A 5-field cron expression (minute hour day month weekday), in UTC, for when to run the query.
	Schedule string `json:"schedule"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewObservabilityPipelineDatabaseSourceQuery instantiates a new ObservabilityPipelineDatabaseSourceQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewObservabilityPipelineDatabaseSourceQuery(execution ObservabilityPipelineDatabaseSourceQueryExecution, filePath string, name string, schedule string) *ObservabilityPipelineDatabaseSourceQuery {
	this := ObservabilityPipelineDatabaseSourceQuery{}
	this.Execution = execution
	this.FilePath = filePath
	this.Name = name
	this.Schedule = schedule
	return &this
}

// NewObservabilityPipelineDatabaseSourceQueryWithDefaults instantiates a new ObservabilityPipelineDatabaseSourceQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewObservabilityPipelineDatabaseSourceQueryWithDefaults() *ObservabilityPipelineDatabaseSourceQuery {
	this := ObservabilityPipelineDatabaseSourceQuery{}
	return &this
}

// GetExecution returns the Execution field value.
func (o *ObservabilityPipelineDatabaseSourceQuery) GetExecution() ObservabilityPipelineDatabaseSourceQueryExecution {
	if o == nil {
		var ret ObservabilityPipelineDatabaseSourceQueryExecution
		return ret
	}
	return o.Execution
}

// GetExecutionOk returns a tuple with the Execution field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSourceQuery) GetExecutionOk() (*ObservabilityPipelineDatabaseSourceQueryExecution, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Execution, true
}

// SetExecution sets field value.
func (o *ObservabilityPipelineDatabaseSourceQuery) SetExecution(v ObservabilityPipelineDatabaseSourceQueryExecution) {
	o.Execution = v
}

// GetFilePath returns the FilePath field value.
func (o *ObservabilityPipelineDatabaseSourceQuery) GetFilePath() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.FilePath
}

// GetFilePathOk returns a tuple with the FilePath field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSourceQuery) GetFilePathOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FilePath, true
}

// SetFilePath sets field value.
func (o *ObservabilityPipelineDatabaseSourceQuery) SetFilePath(v string) {
	o.FilePath = v
}

// GetName returns the Name field value.
func (o *ObservabilityPipelineDatabaseSourceQuery) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSourceQuery) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *ObservabilityPipelineDatabaseSourceQuery) SetName(v string) {
	o.Name = v
}

// GetSchedule returns the Schedule field value.
func (o *ObservabilityPipelineDatabaseSourceQuery) GetSchedule() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Schedule
}

// GetScheduleOk returns a tuple with the Schedule field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSourceQuery) GetScheduleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Schedule, true
}

// SetSchedule sets field value.
func (o *ObservabilityPipelineDatabaseSourceQuery) SetSchedule(v string) {
	o.Schedule = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ObservabilityPipelineDatabaseSourceQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["execution"] = o.Execution
	toSerialize["file_path"] = o.FilePath
	toSerialize["name"] = o.Name
	toSerialize["schedule"] = o.Schedule

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ObservabilityPipelineDatabaseSourceQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Execution *ObservabilityPipelineDatabaseSourceQueryExecution `json:"execution"`
		FilePath  *string                                            `json:"file_path"`
		Name      *string                                            `json:"name"`
		Schedule  *string                                            `json:"schedule"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Execution == nil {
		return fmt.Errorf("required field execution missing")
	}
	if all.FilePath == nil {
		return fmt.Errorf("required field file_path missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Schedule == nil {
		return fmt.Errorf("required field schedule missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"execution", "file_path", "name", "schedule"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Execution.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Execution = *all.Execution
	o.FilePath = *all.FilePath
	o.Name = *all.Name
	o.Schedule = *all.Schedule

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
