// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ResumeInvestigationResponseType The resource type for resume investigation responses.
type ResumeInvestigationResponseType string

// List of ResumeInvestigationResponseType.
const (
	RESUMEINVESTIGATIONRESPONSETYPE_RESUME_INVESTIGATION ResumeInvestigationResponseType = "resume_investigation"
)

var allowedResumeInvestigationResponseTypeEnumValues = []ResumeInvestigationResponseType{
	RESUMEINVESTIGATIONRESPONSETYPE_RESUME_INVESTIGATION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ResumeInvestigationResponseType) GetAllowedValues() []ResumeInvestigationResponseType {
	return allowedResumeInvestigationResponseTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ResumeInvestigationResponseType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ResumeInvestigationResponseType(value)
	return nil
}

// NewResumeInvestigationResponseTypeFromValue returns a pointer to a valid ResumeInvestigationResponseType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewResumeInvestigationResponseTypeFromValue(v string) (*ResumeInvestigationResponseType, error) {
	ev := ResumeInvestigationResponseType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ResumeInvestigationResponseType: valid values are %v", v, allowedResumeInvestigationResponseTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ResumeInvestigationResponseType) IsValid() bool {
	for _, existing := range allowedResumeInvestigationResponseTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ResumeInvestigationResponseType value.
func (v ResumeInvestigationResponseType) Ptr() *ResumeInvestigationResponseType {
	return &v
}
