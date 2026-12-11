// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AWSManagedPolicyValidationStatus Result of the managed policy check. `VALIDATION_STATUS_OK` means the policy is attached and
// `VALIDATION_STATUS_MISSING_POLICY` means it is not. `VALIDATION_STATUS_CREDENTIAL_ERROR` and
// `VALIDATION_STATUS_PERMISSION_ERROR` mean Datadog could not complete the check because it could
// not assume the integration's credentials or was not allowed to list its attached policies.
// `VALIDATION_STATUS_UNSPECIFIED` is the default value and is not returned for a completed check;
// treat it as an unknown result.
type AWSManagedPolicyValidationStatus string

// List of AWSManagedPolicyValidationStatus.
const (
	AWSMANAGEDPOLICYVALIDATIONSTATUS_VALIDATION_STATUS_UNSPECIFIED      AWSManagedPolicyValidationStatus = "VALIDATION_STATUS_UNSPECIFIED"
	AWSMANAGEDPOLICYVALIDATIONSTATUS_VALIDATION_STATUS_OK               AWSManagedPolicyValidationStatus = "VALIDATION_STATUS_OK"
	AWSMANAGEDPOLICYVALIDATIONSTATUS_VALIDATION_STATUS_MISSING_POLICY   AWSManagedPolicyValidationStatus = "VALIDATION_STATUS_MISSING_POLICY"
	AWSMANAGEDPOLICYVALIDATIONSTATUS_VALIDATION_STATUS_CREDENTIAL_ERROR AWSManagedPolicyValidationStatus = "VALIDATION_STATUS_CREDENTIAL_ERROR"
	AWSMANAGEDPOLICYVALIDATIONSTATUS_VALIDATION_STATUS_PERMISSION_ERROR AWSManagedPolicyValidationStatus = "VALIDATION_STATUS_PERMISSION_ERROR"
)

var allowedAWSManagedPolicyValidationStatusEnumValues = []AWSManagedPolicyValidationStatus{
	AWSMANAGEDPOLICYVALIDATIONSTATUS_VALIDATION_STATUS_UNSPECIFIED,
	AWSMANAGEDPOLICYVALIDATIONSTATUS_VALIDATION_STATUS_OK,
	AWSMANAGEDPOLICYVALIDATIONSTATUS_VALIDATION_STATUS_MISSING_POLICY,
	AWSMANAGEDPOLICYVALIDATIONSTATUS_VALIDATION_STATUS_CREDENTIAL_ERROR,
	AWSMANAGEDPOLICYVALIDATIONSTATUS_VALIDATION_STATUS_PERMISSION_ERROR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AWSManagedPolicyValidationStatus) GetAllowedValues() []AWSManagedPolicyValidationStatus {
	return allowedAWSManagedPolicyValidationStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AWSManagedPolicyValidationStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AWSManagedPolicyValidationStatus(value)
	return nil
}

// NewAWSManagedPolicyValidationStatusFromValue returns a pointer to a valid AWSManagedPolicyValidationStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAWSManagedPolicyValidationStatusFromValue(v string) (*AWSManagedPolicyValidationStatus, error) {
	ev := AWSManagedPolicyValidationStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AWSManagedPolicyValidationStatus: valid values are %v", v, allowedAWSManagedPolicyValidationStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AWSManagedPolicyValidationStatus) IsValid() bool {
	for _, existing := range allowedAWSManagedPolicyValidationStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AWSManagedPolicyValidationStatus value.
func (v AWSManagedPolicyValidationStatus) Ptr() *AWSManagedPolicyValidationStatus {
	return &v
}
