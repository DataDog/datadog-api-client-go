// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineDatabaseSourceQueryExecution How the query runs and where it resumes between executions.
type ObservabilityPipelineDatabaseSourceQueryExecution struct {
	// Column used to track new rows, such as an auto-incrementing ID or a timestamp. Required when `mode` is `incremental`.
	// Sort rows by this column in the direction of the comparison: `>` or `>=` with `ORDER BY <column>`, `<` or `<=` with `ORDER BY <column> DESC`.
	Column *string `json:"column,omitempty"`
	// The execution mode.
	// - `batch`: Runs the same query on each execution and returns all results. Ignores end-to-end acknowledgments.
	// - `incremental`: Runs a parameterized query that returns only rows past a stored checkpoint. The query must include a placeholder for the checkpoint value (`?` for MySQL, `@P1` for Microsoft SQL Server) and an `ORDER BY` clause on `column`.
	Mode ObservabilityPipelineDatabaseSourceQueryExecutionMode `json:"mode"`
	// Checkpoint value to start querying from when no checkpoint is stored. Required when `mode` is `incremental`. Changing `start_value` or `column` discards the stored checkpoint.
	StartValue *string `json:"start_value,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewObservabilityPipelineDatabaseSourceQueryExecution instantiates a new ObservabilityPipelineDatabaseSourceQueryExecution object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewObservabilityPipelineDatabaseSourceQueryExecution(mode ObservabilityPipelineDatabaseSourceQueryExecutionMode) *ObservabilityPipelineDatabaseSourceQueryExecution {
	this := ObservabilityPipelineDatabaseSourceQueryExecution{}
	this.Mode = mode
	return &this
}

// NewObservabilityPipelineDatabaseSourceQueryExecutionWithDefaults instantiates a new ObservabilityPipelineDatabaseSourceQueryExecution object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewObservabilityPipelineDatabaseSourceQueryExecutionWithDefaults() *ObservabilityPipelineDatabaseSourceQueryExecution {
	this := ObservabilityPipelineDatabaseSourceQueryExecution{}
	return &this
}

// GetColumn returns the Column field value if set, zero value otherwise.
func (o *ObservabilityPipelineDatabaseSourceQueryExecution) GetColumn() string {
	if o == nil || o.Column == nil {
		var ret string
		return ret
	}
	return *o.Column
}

// GetColumnOk returns a tuple with the Column field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSourceQueryExecution) GetColumnOk() (*string, bool) {
	if o == nil || o.Column == nil {
		return nil, false
	}
	return o.Column, true
}

// HasColumn returns a boolean if a field has been set.
func (o *ObservabilityPipelineDatabaseSourceQueryExecution) HasColumn() bool {
	return o != nil && o.Column != nil
}

// SetColumn gets a reference to the given string and assigns it to the Column field.
func (o *ObservabilityPipelineDatabaseSourceQueryExecution) SetColumn(v string) {
	o.Column = &v
}

// GetMode returns the Mode field value.
func (o *ObservabilityPipelineDatabaseSourceQueryExecution) GetMode() ObservabilityPipelineDatabaseSourceQueryExecutionMode {
	if o == nil {
		var ret ObservabilityPipelineDatabaseSourceQueryExecutionMode
		return ret
	}
	return o.Mode
}

// GetModeOk returns a tuple with the Mode field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSourceQueryExecution) GetModeOk() (*ObservabilityPipelineDatabaseSourceQueryExecutionMode, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Mode, true
}

// SetMode sets field value.
func (o *ObservabilityPipelineDatabaseSourceQueryExecution) SetMode(v ObservabilityPipelineDatabaseSourceQueryExecutionMode) {
	o.Mode = v
}

// GetStartValue returns the StartValue field value if set, zero value otherwise.
func (o *ObservabilityPipelineDatabaseSourceQueryExecution) GetStartValue() string {
	if o == nil || o.StartValue == nil {
		var ret string
		return ret
	}
	return *o.StartValue
}

// GetStartValueOk returns a tuple with the StartValue field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSourceQueryExecution) GetStartValueOk() (*string, bool) {
	if o == nil || o.StartValue == nil {
		return nil, false
	}
	return o.StartValue, true
}

// HasStartValue returns a boolean if a field has been set.
func (o *ObservabilityPipelineDatabaseSourceQueryExecution) HasStartValue() bool {
	return o != nil && o.StartValue != nil
}

// SetStartValue gets a reference to the given string and assigns it to the StartValue field.
func (o *ObservabilityPipelineDatabaseSourceQueryExecution) SetStartValue(v string) {
	o.StartValue = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ObservabilityPipelineDatabaseSourceQueryExecution) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Column != nil {
		toSerialize["column"] = o.Column
	}
	toSerialize["mode"] = o.Mode
	if o.StartValue != nil {
		toSerialize["start_value"] = o.StartValue
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ObservabilityPipelineDatabaseSourceQueryExecution) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Column     *string                                                `json:"column,omitempty"`
		Mode       *ObservabilityPipelineDatabaseSourceQueryExecutionMode `json:"mode"`
		StartValue *string                                                `json:"start_value,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Mode == nil {
		return fmt.Errorf("required field mode missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"column", "mode", "start_value"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Column = all.Column
	if !all.Mode.IsValid() {
		hasInvalidField = true
	} else {
		o.Mode = *all.Mode
	}
	o.StartValue = all.StartValue

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
