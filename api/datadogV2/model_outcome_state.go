// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OutcomeState The state of an outcome. `n/a` means the rule has no data for the entity; it cannot be written.
type OutcomeState string

// List of OutcomeState.
const (
	OUTCOMESTATE_PASS           OutcomeState = "pass"
	OUTCOMESTATE_FAIL           OutcomeState = "fail"
	OUTCOMESTATE_SKIP           OutcomeState = "skip"
	OUTCOMESTATE_NOT_APPLICABLE OutcomeState = "n/a"
)

var allowedOutcomeStateEnumValues = []OutcomeState{
	OUTCOMESTATE_PASS,
	OUTCOMESTATE_FAIL,
	OUTCOMESTATE_SKIP,
	OUTCOMESTATE_NOT_APPLICABLE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *OutcomeState) GetAllowedValues() []OutcomeState {
	return allowedOutcomeStateEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *OutcomeState) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = OutcomeState(value)
	return nil
}

// NewOutcomeStateFromValue returns a pointer to a valid OutcomeState
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewOutcomeStateFromValue(v string) (*OutcomeState, error) {
	ev := OutcomeState(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for OutcomeState: valid values are %v", v, allowedOutcomeStateEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v OutcomeState) IsValid() bool {
	for _, existing := range allowedOutcomeStateEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to OutcomeState value.
func (v OutcomeState) Ptr() *OutcomeState {
	return &v
}
