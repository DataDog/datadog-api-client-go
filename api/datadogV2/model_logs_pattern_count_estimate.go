// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LogsPatternCountEstimate Number of logs extrapolated from the sample to all matching logs.
type LogsPatternCountEstimate struct {
	// How to read an estimated count: `exact` when the count is exact, `approximate` when it
	// is about `value`, and `less_than` when it is below `value`.
	Kind LogsPatternCountEstimateKind `json:"kind"`
	// Estimated count. Use `kind` to determine how to interpret it.
	Value int64 `json:"value"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLogsPatternCountEstimate instantiates a new LogsPatternCountEstimate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLogsPatternCountEstimate(kind LogsPatternCountEstimateKind, value int64) *LogsPatternCountEstimate {
	this := LogsPatternCountEstimate{}
	this.Kind = kind
	this.Value = value
	return &this
}

// NewLogsPatternCountEstimateWithDefaults instantiates a new LogsPatternCountEstimate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLogsPatternCountEstimateWithDefaults() *LogsPatternCountEstimate {
	this := LogsPatternCountEstimate{}
	return &this
}

// GetKind returns the Kind field value.
func (o *LogsPatternCountEstimate) GetKind() LogsPatternCountEstimateKind {
	if o == nil {
		var ret LogsPatternCountEstimateKind
		return ret
	}
	return o.Kind
}

// GetKindOk returns a tuple with the Kind field value
// and a boolean to check if the value has been set.
func (o *LogsPatternCountEstimate) GetKindOk() (*LogsPatternCountEstimateKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Kind, true
}

// SetKind sets field value.
func (o *LogsPatternCountEstimate) SetKind(v LogsPatternCountEstimateKind) {
	o.Kind = v
}

// GetValue returns the Value field value.
func (o *LogsPatternCountEstimate) GetValue() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *LogsPatternCountEstimate) GetValueOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value.
func (o *LogsPatternCountEstimate) SetValue(v int64) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o LogsPatternCountEstimate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["kind"] = o.Kind
	toSerialize["value"] = o.Value

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LogsPatternCountEstimate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Kind  *LogsPatternCountEstimateKind `json:"kind"`
		Value *int64                        `json:"value"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Kind == nil {
		return fmt.Errorf("required field kind missing")
	}
	if all.Value == nil {
		return fmt.Errorf("required field value missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"kind", "value"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Kind.IsValid() {
		hasInvalidField = true
	} else {
		o.Kind = *all.Kind
	}
	o.Value = *all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
