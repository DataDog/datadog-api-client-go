// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ClusterAutoscalingRecommendationAllocation An instance type allocation in a recommendation.
type ClusterAutoscalingRecommendationAllocation struct {
	// Scheduling-equivalent alternative instance types.
	AlternateInstanceTypes []ClusterAutoscalingRecommendationAlternateInstanceType `json:"alternate_instance_types,omitempty"`
	// The instance purchasing model.
	CapacityType string `json:"capacity_type"`
	// The estimated hourly cost of this allocation in US dollars.
	CostPerHour float64 `json:"cost_per_hour"`
	// The cloud instance type.
	InstanceType string `json:"instance_type"`
	// The number of nodes of this instance type.
	NodeCount int64 `json:"node_count"`
	// The performance-adjusted hourly cost in US dollars, when available.
	PerformanceAdjustedCostPerHour *float64 `json:"performance_adjusted_cost_per_hour,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterAutoscalingRecommendationAllocation instantiates a new ClusterAutoscalingRecommendationAllocation object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterAutoscalingRecommendationAllocation(capacityType string, costPerHour float64, instanceType string, nodeCount int64) *ClusterAutoscalingRecommendationAllocation {
	this := ClusterAutoscalingRecommendationAllocation{}
	this.CapacityType = capacityType
	this.CostPerHour = costPerHour
	this.InstanceType = instanceType
	this.NodeCount = nodeCount
	return &this
}

// NewClusterAutoscalingRecommendationAllocationWithDefaults instantiates a new ClusterAutoscalingRecommendationAllocation object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterAutoscalingRecommendationAllocationWithDefaults() *ClusterAutoscalingRecommendationAllocation {
	this := ClusterAutoscalingRecommendationAllocation{}
	return &this
}

// GetAlternateInstanceTypes returns the AlternateInstanceTypes field value if set, zero value otherwise.
func (o *ClusterAutoscalingRecommendationAllocation) GetAlternateInstanceTypes() []ClusterAutoscalingRecommendationAlternateInstanceType {
	if o == nil || o.AlternateInstanceTypes == nil {
		var ret []ClusterAutoscalingRecommendationAlternateInstanceType
		return ret
	}
	return o.AlternateInstanceTypes
}

// GetAlternateInstanceTypesOk returns a tuple with the AlternateInstanceTypes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAllocation) GetAlternateInstanceTypesOk() (*[]ClusterAutoscalingRecommendationAlternateInstanceType, bool) {
	if o == nil || o.AlternateInstanceTypes == nil {
		return nil, false
	}
	return &o.AlternateInstanceTypes, true
}

// HasAlternateInstanceTypes returns a boolean if a field has been set.
func (o *ClusterAutoscalingRecommendationAllocation) HasAlternateInstanceTypes() bool {
	return o != nil && o.AlternateInstanceTypes != nil
}

// SetAlternateInstanceTypes gets a reference to the given []ClusterAutoscalingRecommendationAlternateInstanceType and assigns it to the AlternateInstanceTypes field.
func (o *ClusterAutoscalingRecommendationAllocation) SetAlternateInstanceTypes(v []ClusterAutoscalingRecommendationAlternateInstanceType) {
	o.AlternateInstanceTypes = v
}

// GetCapacityType returns the CapacityType field value.
func (o *ClusterAutoscalingRecommendationAllocation) GetCapacityType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CapacityType
}

// GetCapacityTypeOk returns a tuple with the CapacityType field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAllocation) GetCapacityTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CapacityType, true
}

// SetCapacityType sets field value.
func (o *ClusterAutoscalingRecommendationAllocation) SetCapacityType(v string) {
	o.CapacityType = v
}

// GetCostPerHour returns the CostPerHour field value.
func (o *ClusterAutoscalingRecommendationAllocation) GetCostPerHour() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.CostPerHour
}

// GetCostPerHourOk returns a tuple with the CostPerHour field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAllocation) GetCostPerHourOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CostPerHour, true
}

// SetCostPerHour sets field value.
func (o *ClusterAutoscalingRecommendationAllocation) SetCostPerHour(v float64) {
	o.CostPerHour = v
}

// GetInstanceType returns the InstanceType field value.
func (o *ClusterAutoscalingRecommendationAllocation) GetInstanceType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.InstanceType
}

// GetInstanceTypeOk returns a tuple with the InstanceType field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAllocation) GetInstanceTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InstanceType, true
}

// SetInstanceType sets field value.
func (o *ClusterAutoscalingRecommendationAllocation) SetInstanceType(v string) {
	o.InstanceType = v
}

// GetNodeCount returns the NodeCount field value.
func (o *ClusterAutoscalingRecommendationAllocation) GetNodeCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.NodeCount
}

// GetNodeCountOk returns a tuple with the NodeCount field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAllocation) GetNodeCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.NodeCount, true
}

// SetNodeCount sets field value.
func (o *ClusterAutoscalingRecommendationAllocation) SetNodeCount(v int64) {
	o.NodeCount = v
}

// GetPerformanceAdjustedCostPerHour returns the PerformanceAdjustedCostPerHour field value if set, zero value otherwise.
func (o *ClusterAutoscalingRecommendationAllocation) GetPerformanceAdjustedCostPerHour() float64 {
	if o == nil || o.PerformanceAdjustedCostPerHour == nil {
		var ret float64
		return ret
	}
	return *o.PerformanceAdjustedCostPerHour
}

// GetPerformanceAdjustedCostPerHourOk returns a tuple with the PerformanceAdjustedCostPerHour field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAllocation) GetPerformanceAdjustedCostPerHourOk() (*float64, bool) {
	if o == nil || o.PerformanceAdjustedCostPerHour == nil {
		return nil, false
	}
	return o.PerformanceAdjustedCostPerHour, true
}

// HasPerformanceAdjustedCostPerHour returns a boolean if a field has been set.
func (o *ClusterAutoscalingRecommendationAllocation) HasPerformanceAdjustedCostPerHour() bool {
	return o != nil && o.PerformanceAdjustedCostPerHour != nil
}

// SetPerformanceAdjustedCostPerHour gets a reference to the given float64 and assigns it to the PerformanceAdjustedCostPerHour field.
func (o *ClusterAutoscalingRecommendationAllocation) SetPerformanceAdjustedCostPerHour(v float64) {
	o.PerformanceAdjustedCostPerHour = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterAutoscalingRecommendationAllocation) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AlternateInstanceTypes != nil {
		toSerialize["alternate_instance_types"] = o.AlternateInstanceTypes
	}
	toSerialize["capacity_type"] = o.CapacityType
	toSerialize["cost_per_hour"] = o.CostPerHour
	toSerialize["instance_type"] = o.InstanceType
	toSerialize["node_count"] = o.NodeCount
	if o.PerformanceAdjustedCostPerHour != nil {
		toSerialize["performance_adjusted_cost_per_hour"] = o.PerformanceAdjustedCostPerHour
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ClusterAutoscalingRecommendationAllocation) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AlternateInstanceTypes         []ClusterAutoscalingRecommendationAlternateInstanceType `json:"alternate_instance_types,omitempty"`
		CapacityType                   *string                                                 `json:"capacity_type"`
		CostPerHour                    *float64                                                `json:"cost_per_hour"`
		InstanceType                   *string                                                 `json:"instance_type"`
		NodeCount                      *int64                                                  `json:"node_count"`
		PerformanceAdjustedCostPerHour *float64                                                `json:"performance_adjusted_cost_per_hour,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CapacityType == nil {
		return fmt.Errorf("required field capacity_type missing")
	}
	if all.CostPerHour == nil {
		return fmt.Errorf("required field cost_per_hour missing")
	}
	if all.InstanceType == nil {
		return fmt.Errorf("required field instance_type missing")
	}
	if all.NodeCount == nil {
		return fmt.Errorf("required field node_count missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"alternate_instance_types", "capacity_type", "cost_per_hour", "instance_type", "node_count", "performance_adjusted_cost_per_hour"})
	} else {
		return err
	}
	o.AlternateInstanceTypes = all.AlternateInstanceTypes
	o.CapacityType = *all.CapacityType
	o.CostPerHour = *all.CostPerHour
	o.InstanceType = *all.InstanceType
	o.NodeCount = *all.NodeCount
	o.PerformanceAdjustedCostPerHour = all.PerformanceAdjustedCostPerHour

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
