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

// ClusterAutoscalingRecommendationsMeta Metadata shared by all recommendations in the response.
type ClusterAutoscalingRecommendationsMeta struct {
	// The time at which the recommendations were generated.
	GeneratedAt time.Time `json:"generated_at"`
	// An opaque UUID identifying the recommendation run.
	RecommendationVersion uuid.UUID `json:"recommendation_version"`
	// If `true`, the latest run failed and the response contains the most recent successful recommendations.
	Stale bool `json:"stale"`
	// Hourly cost totals across all returned node pools.
	Totals ClusterAutoscalingRecommendationTotals `json:"totals"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterAutoscalingRecommendationsMeta instantiates a new ClusterAutoscalingRecommendationsMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterAutoscalingRecommendationsMeta(generatedAt time.Time, recommendationVersion uuid.UUID, stale bool, totals ClusterAutoscalingRecommendationTotals) *ClusterAutoscalingRecommendationsMeta {
	this := ClusterAutoscalingRecommendationsMeta{}
	this.GeneratedAt = generatedAt
	this.RecommendationVersion = recommendationVersion
	this.Stale = stale
	this.Totals = totals
	return &this
}

// NewClusterAutoscalingRecommendationsMetaWithDefaults instantiates a new ClusterAutoscalingRecommendationsMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterAutoscalingRecommendationsMetaWithDefaults() *ClusterAutoscalingRecommendationsMeta {
	this := ClusterAutoscalingRecommendationsMeta{}
	return &this
}

// GetGeneratedAt returns the GeneratedAt field value.
func (o *ClusterAutoscalingRecommendationsMeta) GetGeneratedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.GeneratedAt
}

// GetGeneratedAtOk returns a tuple with the GeneratedAt field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationsMeta) GetGeneratedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.GeneratedAt, true
}

// SetGeneratedAt sets field value.
func (o *ClusterAutoscalingRecommendationsMeta) SetGeneratedAt(v time.Time) {
	o.GeneratedAt = v
}

// GetRecommendationVersion returns the RecommendationVersion field value.
func (o *ClusterAutoscalingRecommendationsMeta) GetRecommendationVersion() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.RecommendationVersion
}

// GetRecommendationVersionOk returns a tuple with the RecommendationVersion field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationsMeta) GetRecommendationVersionOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RecommendationVersion, true
}

// SetRecommendationVersion sets field value.
func (o *ClusterAutoscalingRecommendationsMeta) SetRecommendationVersion(v uuid.UUID) {
	o.RecommendationVersion = v
}

// GetStale returns the Stale field value.
func (o *ClusterAutoscalingRecommendationsMeta) GetStale() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Stale
}

// GetStaleOk returns a tuple with the Stale field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationsMeta) GetStaleOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Stale, true
}

// SetStale sets field value.
func (o *ClusterAutoscalingRecommendationsMeta) SetStale(v bool) {
	o.Stale = v
}

// GetTotals returns the Totals field value.
func (o *ClusterAutoscalingRecommendationsMeta) GetTotals() ClusterAutoscalingRecommendationTotals {
	if o == nil {
		var ret ClusterAutoscalingRecommendationTotals
		return ret
	}
	return o.Totals
}

// GetTotalsOk returns a tuple with the Totals field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationsMeta) GetTotalsOk() (*ClusterAutoscalingRecommendationTotals, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Totals, true
}

// SetTotals sets field value.
func (o *ClusterAutoscalingRecommendationsMeta) SetTotals(v ClusterAutoscalingRecommendationTotals) {
	o.Totals = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterAutoscalingRecommendationsMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.GeneratedAt.Nanosecond() == 0 {
		toSerialize["generated_at"] = o.GeneratedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["generated_at"] = o.GeneratedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["recommendation_version"] = o.RecommendationVersion
	toSerialize["stale"] = o.Stale
	toSerialize["totals"] = o.Totals

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ClusterAutoscalingRecommendationsMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		GeneratedAt           *time.Time                              `json:"generated_at"`
		RecommendationVersion *uuid.UUID                              `json:"recommendation_version"`
		Stale                 *bool                                   `json:"stale"`
		Totals                *ClusterAutoscalingRecommendationTotals `json:"totals"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.GeneratedAt == nil {
		return fmt.Errorf("required field generated_at missing")
	}
	if all.RecommendationVersion == nil {
		return fmt.Errorf("required field recommendation_version missing")
	}
	if all.Stale == nil {
		return fmt.Errorf("required field stale missing")
	}
	if all.Totals == nil {
		return fmt.Errorf("required field totals missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"generated_at", "recommendation_version", "stale", "totals"})
	} else {
		return err
	}

	hasInvalidField := false
	o.GeneratedAt = *all.GeneratedAt
	o.RecommendationVersion = *all.RecommendationVersion
	o.Stale = *all.Stale
	if all.Totals.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Totals = *all.Totals

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
