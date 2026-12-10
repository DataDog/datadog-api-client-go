// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkSettingDiff A field of the run definition that differs, as the runs' snapshots name it.
type GpuBenchmarkSettingDiff struct {
	// The field, for example `workload.concurrency` or `endpoint.extra_body`.
	Field string `json:"field"`
	// The value of the run compared with.
	From string `json:"from"`
	// The value of the run.
	To string `json:"to"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkSettingDiff instantiates a new GpuBenchmarkSettingDiff object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkSettingDiff(field string, from string, to string) *GpuBenchmarkSettingDiff {
	this := GpuBenchmarkSettingDiff{}
	this.Field = field
	this.From = from
	this.To = to
	return &this
}

// NewGpuBenchmarkSettingDiffWithDefaults instantiates a new GpuBenchmarkSettingDiff object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkSettingDiffWithDefaults() *GpuBenchmarkSettingDiff {
	this := GpuBenchmarkSettingDiff{}
	return &this
}

// GetField returns the Field field value.
func (o *GpuBenchmarkSettingDiff) GetField() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Field
}

// GetFieldOk returns a tuple with the Field field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSettingDiff) GetFieldOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Field, true
}

// SetField sets field value.
func (o *GpuBenchmarkSettingDiff) SetField(v string) {
	o.Field = v
}

// GetFrom returns the From field value.
func (o *GpuBenchmarkSettingDiff) GetFrom() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.From
}

// GetFromOk returns a tuple with the From field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSettingDiff) GetFromOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.From, true
}

// SetFrom sets field value.
func (o *GpuBenchmarkSettingDiff) SetFrom(v string) {
	o.From = v
}

// GetTo returns the To field value.
func (o *GpuBenchmarkSettingDiff) GetTo() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.To
}

// GetToOk returns a tuple with the To field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkSettingDiff) GetToOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.To, true
}

// SetTo sets field value.
func (o *GpuBenchmarkSettingDiff) SetTo(v string) {
	o.To = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkSettingDiff) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["field"] = o.Field
	toSerialize["from"] = o.From
	toSerialize["to"] = o.To

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkSettingDiff) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Field *string `json:"field"`
		From  *string `json:"from"`
		To    *string `json:"to"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Field == nil {
		return fmt.Errorf("required field field missing")
	}
	if all.From == nil {
		return fmt.Errorf("required field from missing")
	}
	if all.To == nil {
		return fmt.Errorf("required field to missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"field", "from", "to"})
	} else {
		return err
	}
	o.Field = *all.Field
	o.From = *all.From
	o.To = *all.To

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
