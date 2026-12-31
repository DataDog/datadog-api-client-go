// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// UserJourneyFunnelQueryComputeMetric User Journey Funnel Query Compute Metric.
type UserJourneyFunnelQueryComputeMetric string

// List of UserJourneyFunnelQueryComputeMetric.
const (
	USERJOURNEYFUNNELQUERYCOMPUTEMETRIC_USR_ID             UserJourneyFunnelQueryComputeMetric = "@usr.id"
	USERJOURNEYFUNNELQUERYCOMPUTEMETRIC_SESSION_ID         UserJourneyFunnelQueryComputeMetric = "@session.id"
	USERJOURNEYFUNNELQUERYCOMPUTEMETRIC_DD_CONVERSION_RATE UserJourneyFunnelQueryComputeMetric = "__dd.conversion_rate"
	USERJOURNEYFUNNELQUERYCOMPUTEMETRIC_DD_CONVERSION      UserJourneyFunnelQueryComputeMetric = "__dd.conversion"
)

var allowedUserJourneyFunnelQueryComputeMetricEnumValues = []UserJourneyFunnelQueryComputeMetric{
	USERJOURNEYFUNNELQUERYCOMPUTEMETRIC_USR_ID,
	USERJOURNEYFUNNELQUERYCOMPUTEMETRIC_SESSION_ID,
	USERJOURNEYFUNNELQUERYCOMPUTEMETRIC_DD_CONVERSION_RATE,
	USERJOURNEYFUNNELQUERYCOMPUTEMETRIC_DD_CONVERSION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *UserJourneyFunnelQueryComputeMetric) GetAllowedValues() []UserJourneyFunnelQueryComputeMetric {
	return allowedUserJourneyFunnelQueryComputeMetricEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *UserJourneyFunnelQueryComputeMetric) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = UserJourneyFunnelQueryComputeMetric(value)
	return nil
}

// NewUserJourneyFunnelQueryComputeMetricFromValue returns a pointer to a valid UserJourneyFunnelQueryComputeMetric
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewUserJourneyFunnelQueryComputeMetricFromValue(v string) (*UserJourneyFunnelQueryComputeMetric, error) {
	ev := UserJourneyFunnelQueryComputeMetric(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for UserJourneyFunnelQueryComputeMetric: valid values are %v", v, allowedUserJourneyFunnelQueryComputeMetricEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v UserJourneyFunnelQueryComputeMetric) IsValid() bool {
	for _, existing := range allowedUserJourneyFunnelQueryComputeMetricEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to UserJourneyFunnelQueryComputeMetric value.
func (v UserJourneyFunnelQueryComputeMetric) Ptr() *UserJourneyFunnelQueryComputeMetric {
	return &v
}
