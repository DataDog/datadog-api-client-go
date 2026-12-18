// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricAgentFilteringDeploymentFailure Agent deployment failure information.
type MetricAgentFilteringDeploymentFailure struct {
	// Number of Agents that failed to apply the rule.
	FailedAgentCount int64 `json:"failed_agent_count"`
	// Failure message.
	FailureMessage string `json:"failure_message"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricAgentFilteringDeploymentFailure instantiates a new MetricAgentFilteringDeploymentFailure object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricAgentFilteringDeploymentFailure(failedAgentCount int64, failureMessage string) *MetricAgentFilteringDeploymentFailure {
	this := MetricAgentFilteringDeploymentFailure{}
	this.FailedAgentCount = failedAgentCount
	this.FailureMessage = failureMessage
	return &this
}

// NewMetricAgentFilteringDeploymentFailureWithDefaults instantiates a new MetricAgentFilteringDeploymentFailure object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricAgentFilteringDeploymentFailureWithDefaults() *MetricAgentFilteringDeploymentFailure {
	this := MetricAgentFilteringDeploymentFailure{}
	return &this
}

// GetFailedAgentCount returns the FailedAgentCount field value.
func (o *MetricAgentFilteringDeploymentFailure) GetFailedAgentCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.FailedAgentCount
}

// GetFailedAgentCountOk returns a tuple with the FailedAgentCount field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringDeploymentFailure) GetFailedAgentCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FailedAgentCount, true
}

// SetFailedAgentCount sets field value.
func (o *MetricAgentFilteringDeploymentFailure) SetFailedAgentCount(v int64) {
	o.FailedAgentCount = v
}

// GetFailureMessage returns the FailureMessage field value.
func (o *MetricAgentFilteringDeploymentFailure) GetFailureMessage() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.FailureMessage
}

// GetFailureMessageOk returns a tuple with the FailureMessage field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringDeploymentFailure) GetFailureMessageOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FailureMessage, true
}

// SetFailureMessage sets field value.
func (o *MetricAgentFilteringDeploymentFailure) SetFailureMessage(v string) {
	o.FailureMessage = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricAgentFilteringDeploymentFailure) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["failed_agent_count"] = o.FailedAgentCount
	toSerialize["failure_message"] = o.FailureMessage

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricAgentFilteringDeploymentFailure) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		FailedAgentCount *int64  `json:"failed_agent_count"`
		FailureMessage   *string `json:"failure_message"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.FailedAgentCount == nil {
		return fmt.Errorf("required field failed_agent_count missing")
	}
	if all.FailureMessage == nil {
		return fmt.Errorf("required field failure_message missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"failed_agent_count", "failure_message"})
	} else {
		return err
	}
	o.FailedAgentCount = *all.FailedAgentCount
	o.FailureMessage = *all.FailureMessage

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
