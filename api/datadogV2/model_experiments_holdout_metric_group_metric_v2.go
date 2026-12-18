// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutMetricGroupMetricV2 Metric binding within an additional holdout metric group.
type ExperimentsHoldoutMetricGroupMetricV2 struct {
	// Optional guardrail cutoff threshold between 0 and 1.
	GuardrailCutoff datadog.NullableFloat64 `json:"guardrail_cutoff,omitempty"`
	// UUID of the metric.
	MetricId uuid.UUID `json:"metric_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExperimentsHoldoutMetricGroupMetricV2 instantiates a new ExperimentsHoldoutMetricGroupMetricV2 object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsHoldoutMetricGroupMetricV2(metricId uuid.UUID) *ExperimentsHoldoutMetricGroupMetricV2 {
	this := ExperimentsHoldoutMetricGroupMetricV2{}
	this.MetricId = metricId
	return &this
}

// NewExperimentsHoldoutMetricGroupMetricV2WithDefaults instantiates a new ExperimentsHoldoutMetricGroupMetricV2 object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsHoldoutMetricGroupMetricV2WithDefaults() *ExperimentsHoldoutMetricGroupMetricV2 {
	this := ExperimentsHoldoutMetricGroupMetricV2{}
	return &this
}

// GetGuardrailCutoff returns the GuardrailCutoff field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ExperimentsHoldoutMetricGroupMetricV2) GetGuardrailCutoff() float64 {
	if o == nil || o.GuardrailCutoff.Get() == nil {
		var ret float64
		return ret
	}
	return *o.GuardrailCutoff.Get()
}

// GetGuardrailCutoffOk returns a tuple with the GuardrailCutoff field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ExperimentsHoldoutMetricGroupMetricV2) GetGuardrailCutoffOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.GuardrailCutoff.Get(), o.GuardrailCutoff.IsSet()
}

// HasGuardrailCutoff returns a boolean if a field has been set.
func (o *ExperimentsHoldoutMetricGroupMetricV2) HasGuardrailCutoff() bool {
	return o != nil && o.GuardrailCutoff.IsSet()
}

// SetGuardrailCutoff gets a reference to the given datadog.NullableFloat64 and assigns it to the GuardrailCutoff field.
func (o *ExperimentsHoldoutMetricGroupMetricV2) SetGuardrailCutoff(v float64) {
	o.GuardrailCutoff.Set(&v)
}

// SetGuardrailCutoffNil sets the value for GuardrailCutoff to be an explicit nil.
func (o *ExperimentsHoldoutMetricGroupMetricV2) SetGuardrailCutoffNil() {
	o.GuardrailCutoff.Set(nil)
}

// UnsetGuardrailCutoff ensures that no value is present for GuardrailCutoff, not even an explicit nil.
func (o *ExperimentsHoldoutMetricGroupMetricV2) UnsetGuardrailCutoff() {
	o.GuardrailCutoff.Unset()
}

// GetMetricId returns the MetricId field value.
func (o *ExperimentsHoldoutMetricGroupMetricV2) GetMetricId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.MetricId
}

// GetMetricIdOk returns a tuple with the MetricId field value
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutMetricGroupMetricV2) GetMetricIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MetricId, true
}

// SetMetricId sets field value.
func (o *ExperimentsHoldoutMetricGroupMetricV2) SetMetricId(v uuid.UUID) {
	o.MetricId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsHoldoutMetricGroupMetricV2) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.GuardrailCutoff.IsSet() {
		toSerialize["guardrail_cutoff"] = o.GuardrailCutoff.Get()
	}
	toSerialize["metric_id"] = o.MetricId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ExperimentsHoldoutMetricGroupMetricV2) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		GuardrailCutoff datadog.NullableFloat64 `json:"guardrail_cutoff,omitempty"`
		MetricId        *uuid.UUID              `json:"metric_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.MetricId == nil {
		return fmt.Errorf("required field metric_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"guardrail_cutoff", "metric_id"})
	} else {
		return err
	}
	o.GuardrailCutoff = all.GuardrailCutoff
	o.MetricId = *all.MetricId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
