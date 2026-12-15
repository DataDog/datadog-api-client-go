// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ClusterAutoscalingRecommendationResources Cost, utilization, and capacity values for a node pool configuration.
type ClusterAutoscalingRecommendationResources struct {
	// Estimated hourly cost in US dollars.
	CostPerHour float64 `json:"cost_per_hour"`
	// Total CPU capacity in millicores.
	CpuMillicores int64 `json:"cpu_millicores"`
	// CPU utilization as a fraction between 0 and 1.
	CpuUsagePercent float64 `json:"cpu_usage_percent"`
	// Estimated hourly cost of idle capacity in US dollars.
	IdleCostPerHour float64 `json:"idle_cost_per_hour"`
	// Total memory capacity in bytes.
	MemoryBytes int64 `json:"memory_bytes"`
	// Memory utilization as a fraction between 0 and 1.
	MemoryUsagePercent float64 `json:"memory_usage_percent"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterAutoscalingRecommendationResources instantiates a new ClusterAutoscalingRecommendationResources object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterAutoscalingRecommendationResources(costPerHour float64, cpuMillicores int64, cpuUsagePercent float64, idleCostPerHour float64, memoryBytes int64, memoryUsagePercent float64) *ClusterAutoscalingRecommendationResources {
	this := ClusterAutoscalingRecommendationResources{}
	this.CostPerHour = costPerHour
	this.CpuMillicores = cpuMillicores
	this.CpuUsagePercent = cpuUsagePercent
	this.IdleCostPerHour = idleCostPerHour
	this.MemoryBytes = memoryBytes
	this.MemoryUsagePercent = memoryUsagePercent
	return &this
}

// NewClusterAutoscalingRecommendationResourcesWithDefaults instantiates a new ClusterAutoscalingRecommendationResources object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterAutoscalingRecommendationResourcesWithDefaults() *ClusterAutoscalingRecommendationResources {
	this := ClusterAutoscalingRecommendationResources{}
	return &this
}

// GetCostPerHour returns the CostPerHour field value.
func (o *ClusterAutoscalingRecommendationResources) GetCostPerHour() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.CostPerHour
}

// GetCostPerHourOk returns a tuple with the CostPerHour field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationResources) GetCostPerHourOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CostPerHour, true
}

// SetCostPerHour sets field value.
func (o *ClusterAutoscalingRecommendationResources) SetCostPerHour(v float64) {
	o.CostPerHour = v
}

// GetCpuMillicores returns the CpuMillicores field value.
func (o *ClusterAutoscalingRecommendationResources) GetCpuMillicores() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.CpuMillicores
}

// GetCpuMillicoresOk returns a tuple with the CpuMillicores field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationResources) GetCpuMillicoresOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CpuMillicores, true
}

// SetCpuMillicores sets field value.
func (o *ClusterAutoscalingRecommendationResources) SetCpuMillicores(v int64) {
	o.CpuMillicores = v
}

// GetCpuUsagePercent returns the CpuUsagePercent field value.
func (o *ClusterAutoscalingRecommendationResources) GetCpuUsagePercent() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.CpuUsagePercent
}

// GetCpuUsagePercentOk returns a tuple with the CpuUsagePercent field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationResources) GetCpuUsagePercentOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CpuUsagePercent, true
}

// SetCpuUsagePercent sets field value.
func (o *ClusterAutoscalingRecommendationResources) SetCpuUsagePercent(v float64) {
	o.CpuUsagePercent = v
}

// GetIdleCostPerHour returns the IdleCostPerHour field value.
func (o *ClusterAutoscalingRecommendationResources) GetIdleCostPerHour() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.IdleCostPerHour
}

// GetIdleCostPerHourOk returns a tuple with the IdleCostPerHour field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationResources) GetIdleCostPerHourOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IdleCostPerHour, true
}

// SetIdleCostPerHour sets field value.
func (o *ClusterAutoscalingRecommendationResources) SetIdleCostPerHour(v float64) {
	o.IdleCostPerHour = v
}

// GetMemoryBytes returns the MemoryBytes field value.
func (o *ClusterAutoscalingRecommendationResources) GetMemoryBytes() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MemoryBytes
}

// GetMemoryBytesOk returns a tuple with the MemoryBytes field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationResources) GetMemoryBytesOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MemoryBytes, true
}

// SetMemoryBytes sets field value.
func (o *ClusterAutoscalingRecommendationResources) SetMemoryBytes(v int64) {
	o.MemoryBytes = v
}

// GetMemoryUsagePercent returns the MemoryUsagePercent field value.
func (o *ClusterAutoscalingRecommendationResources) GetMemoryUsagePercent() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.MemoryUsagePercent
}

// GetMemoryUsagePercentOk returns a tuple with the MemoryUsagePercent field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationResources) GetMemoryUsagePercentOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MemoryUsagePercent, true
}

// SetMemoryUsagePercent sets field value.
func (o *ClusterAutoscalingRecommendationResources) SetMemoryUsagePercent(v float64) {
	o.MemoryUsagePercent = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterAutoscalingRecommendationResources) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["cost_per_hour"] = o.CostPerHour
	toSerialize["cpu_millicores"] = o.CpuMillicores
	toSerialize["cpu_usage_percent"] = o.CpuUsagePercent
	toSerialize["idle_cost_per_hour"] = o.IdleCostPerHour
	toSerialize["memory_bytes"] = o.MemoryBytes
	toSerialize["memory_usage_percent"] = o.MemoryUsagePercent

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ClusterAutoscalingRecommendationResources) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CostPerHour        *float64 `json:"cost_per_hour"`
		CpuMillicores      *int64   `json:"cpu_millicores"`
		CpuUsagePercent    *float64 `json:"cpu_usage_percent"`
		IdleCostPerHour    *float64 `json:"idle_cost_per_hour"`
		MemoryBytes        *int64   `json:"memory_bytes"`
		MemoryUsagePercent *float64 `json:"memory_usage_percent"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CostPerHour == nil {
		return fmt.Errorf("required field cost_per_hour missing")
	}
	if all.CpuMillicores == nil {
		return fmt.Errorf("required field cpu_millicores missing")
	}
	if all.CpuUsagePercent == nil {
		return fmt.Errorf("required field cpu_usage_percent missing")
	}
	if all.IdleCostPerHour == nil {
		return fmt.Errorf("required field idle_cost_per_hour missing")
	}
	if all.MemoryBytes == nil {
		return fmt.Errorf("required field memory_bytes missing")
	}
	if all.MemoryUsagePercent == nil {
		return fmt.Errorf("required field memory_usage_percent missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cost_per_hour", "cpu_millicores", "cpu_usage_percent", "idle_cost_per_hour", "memory_bytes", "memory_usage_percent"})
	} else {
		return err
	}
	o.CostPerHour = *all.CostPerHour
	o.CpuMillicores = *all.CpuMillicores
	o.CpuUsagePercent = *all.CpuUsagePercent
	o.IdleCostPerHour = *all.IdleCostPerHour
	o.MemoryBytes = *all.MemoryBytes
	o.MemoryUsagePercent = *all.MemoryUsagePercent

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
