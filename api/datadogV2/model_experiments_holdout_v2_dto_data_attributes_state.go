// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutV2DTODataAttributesState Lifecycle phase of the holdout.
type ExperimentsHoldoutV2DTODataAttributesState string

// List of ExperimentsHoldoutV2DTODataAttributesState.
const (
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_PENDING              ExperimentsHoldoutV2DTODataAttributesState = "PENDING"
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_INCLUDING            ExperimentsHoldoutV2DTODataAttributesState = "INCLUDING"
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_WAITING_FOR_ANALYSIS ExperimentsHoldoutV2DTODataAttributesState = "WAITING_FOR_ANALYSIS"
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_ANALYSING            ExperimentsHoldoutV2DTODataAttributesState = "ANALYSING"
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_COMPLETE             ExperimentsHoldoutV2DTODataAttributesState = "COMPLETE"
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_ARCHIVED             ExperimentsHoldoutV2DTODataAttributesState = "ARCHIVED"
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_UNKNOWN              ExperimentsHoldoutV2DTODataAttributesState = "UNKNOWN"
)

var allowedExperimentsHoldoutV2DTODataAttributesStateEnumValues = []ExperimentsHoldoutV2DTODataAttributesState{
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_PENDING,
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_INCLUDING,
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_WAITING_FOR_ANALYSIS,
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_ANALYSING,
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_COMPLETE,
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_ARCHIVED,
	EXPERIMENTSHOLDOUTV2DTODATAATTRIBUTESSTATE_UNKNOWN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ExperimentsHoldoutV2DTODataAttributesState) GetAllowedValues() []ExperimentsHoldoutV2DTODataAttributesState {
	return allowedExperimentsHoldoutV2DTODataAttributesStateEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ExperimentsHoldoutV2DTODataAttributesState) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ExperimentsHoldoutV2DTODataAttributesState(value)
	return nil
}

// NewExperimentsHoldoutV2DTODataAttributesStateFromValue returns a pointer to a valid ExperimentsHoldoutV2DTODataAttributesState
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewExperimentsHoldoutV2DTODataAttributesStateFromValue(v string) (*ExperimentsHoldoutV2DTODataAttributesState, error) {
	ev := ExperimentsHoldoutV2DTODataAttributesState(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ExperimentsHoldoutV2DTODataAttributesState: valid values are %v", v, allowedExperimentsHoldoutV2DTODataAttributesStateEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ExperimentsHoldoutV2DTODataAttributesState) IsValid() bool {
	for _, existing := range allowedExperimentsHoldoutV2DTODataAttributesStateEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ExperimentsHoldoutV2DTODataAttributesState value.
func (v ExperimentsHoldoutV2DTODataAttributesState) Ptr() *ExperimentsHoldoutV2DTODataAttributesState {
	return &v
}
