// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ClusterAutoscalingRecommendationTotals Hourly cost totals across all returned node pools.
type ClusterAutoscalingRecommendationTotals struct {
	// Estimated hourly cost of the current configuration in US dollars.
	CurrentCostPerHour float64 `json:"current_cost_per_hour"`
	// Estimated hourly cost of the recommended configuration in US dollars.
	RecommendedCostPerHour float64 `json:"recommended_cost_per_hour"`
	// Estimated hourly savings in US dollars.
	SavingsPerHour float64 `json:"savings_per_hour"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterAutoscalingRecommendationTotals instantiates a new ClusterAutoscalingRecommendationTotals object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterAutoscalingRecommendationTotals(currentCostPerHour float64, recommendedCostPerHour float64, savingsPerHour float64) *ClusterAutoscalingRecommendationTotals {
	this := ClusterAutoscalingRecommendationTotals{}
	this.CurrentCostPerHour = currentCostPerHour
	this.RecommendedCostPerHour = recommendedCostPerHour
	this.SavingsPerHour = savingsPerHour
	return &this
}

// NewClusterAutoscalingRecommendationTotalsWithDefaults instantiates a new ClusterAutoscalingRecommendationTotals object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterAutoscalingRecommendationTotalsWithDefaults() *ClusterAutoscalingRecommendationTotals {
	this := ClusterAutoscalingRecommendationTotals{}
	return &this
}

// GetCurrentCostPerHour returns the CurrentCostPerHour field value.
func (o *ClusterAutoscalingRecommendationTotals) GetCurrentCostPerHour() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.CurrentCostPerHour
}

// GetCurrentCostPerHourOk returns a tuple with the CurrentCostPerHour field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationTotals) GetCurrentCostPerHourOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CurrentCostPerHour, true
}

// SetCurrentCostPerHour sets field value.
func (o *ClusterAutoscalingRecommendationTotals) SetCurrentCostPerHour(v float64) {
	o.CurrentCostPerHour = v
}

// GetRecommendedCostPerHour returns the RecommendedCostPerHour field value.
func (o *ClusterAutoscalingRecommendationTotals) GetRecommendedCostPerHour() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.RecommendedCostPerHour
}

// GetRecommendedCostPerHourOk returns a tuple with the RecommendedCostPerHour field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationTotals) GetRecommendedCostPerHourOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RecommendedCostPerHour, true
}

// SetRecommendedCostPerHour sets field value.
func (o *ClusterAutoscalingRecommendationTotals) SetRecommendedCostPerHour(v float64) {
	o.RecommendedCostPerHour = v
}

// GetSavingsPerHour returns the SavingsPerHour field value.
func (o *ClusterAutoscalingRecommendationTotals) GetSavingsPerHour() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.SavingsPerHour
}

// GetSavingsPerHourOk returns a tuple with the SavingsPerHour field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationTotals) GetSavingsPerHourOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SavingsPerHour, true
}

// SetSavingsPerHour sets field value.
func (o *ClusterAutoscalingRecommendationTotals) SetSavingsPerHour(v float64) {
	o.SavingsPerHour = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterAutoscalingRecommendationTotals) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["current_cost_per_hour"] = o.CurrentCostPerHour
	toSerialize["recommended_cost_per_hour"] = o.RecommendedCostPerHour
	toSerialize["savings_per_hour"] = o.SavingsPerHour

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ClusterAutoscalingRecommendationTotals) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CurrentCostPerHour     *float64 `json:"current_cost_per_hour"`
		RecommendedCostPerHour *float64 `json:"recommended_cost_per_hour"`
		SavingsPerHour         *float64 `json:"savings_per_hour"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CurrentCostPerHour == nil {
		return fmt.Errorf("required field current_cost_per_hour missing")
	}
	if all.RecommendedCostPerHour == nil {
		return fmt.Errorf("required field recommended_cost_per_hour missing")
	}
	if all.SavingsPerHour == nil {
		return fmt.Errorf("required field savings_per_hour missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"current_cost_per_hour", "recommended_cost_per_hour", "savings_per_hour"})
	} else {
		return err
	}
	o.CurrentCostPerHour = *all.CurrentCostPerHour
	o.RecommendedCostPerHour = *all.RecommendedCostPerHour
	o.SavingsPerHour = *all.SavingsPerHour

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
