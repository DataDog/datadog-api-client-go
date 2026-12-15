// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ClusterAutoscalingRecommendationAlternateInstanceType A scheduling-equivalent alternative instance type.
type ClusterAutoscalingRecommendationAlternateInstanceType struct {
	// The estimated hourly cost in US dollars.
	CostPerHour float64 `json:"cost_per_hour"`
	// The alternative cloud instance type.
	InstanceType string `json:"instance_type"`
	// The performance-adjusted hourly cost in US dollars, when available.
	PerformanceAdjustedCostPerHour *float64 `json:"performance_adjusted_cost_per_hour,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterAutoscalingRecommendationAlternateInstanceType instantiates a new ClusterAutoscalingRecommendationAlternateInstanceType object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterAutoscalingRecommendationAlternateInstanceType(costPerHour float64, instanceType string) *ClusterAutoscalingRecommendationAlternateInstanceType {
	this := ClusterAutoscalingRecommendationAlternateInstanceType{}
	this.CostPerHour = costPerHour
	this.InstanceType = instanceType
	return &this
}

// NewClusterAutoscalingRecommendationAlternateInstanceTypeWithDefaults instantiates a new ClusterAutoscalingRecommendationAlternateInstanceType object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterAutoscalingRecommendationAlternateInstanceTypeWithDefaults() *ClusterAutoscalingRecommendationAlternateInstanceType {
	this := ClusterAutoscalingRecommendationAlternateInstanceType{}
	return &this
}

// GetCostPerHour returns the CostPerHour field value.
func (o *ClusterAutoscalingRecommendationAlternateInstanceType) GetCostPerHour() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.CostPerHour
}

// GetCostPerHourOk returns a tuple with the CostPerHour field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAlternateInstanceType) GetCostPerHourOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CostPerHour, true
}

// SetCostPerHour sets field value.
func (o *ClusterAutoscalingRecommendationAlternateInstanceType) SetCostPerHour(v float64) {
	o.CostPerHour = v
}

// GetInstanceType returns the InstanceType field value.
func (o *ClusterAutoscalingRecommendationAlternateInstanceType) GetInstanceType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.InstanceType
}

// GetInstanceTypeOk returns a tuple with the InstanceType field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAlternateInstanceType) GetInstanceTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InstanceType, true
}

// SetInstanceType sets field value.
func (o *ClusterAutoscalingRecommendationAlternateInstanceType) SetInstanceType(v string) {
	o.InstanceType = v
}

// GetPerformanceAdjustedCostPerHour returns the PerformanceAdjustedCostPerHour field value if set, zero value otherwise.
func (o *ClusterAutoscalingRecommendationAlternateInstanceType) GetPerformanceAdjustedCostPerHour() float64 {
	if o == nil || o.PerformanceAdjustedCostPerHour == nil {
		var ret float64
		return ret
	}
	return *o.PerformanceAdjustedCostPerHour
}

// GetPerformanceAdjustedCostPerHourOk returns a tuple with the PerformanceAdjustedCostPerHour field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAlternateInstanceType) GetPerformanceAdjustedCostPerHourOk() (*float64, bool) {
	if o == nil || o.PerformanceAdjustedCostPerHour == nil {
		return nil, false
	}
	return o.PerformanceAdjustedCostPerHour, true
}

// HasPerformanceAdjustedCostPerHour returns a boolean if a field has been set.
func (o *ClusterAutoscalingRecommendationAlternateInstanceType) HasPerformanceAdjustedCostPerHour() bool {
	return o != nil && o.PerformanceAdjustedCostPerHour != nil
}

// SetPerformanceAdjustedCostPerHour gets a reference to the given float64 and assigns it to the PerformanceAdjustedCostPerHour field.
func (o *ClusterAutoscalingRecommendationAlternateInstanceType) SetPerformanceAdjustedCostPerHour(v float64) {
	o.PerformanceAdjustedCostPerHour = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterAutoscalingRecommendationAlternateInstanceType) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["cost_per_hour"] = o.CostPerHour
	toSerialize["instance_type"] = o.InstanceType
	if o.PerformanceAdjustedCostPerHour != nil {
		toSerialize["performance_adjusted_cost_per_hour"] = o.PerformanceAdjustedCostPerHour
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ClusterAutoscalingRecommendationAlternateInstanceType) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CostPerHour                    *float64 `json:"cost_per_hour"`
		InstanceType                   *string  `json:"instance_type"`
		PerformanceAdjustedCostPerHour *float64 `json:"performance_adjusted_cost_per_hour,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CostPerHour == nil {
		return fmt.Errorf("required field cost_per_hour missing")
	}
	if all.InstanceType == nil {
		return fmt.Errorf("required field instance_type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cost_per_hour", "instance_type", "performance_adjusted_cost_per_hour"})
	} else {
		return err
	}
	o.CostPerHour = *all.CostPerHour
	o.InstanceType = *all.InstanceType
	o.PerformanceAdjustedCostPerHour = all.PerformanceAdjustedCostPerHour

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
