// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ExperimentsExperimentResultsV2MetaDTO Selected experiment result run, its recorded EVSI forecast, and results freshness.
type ExperimentsExperimentResultsV2MetaDTO struct {
	// Forecast horizon and traffic counts used to calculate expected value of sample information (EVSI) for result_run_id. Assumes traffic continues at the rate observed during the lookback window. Omitted if the forecast was not recorded or could not be loaded.
	EvsiContext *ExperimentsEVSIContext `json:"evsi_context,omitempty"`
	// Whether the saved results require a refresh or their freshness cannot be confirmed. See stale_reasons for
	// details.
	IsStale *bool `json:"is_stale,omitempty"`
	// ID of the successful experiment run that produced these results.
	ResultRunId uuid.UUID `json:"result_run_id"`
	// Time when the experiment results were last updated.
	ResultsLastUpdated datadog.NullableTime `json:"results_last_updated,omitempty"`
	// Reasons the saved experiment results are stale.
	StaleReasons []string `json:"stale_reasons,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExperimentsExperimentResultsV2MetaDTO instantiates a new ExperimentsExperimentResultsV2MetaDTO object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsExperimentResultsV2MetaDTO(resultRunId uuid.UUID) *ExperimentsExperimentResultsV2MetaDTO {
	this := ExperimentsExperimentResultsV2MetaDTO{}
	this.ResultRunId = resultRunId
	return &this
}

// NewExperimentsExperimentResultsV2MetaDTOWithDefaults instantiates a new ExperimentsExperimentResultsV2MetaDTO object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsExperimentResultsV2MetaDTOWithDefaults() *ExperimentsExperimentResultsV2MetaDTO {
	this := ExperimentsExperimentResultsV2MetaDTO{}
	return &this
}

// GetEvsiContext returns the EvsiContext field value if set, zero value otherwise.
func (o *ExperimentsExperimentResultsV2MetaDTO) GetEvsiContext() ExperimentsEVSIContext {
	if o == nil || o.EvsiContext == nil {
		var ret ExperimentsEVSIContext
		return ret
	}
	return *o.EvsiContext
}

// GetEvsiContextOk returns a tuple with the EvsiContext field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsExperimentResultsV2MetaDTO) GetEvsiContextOk() (*ExperimentsEVSIContext, bool) {
	if o == nil || o.EvsiContext == nil {
		return nil, false
	}
	return o.EvsiContext, true
}

// HasEvsiContext returns a boolean if a field has been set.
func (o *ExperimentsExperimentResultsV2MetaDTO) HasEvsiContext() bool {
	return o != nil && o.EvsiContext != nil
}

// SetEvsiContext gets a reference to the given ExperimentsEVSIContext and assigns it to the EvsiContext field.
func (o *ExperimentsExperimentResultsV2MetaDTO) SetEvsiContext(v ExperimentsEVSIContext) {
	o.EvsiContext = &v
}

// GetIsStale returns the IsStale field value if set, zero value otherwise.
func (o *ExperimentsExperimentResultsV2MetaDTO) GetIsStale() bool {
	if o == nil || o.IsStale == nil {
		var ret bool
		return ret
	}
	return *o.IsStale
}

// GetIsStaleOk returns a tuple with the IsStale field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsExperimentResultsV2MetaDTO) GetIsStaleOk() (*bool, bool) {
	if o == nil || o.IsStale == nil {
		return nil, false
	}
	return o.IsStale, true
}

// HasIsStale returns a boolean if a field has been set.
func (o *ExperimentsExperimentResultsV2MetaDTO) HasIsStale() bool {
	return o != nil && o.IsStale != nil
}

// SetIsStale gets a reference to the given bool and assigns it to the IsStale field.
func (o *ExperimentsExperimentResultsV2MetaDTO) SetIsStale(v bool) {
	o.IsStale = &v
}

// GetResultRunId returns the ResultRunId field value.
func (o *ExperimentsExperimentResultsV2MetaDTO) GetResultRunId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.ResultRunId
}

// GetResultRunIdOk returns a tuple with the ResultRunId field value
// and a boolean to check if the value has been set.
func (o *ExperimentsExperimentResultsV2MetaDTO) GetResultRunIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResultRunId, true
}

// SetResultRunId sets field value.
func (o *ExperimentsExperimentResultsV2MetaDTO) SetResultRunId(v uuid.UUID) {
	o.ResultRunId = v
}

// GetResultsLastUpdated returns the ResultsLastUpdated field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ExperimentsExperimentResultsV2MetaDTO) GetResultsLastUpdated() time.Time {
	if o == nil || o.ResultsLastUpdated.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ResultsLastUpdated.Get()
}

// GetResultsLastUpdatedOk returns a tuple with the ResultsLastUpdated field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ExperimentsExperimentResultsV2MetaDTO) GetResultsLastUpdatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ResultsLastUpdated.Get(), o.ResultsLastUpdated.IsSet()
}

// HasResultsLastUpdated returns a boolean if a field has been set.
func (o *ExperimentsExperimentResultsV2MetaDTO) HasResultsLastUpdated() bool {
	return o != nil && o.ResultsLastUpdated.IsSet()
}

// SetResultsLastUpdated gets a reference to the given datadog.NullableTime and assigns it to the ResultsLastUpdated field.
func (o *ExperimentsExperimentResultsV2MetaDTO) SetResultsLastUpdated(v time.Time) {
	o.ResultsLastUpdated.Set(&v)
}

// SetResultsLastUpdatedNil sets the value for ResultsLastUpdated to be an explicit nil.
func (o *ExperimentsExperimentResultsV2MetaDTO) SetResultsLastUpdatedNil() {
	o.ResultsLastUpdated.Set(nil)
}

// UnsetResultsLastUpdated ensures that no value is present for ResultsLastUpdated, not even an explicit nil.
func (o *ExperimentsExperimentResultsV2MetaDTO) UnsetResultsLastUpdated() {
	o.ResultsLastUpdated.Unset()
}

// GetStaleReasons returns the StaleReasons field value if set, zero value otherwise.
func (o *ExperimentsExperimentResultsV2MetaDTO) GetStaleReasons() []string {
	if o == nil || o.StaleReasons == nil {
		var ret []string
		return ret
	}
	return o.StaleReasons
}

// GetStaleReasonsOk returns a tuple with the StaleReasons field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsExperimentResultsV2MetaDTO) GetStaleReasonsOk() (*[]string, bool) {
	if o == nil || o.StaleReasons == nil {
		return nil, false
	}
	return &o.StaleReasons, true
}

// HasStaleReasons returns a boolean if a field has been set.
func (o *ExperimentsExperimentResultsV2MetaDTO) HasStaleReasons() bool {
	return o != nil && o.StaleReasons != nil
}

// SetStaleReasons gets a reference to the given []string and assigns it to the StaleReasons field.
func (o *ExperimentsExperimentResultsV2MetaDTO) SetStaleReasons(v []string) {
	o.StaleReasons = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsExperimentResultsV2MetaDTO) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.EvsiContext != nil {
		toSerialize["evsi_context"] = o.EvsiContext
	}
	if o.IsStale != nil {
		toSerialize["is_stale"] = o.IsStale
	}
	toSerialize["result_run_id"] = o.ResultRunId
	if o.ResultsLastUpdated.IsSet() {
		toSerialize["results_last_updated"] = o.ResultsLastUpdated.Get()
	}
	if o.StaleReasons != nil {
		toSerialize["stale_reasons"] = o.StaleReasons
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ExperimentsExperimentResultsV2MetaDTO) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		EvsiContext        *ExperimentsEVSIContext `json:"evsi_context,omitempty"`
		IsStale            *bool                   `json:"is_stale,omitempty"`
		ResultRunId        *uuid.UUID              `json:"result_run_id"`
		ResultsLastUpdated datadog.NullableTime    `json:"results_last_updated,omitempty"`
		StaleReasons       []string                `json:"stale_reasons,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ResultRunId == nil {
		return fmt.Errorf("required field result_run_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"evsi_context", "is_stale", "result_run_id", "results_last_updated", "stale_reasons"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.EvsiContext != nil && all.EvsiContext.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.EvsiContext = all.EvsiContext
	o.IsStale = all.IsStale
	o.ResultRunId = *all.ResultRunId
	o.ResultsLastUpdated = all.ResultsLastUpdated
	o.StaleReasons = all.StaleReasons

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
