// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkCostGpus One role's GPUs and their price.
type GpuBenchmarkCostGpus struct {
	// Number of GPUs.
	Count int64 `json:"count"`
	// Cloud instance type that Cloud Cost Management's catalog priced. Unset for other prices.
	InstanceType *string `json:"instance_type,omitempty"`
	// GPU model. Unset when nothing names it.
	Model *string `json:"model,omitempty"`
	// Cloud region that Cloud Cost Management's catalog priced the instance in. Unset for other prices.
	Region *string `json:"region,omitempty"`
	// Role of the workers. Unset for the GPUs the benchmark declares.
	Role *string `json:"role,omitempty"`
	// Price of one GPU per hour, in US dollars.
	UsdPerGpuHour float64 `json:"usd_per_gpu_hour"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkCostGpus instantiates a new GpuBenchmarkCostGpus object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkCostGpus(count int64, usdPerGpuHour float64) *GpuBenchmarkCostGpus {
	this := GpuBenchmarkCostGpus{}
	this.Count = count
	this.UsdPerGpuHour = usdPerGpuHour
	return &this
}

// NewGpuBenchmarkCostGpusWithDefaults instantiates a new GpuBenchmarkCostGpus object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkCostGpusWithDefaults() *GpuBenchmarkCostGpus {
	this := GpuBenchmarkCostGpus{}
	return &this
}

// GetCount returns the Count field value.
func (o *GpuBenchmarkCostGpus) GetCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Count
}

// GetCountOk returns a tuple with the Count field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCostGpus) GetCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Count, true
}

// SetCount sets field value.
func (o *GpuBenchmarkCostGpus) SetCount(v int64) {
	o.Count = v
}

// GetInstanceType returns the InstanceType field value if set, zero value otherwise.
func (o *GpuBenchmarkCostGpus) GetInstanceType() string {
	if o == nil || o.InstanceType == nil {
		var ret string
		return ret
	}
	return *o.InstanceType
}

// GetInstanceTypeOk returns a tuple with the InstanceType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCostGpus) GetInstanceTypeOk() (*string, bool) {
	if o == nil || o.InstanceType == nil {
		return nil, false
	}
	return o.InstanceType, true
}

// HasInstanceType returns a boolean if a field has been set.
func (o *GpuBenchmarkCostGpus) HasInstanceType() bool {
	return o != nil && o.InstanceType != nil
}

// SetInstanceType gets a reference to the given string and assigns it to the InstanceType field.
func (o *GpuBenchmarkCostGpus) SetInstanceType(v string) {
	o.InstanceType = &v
}

// GetModel returns the Model field value if set, zero value otherwise.
func (o *GpuBenchmarkCostGpus) GetModel() string {
	if o == nil || o.Model == nil {
		var ret string
		return ret
	}
	return *o.Model
}

// GetModelOk returns a tuple with the Model field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCostGpus) GetModelOk() (*string, bool) {
	if o == nil || o.Model == nil {
		return nil, false
	}
	return o.Model, true
}

// HasModel returns a boolean if a field has been set.
func (o *GpuBenchmarkCostGpus) HasModel() bool {
	return o != nil && o.Model != nil
}

// SetModel gets a reference to the given string and assigns it to the Model field.
func (o *GpuBenchmarkCostGpus) SetModel(v string) {
	o.Model = &v
}

// GetRegion returns the Region field value if set, zero value otherwise.
func (o *GpuBenchmarkCostGpus) GetRegion() string {
	if o == nil || o.Region == nil {
		var ret string
		return ret
	}
	return *o.Region
}

// GetRegionOk returns a tuple with the Region field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCostGpus) GetRegionOk() (*string, bool) {
	if o == nil || o.Region == nil {
		return nil, false
	}
	return o.Region, true
}

// HasRegion returns a boolean if a field has been set.
func (o *GpuBenchmarkCostGpus) HasRegion() bool {
	return o != nil && o.Region != nil
}

// SetRegion gets a reference to the given string and assigns it to the Region field.
func (o *GpuBenchmarkCostGpus) SetRegion(v string) {
	o.Region = &v
}

// GetRole returns the Role field value if set, zero value otherwise.
func (o *GpuBenchmarkCostGpus) GetRole() string {
	if o == nil || o.Role == nil {
		var ret string
		return ret
	}
	return *o.Role
}

// GetRoleOk returns a tuple with the Role field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCostGpus) GetRoleOk() (*string, bool) {
	if o == nil || o.Role == nil {
		return nil, false
	}
	return o.Role, true
}

// HasRole returns a boolean if a field has been set.
func (o *GpuBenchmarkCostGpus) HasRole() bool {
	return o != nil && o.Role != nil
}

// SetRole gets a reference to the given string and assigns it to the Role field.
func (o *GpuBenchmarkCostGpus) SetRole(v string) {
	o.Role = &v
}

// GetUsdPerGpuHour returns the UsdPerGpuHour field value.
func (o *GpuBenchmarkCostGpus) GetUsdPerGpuHour() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.UsdPerGpuHour
}

// GetUsdPerGpuHourOk returns a tuple with the UsdPerGpuHour field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkCostGpus) GetUsdPerGpuHourOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UsdPerGpuHour, true
}

// SetUsdPerGpuHour sets field value.
func (o *GpuBenchmarkCostGpus) SetUsdPerGpuHour(v float64) {
	o.UsdPerGpuHour = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkCostGpus) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["count"] = o.Count
	if o.InstanceType != nil {
		toSerialize["instance_type"] = o.InstanceType
	}
	if o.Model != nil {
		toSerialize["model"] = o.Model
	}
	if o.Region != nil {
		toSerialize["region"] = o.Region
	}
	if o.Role != nil {
		toSerialize["role"] = o.Role
	}
	toSerialize["usd_per_gpu_hour"] = o.UsdPerGpuHour

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkCostGpus) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Count         *int64   `json:"count"`
		InstanceType  *string  `json:"instance_type,omitempty"`
		Model         *string  `json:"model,omitempty"`
		Region        *string  `json:"region,omitempty"`
		Role          *string  `json:"role,omitempty"`
		UsdPerGpuHour *float64 `json:"usd_per_gpu_hour"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Count == nil {
		return fmt.Errorf("required field count missing")
	}
	if all.UsdPerGpuHour == nil {
		return fmt.Errorf("required field usd_per_gpu_hour missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"count", "instance_type", "model", "region", "role", "usd_per_gpu_hour"})
	} else {
		return err
	}
	o.Count = *all.Count
	o.InstanceType = all.InstanceType
	o.Model = all.Model
	o.Region = all.Region
	o.Role = all.Role
	o.UsdPerGpuHour = *all.UsdPerGpuHour

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
