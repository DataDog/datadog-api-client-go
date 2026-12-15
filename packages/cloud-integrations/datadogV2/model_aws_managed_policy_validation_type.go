// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AWSManagedPolicyValidationType AWS managed policy validation resource type.
type AWSManagedPolicyValidationType string

// List of AWSManagedPolicyValidationType.
const (
	AWSMANAGEDPOLICYVALIDATIONTYPE_MANAGED_POLICY_VALIDATION AWSManagedPolicyValidationType = "managed_policy_validation"
)

var allowedAWSManagedPolicyValidationTypeEnumValues = []AWSManagedPolicyValidationType{
	AWSMANAGEDPOLICYVALIDATIONTYPE_MANAGED_POLICY_VALIDATION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AWSManagedPolicyValidationType) GetAllowedValues() []AWSManagedPolicyValidationType {
	return allowedAWSManagedPolicyValidationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AWSManagedPolicyValidationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AWSManagedPolicyValidationType(value)
	return nil
}

// NewAWSManagedPolicyValidationTypeFromValue returns a pointer to a valid AWSManagedPolicyValidationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAWSManagedPolicyValidationTypeFromValue(v string) (*AWSManagedPolicyValidationType, error) {
	ev := AWSManagedPolicyValidationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AWSManagedPolicyValidationType: valid values are %v", v, allowedAWSManagedPolicyValidationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AWSManagedPolicyValidationType) IsValid() bool {
	for _, existing := range allowedAWSManagedPolicyValidationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AWSManagedPolicyValidationType value.
func (v AWSManagedPolicyValidationType) Ptr() *AWSManagedPolicyValidationType {
	return &v
}
