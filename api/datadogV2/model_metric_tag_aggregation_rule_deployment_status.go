// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricTagAggregationRuleDeploymentStatus Deployment status of the rule to the Agents.
// - `deployed`: every Agent applied the latest version of the rule.
// - `in_progress`: the rule changed less than 5 minutes ago and some Agents haven't applied it yet.
// - `partially_deployed`: some Agents still hadn't applied the rule 5 minutes after it changed.
// - `unknown`: the deployment status couldn't be retrieved.
type MetricTagAggregationRuleDeploymentStatus string

// List of MetricTagAggregationRuleDeploymentStatus.
const (
	METRICTAGAGGREGATIONRULEDEPLOYMENTSTATUS_DEPLOYED           MetricTagAggregationRuleDeploymentStatus = "deployed"
	METRICTAGAGGREGATIONRULEDEPLOYMENTSTATUS_IN_PROGRESS        MetricTagAggregationRuleDeploymentStatus = "in_progress"
	METRICTAGAGGREGATIONRULEDEPLOYMENTSTATUS_PARTIALLY_DEPLOYED MetricTagAggregationRuleDeploymentStatus = "partially_deployed"
	METRICTAGAGGREGATIONRULEDEPLOYMENTSTATUS_UNKNOWN            MetricTagAggregationRuleDeploymentStatus = "unknown"
)

var allowedMetricTagAggregationRuleDeploymentStatusEnumValues = []MetricTagAggregationRuleDeploymentStatus{
	METRICTAGAGGREGATIONRULEDEPLOYMENTSTATUS_DEPLOYED,
	METRICTAGAGGREGATIONRULEDEPLOYMENTSTATUS_IN_PROGRESS,
	METRICTAGAGGREGATIONRULEDEPLOYMENTSTATUS_PARTIALLY_DEPLOYED,
	METRICTAGAGGREGATIONRULEDEPLOYMENTSTATUS_UNKNOWN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MetricTagAggregationRuleDeploymentStatus) GetAllowedValues() []MetricTagAggregationRuleDeploymentStatus {
	return allowedMetricTagAggregationRuleDeploymentStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricTagAggregationRuleDeploymentStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricTagAggregationRuleDeploymentStatus(value)
	return nil
}

// NewMetricTagAggregationRuleDeploymentStatusFromValue returns a pointer to a valid MetricTagAggregationRuleDeploymentStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricTagAggregationRuleDeploymentStatusFromValue(v string) (*MetricTagAggregationRuleDeploymentStatus, error) {
	ev := MetricTagAggregationRuleDeploymentStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricTagAggregationRuleDeploymentStatus: valid values are %v", v, allowedMetricTagAggregationRuleDeploymentStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricTagAggregationRuleDeploymentStatus) IsValid() bool {
	for _, existing := range allowedMetricTagAggregationRuleDeploymentStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricTagAggregationRuleDeploymentStatus value.
func (v MetricTagAggregationRuleDeploymentStatus) Ptr() *MetricTagAggregationRuleDeploymentStatus {
	return &v
}
