// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricServerFilteringEntryInput Entry of a Server filtering rule write. Prefix (`metric_server_filtering_prefixes`) and except-prefix (`metric_server_filtering_except_prefixes`) entries must be literal metric-name prefixes ending in `.` (for example, `myapp.` or `a.b.`), starting with a letter and containing only letters, digits, periods, and underscores. Wildcard `*` (including match-all `*` and glob syntax such as `myapp.*`) and partial prefixes without a trailing dot (such as `s` or `myapp`) are not allowed on writes. Exact metric name entries (`metric_server_filtering_metric_names`, `metric_server_filtering_except_metric_names`) remain exact metric names with no trailing dot required.
type MetricServerFilteringEntryInput struct {
	// Server filtering entry type.
	Type MetricServerFilteringEntryType `json:"type"`
	// Entry value. For `metric_server_filtering_prefixes` and `metric_server_filtering_except_prefixes`, the value must be a literal metric-name prefix ending in `.` (for example, `myapp.` or `a.b.`), starting with a letter and containing only letters, digits, periods, and underscores; wildcard `*` (including match-all `*` and `myapp.*`) and partial prefixes without a trailing dot (such as `s` or `myapp`) are not allowed on writes. For `metric_server_filtering_metric_names` and `metric_server_filtering_except_metric_names`, an exact metric name (no trailing dot required).
	Value string `json:"value"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricServerFilteringEntryInput instantiates a new MetricServerFilteringEntryInput object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricServerFilteringEntryInput(typeVar MetricServerFilteringEntryType, value string) *MetricServerFilteringEntryInput {
	this := MetricServerFilteringEntryInput{}
	this.Type = typeVar
	this.Value = value
	return &this
}

// NewMetricServerFilteringEntryInputWithDefaults instantiates a new MetricServerFilteringEntryInput object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricServerFilteringEntryInputWithDefaults() *MetricServerFilteringEntryInput {
	this := MetricServerFilteringEntryInput{}
	return &this
}

// GetType returns the Type field value.
func (o *MetricServerFilteringEntryInput) GetType() MetricServerFilteringEntryType {
	if o == nil {
		var ret MetricServerFilteringEntryType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringEntryInput) GetTypeOk() (*MetricServerFilteringEntryType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *MetricServerFilteringEntryInput) SetType(v MetricServerFilteringEntryType) {
	o.Type = v
}

// GetValue returns the Value field value.
func (o *MetricServerFilteringEntryInput) GetValue() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringEntryInput) GetValueOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value.
func (o *MetricServerFilteringEntryInput) SetValue(v string) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricServerFilteringEntryInput) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["type"] = o.Type
	toSerialize["value"] = o.Value

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricServerFilteringEntryInput) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Type  *MetricServerFilteringEntryType `json:"type"`
		Value *string                         `json:"value"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	if all.Value == nil {
		return fmt.Errorf("required field value missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"type", "value"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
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
