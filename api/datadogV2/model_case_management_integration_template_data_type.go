// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CaseManagementIntegrationTemplateDataType Integration templates resource type.
type CaseManagementIntegrationTemplateDataType string

// List of CaseManagementIntegrationTemplateDataType.
const (
	CASEMANAGEMENTINTEGRATIONTEMPLATEDATATYPE_INTEGRATION_TEMPLATES CaseManagementIntegrationTemplateDataType = "integration_templates"
)

var allowedCaseManagementIntegrationTemplateDataTypeEnumValues = []CaseManagementIntegrationTemplateDataType{
	CASEMANAGEMENTINTEGRATIONTEMPLATEDATATYPE_INTEGRATION_TEMPLATES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CaseManagementIntegrationTemplateDataType) GetAllowedValues() []CaseManagementIntegrationTemplateDataType {
	return allowedCaseManagementIntegrationTemplateDataTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CaseManagementIntegrationTemplateDataType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CaseManagementIntegrationTemplateDataType(value)
	return nil
}

// NewCaseManagementIntegrationTemplateDataTypeFromValue returns a pointer to a valid CaseManagementIntegrationTemplateDataType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCaseManagementIntegrationTemplateDataTypeFromValue(v string) (*CaseManagementIntegrationTemplateDataType, error) {
	ev := CaseManagementIntegrationTemplateDataType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CaseManagementIntegrationTemplateDataType: valid values are %v", v, allowedCaseManagementIntegrationTemplateDataTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CaseManagementIntegrationTemplateDataType) IsValid() bool {
	for _, existing := range allowedCaseManagementIntegrationTemplateDataTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CaseManagementIntegrationTemplateDataType value.
func (v CaseManagementIntegrationTemplateDataType) Ptr() *CaseManagementIntegrationTemplateDataType {
	return &v
}
