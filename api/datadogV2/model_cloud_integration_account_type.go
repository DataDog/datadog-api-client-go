// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CloudIntegrationAccountType The type of the cloud integration account resource. Always `account`.
type CloudIntegrationAccountType string

// List of CloudIntegrationAccountType.
const (
	CLOUDINTEGRATIONACCOUNTTYPE_ACCOUNT CloudIntegrationAccountType = "account"
)

var allowedCloudIntegrationAccountTypeEnumValues = []CloudIntegrationAccountType{
	CLOUDINTEGRATIONACCOUNTTYPE_ACCOUNT,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CloudIntegrationAccountType) GetAllowedValues() []CloudIntegrationAccountType {
	return allowedCloudIntegrationAccountTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CloudIntegrationAccountType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CloudIntegrationAccountType(value)
	return nil
}

// NewCloudIntegrationAccountTypeFromValue returns a pointer to a valid CloudIntegrationAccountType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCloudIntegrationAccountTypeFromValue(v string) (*CloudIntegrationAccountType, error) {
	ev := CloudIntegrationAccountType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CloudIntegrationAccountType: valid values are %v", v, allowedCloudIntegrationAccountTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CloudIntegrationAccountType) IsValid() bool {
	for _, existing := range allowedCloudIntegrationAccountTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CloudIntegrationAccountType value.
func (v CloudIntegrationAccountType) Ptr() *CloudIntegrationAccountType {
	return &v
}
