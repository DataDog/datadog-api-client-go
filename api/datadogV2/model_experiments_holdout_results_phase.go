// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutResultsPhase Holdout analysis phase whose latest successful results to return.
type ExperimentsHoldoutResultsPhase string

// List of ExperimentsHoldoutResultsPhase.
const (
	EXPERIMENTSHOLDOUTRESULTSPHASE_PRELIMINARY ExperimentsHoldoutResultsPhase = "preliminary"
	EXPERIMENTSHOLDOUTRESULTSPHASE_PRIMARY     ExperimentsHoldoutResultsPhase = "primary"
)

var allowedExperimentsHoldoutResultsPhaseEnumValues = []ExperimentsHoldoutResultsPhase{
	EXPERIMENTSHOLDOUTRESULTSPHASE_PRELIMINARY,
	EXPERIMENTSHOLDOUTRESULTSPHASE_PRIMARY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ExperimentsHoldoutResultsPhase) GetAllowedValues() []ExperimentsHoldoutResultsPhase {
	return allowedExperimentsHoldoutResultsPhaseEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ExperimentsHoldoutResultsPhase) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ExperimentsHoldoutResultsPhase(value)
	return nil
}

// NewExperimentsHoldoutResultsPhaseFromValue returns a pointer to a valid ExperimentsHoldoutResultsPhase
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewExperimentsHoldoutResultsPhaseFromValue(v string) (*ExperimentsHoldoutResultsPhase, error) {
	ev := ExperimentsHoldoutResultsPhase(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ExperimentsHoldoutResultsPhase: valid values are %v", v, allowedExperimentsHoldoutResultsPhaseEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ExperimentsHoldoutResultsPhase) IsValid() bool {
	for _, existing := range allowedExperimentsHoldoutResultsPhaseEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ExperimentsHoldoutResultsPhase value.
func (v ExperimentsHoldoutResultsPhase) Ptr() *ExperimentsHoldoutResultsPhase {
	return &v
}
