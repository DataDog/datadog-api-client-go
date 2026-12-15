// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// FindingNotificationRuleFindingType The type of security finding that the notification rule applies to.
type FindingNotificationRuleFindingType string

// List of FindingNotificationRuleFindingType.
const (
	FINDINGNOTIFICATIONRULEFINDINGTYPE_API_SECURITY                     FindingNotificationRuleFindingType = "api_security"
	FINDINGNOTIFICATIONRULEFINDINGTYPE_ATTACK_PATH                      FindingNotificationRuleFindingType = "attack_path"
	FINDINGNOTIFICATIONRULEFINDINGTYPE_HOST_AND_CONTAINER_VULNERABILITY FindingNotificationRuleFindingType = "host_and_container_vulnerability"
	FINDINGNOTIFICATIONRULEFINDINGTYPE_IAC_MISCONFIGURATION             FindingNotificationRuleFindingType = "iac_misconfiguration"
	FINDINGNOTIFICATIONRULEFINDINGTYPE_IDENTITY_RISK                    FindingNotificationRuleFindingType = "identity_risk"
	FINDINGNOTIFICATIONRULEFINDINGTYPE_LIBRARY_VULNERABILITY            FindingNotificationRuleFindingType = "library_vulnerability"
	FINDINGNOTIFICATIONRULEFINDINGTYPE_MISCONFIGURATION                 FindingNotificationRuleFindingType = "misconfiguration"
	FINDINGNOTIFICATIONRULEFINDINGTYPE_RUNTIME_CODE_VULNERABILITY       FindingNotificationRuleFindingType = "runtime_code_vulnerability"
	FINDINGNOTIFICATIONRULEFINDINGTYPE_SECRET                           FindingNotificationRuleFindingType = "secret"
	FINDINGNOTIFICATIONRULEFINDINGTYPE_SENSITIVE_DATA                   FindingNotificationRuleFindingType = "sensitive_data"
	FINDINGNOTIFICATIONRULEFINDINGTYPE_STATIC_CODE_VULNERABILITY        FindingNotificationRuleFindingType = "static_code_vulnerability"
	FINDINGNOTIFICATIONRULEFINDINGTYPE_WORKLOAD_ACTIVITY                FindingNotificationRuleFindingType = "workload_activity"
)

var allowedFindingNotificationRuleFindingTypeEnumValues = []FindingNotificationRuleFindingType{
	FINDINGNOTIFICATIONRULEFINDINGTYPE_API_SECURITY,
	FINDINGNOTIFICATIONRULEFINDINGTYPE_ATTACK_PATH,
	FINDINGNOTIFICATIONRULEFINDINGTYPE_HOST_AND_CONTAINER_VULNERABILITY,
	FINDINGNOTIFICATIONRULEFINDINGTYPE_IAC_MISCONFIGURATION,
	FINDINGNOTIFICATIONRULEFINDINGTYPE_IDENTITY_RISK,
	FINDINGNOTIFICATIONRULEFINDINGTYPE_LIBRARY_VULNERABILITY,
	FINDINGNOTIFICATIONRULEFINDINGTYPE_MISCONFIGURATION,
	FINDINGNOTIFICATIONRULEFINDINGTYPE_RUNTIME_CODE_VULNERABILITY,
	FINDINGNOTIFICATIONRULEFINDINGTYPE_SECRET,
	FINDINGNOTIFICATIONRULEFINDINGTYPE_SENSITIVE_DATA,
	FINDINGNOTIFICATIONRULEFINDINGTYPE_STATIC_CODE_VULNERABILITY,
	FINDINGNOTIFICATIONRULEFINDINGTYPE_WORKLOAD_ACTIVITY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FindingNotificationRuleFindingType) GetAllowedValues() []FindingNotificationRuleFindingType {
	return allowedFindingNotificationRuleFindingTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FindingNotificationRuleFindingType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FindingNotificationRuleFindingType(value)
	return nil
}

// NewFindingNotificationRuleFindingTypeFromValue returns a pointer to a valid FindingNotificationRuleFindingType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFindingNotificationRuleFindingTypeFromValue(v string) (*FindingNotificationRuleFindingType, error) {
	ev := FindingNotificationRuleFindingType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FindingNotificationRuleFindingType: valid values are %v", v, allowedFindingNotificationRuleFindingTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FindingNotificationRuleFindingType) IsValid() bool {
	for _, existing := range allowedFindingNotificationRuleFindingTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FindingNotificationRuleFindingType value.
func (v FindingNotificationRuleFindingType) Ptr() *FindingNotificationRuleFindingType {
	return &v
}
