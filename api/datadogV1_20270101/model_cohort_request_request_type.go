// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CohortRequestRequestType Request type discriminator.
type CohortRequestRequestType string

// List of CohortRequestRequestType.
const (
	COHORTREQUESTREQUESTTYPE_COHORT CohortRequestRequestType = "cohort"
)

var allowedCohortRequestRequestTypeEnumValues = []CohortRequestRequestType{
	COHORTREQUESTREQUESTTYPE_COHORT,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CohortRequestRequestType) GetAllowedValues() []CohortRequestRequestType {
	return allowedCohortRequestRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CohortRequestRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CohortRequestRequestType(value)
	return nil
}

// NewCohortRequestRequestTypeFromValue returns a pointer to a valid CohortRequestRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCohortRequestRequestTypeFromValue(v string) (*CohortRequestRequestType, error) {
	ev := CohortRequestRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CohortRequestRequestType: valid values are %v", v, allowedCohortRequestRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CohortRequestRequestType) IsValid() bool {
	for _, existing := range allowedCohortRequestRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CohortRequestRequestType value.
func (v CohortRequestRequestType) Ptr() *CohortRequestRequestType {
	return &v
}
