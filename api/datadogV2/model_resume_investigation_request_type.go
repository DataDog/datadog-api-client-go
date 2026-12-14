// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ResumeInvestigationRequestType The resource type for resume investigation requests.
type ResumeInvestigationRequestType string

// List of ResumeInvestigationRequestType.
const (
	RESUMEINVESTIGATIONREQUESTTYPE_RESUME_INVESTIGATION_REQUEST ResumeInvestigationRequestType = "resume_investigation_request"
)

var allowedResumeInvestigationRequestTypeEnumValues = []ResumeInvestigationRequestType{
	RESUMEINVESTIGATIONREQUESTTYPE_RESUME_INVESTIGATION_REQUEST,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ResumeInvestigationRequestType) GetAllowedValues() []ResumeInvestigationRequestType {
	return allowedResumeInvestigationRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ResumeInvestigationRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ResumeInvestigationRequestType(value)
	return nil
}

// NewResumeInvestigationRequestTypeFromValue returns a pointer to a valid ResumeInvestigationRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewResumeInvestigationRequestTypeFromValue(v string) (*ResumeInvestigationRequestType, error) {
	ev := ResumeInvestigationRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ResumeInvestigationRequestType: valid values are %v", v, allowedResumeInvestigationRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ResumeInvestigationRequestType) IsValid() bool {
	for _, existing := range allowedResumeInvestigationRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ResumeInvestigationRequestType value.
func (v ResumeInvestigationRequestType) Ptr() *ResumeInvestigationRequestType {
	return &v
}
