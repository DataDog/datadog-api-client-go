// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutFilterStatus Active holdout lifecycle status filter value.
type ExperimentsHoldoutFilterStatus string

// List of ExperimentsHoldoutFilterStatus.
const (
	EXPERIMENTSHOLDOUTFILTERSTATUS_PENDING              ExperimentsHoldoutFilterStatus = "PENDING"
	EXPERIMENTSHOLDOUTFILTERSTATUS_INCLUDING            ExperimentsHoldoutFilterStatus = "INCLUDING"
	EXPERIMENTSHOLDOUTFILTERSTATUS_WAITING_FOR_ANALYSIS ExperimentsHoldoutFilterStatus = "WAITING_FOR_ANALYSIS"
	EXPERIMENTSHOLDOUTFILTERSTATUS_ANALYSING            ExperimentsHoldoutFilterStatus = "ANALYSING"
	EXPERIMENTSHOLDOUTFILTERSTATUS_COMPLETE             ExperimentsHoldoutFilterStatus = "COMPLETE"
)

var allowedExperimentsHoldoutFilterStatusEnumValues = []ExperimentsHoldoutFilterStatus{
	EXPERIMENTSHOLDOUTFILTERSTATUS_PENDING,
	EXPERIMENTSHOLDOUTFILTERSTATUS_INCLUDING,
	EXPERIMENTSHOLDOUTFILTERSTATUS_WAITING_FOR_ANALYSIS,
	EXPERIMENTSHOLDOUTFILTERSTATUS_ANALYSING,
	EXPERIMENTSHOLDOUTFILTERSTATUS_COMPLETE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ExperimentsHoldoutFilterStatus) GetAllowedValues() []ExperimentsHoldoutFilterStatus {
	return allowedExperimentsHoldoutFilterStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ExperimentsHoldoutFilterStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ExperimentsHoldoutFilterStatus(value)
	return nil
}

// NewExperimentsHoldoutFilterStatusFromValue returns a pointer to a valid ExperimentsHoldoutFilterStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewExperimentsHoldoutFilterStatusFromValue(v string) (*ExperimentsHoldoutFilterStatus, error) {
	ev := ExperimentsHoldoutFilterStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ExperimentsHoldoutFilterStatus: valid values are %v", v, allowedExperimentsHoldoutFilterStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ExperimentsHoldoutFilterStatus) IsValid() bool {
	for _, existing := range allowedExperimentsHoldoutFilterStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ExperimentsHoldoutFilterStatus value.
func (v ExperimentsHoldoutFilterStatus) Ptr() *ExperimentsHoldoutFilterStatus {
	return &v
}
