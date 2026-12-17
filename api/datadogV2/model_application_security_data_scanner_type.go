// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ApplicationSecurityDataScannerType The type of the resource. The value should always be `application_security_data_scanner`.
type ApplicationSecurityDataScannerType string

// List of ApplicationSecurityDataScannerType.
const (
	APPLICATIONSECURITYDATASCANNERTYPE_APPLICATION_SECURITY_DATA_SCANNER ApplicationSecurityDataScannerType = "application_security_data_scanner"
)

var allowedApplicationSecurityDataScannerTypeEnumValues = []ApplicationSecurityDataScannerType{
	APPLICATIONSECURITYDATASCANNERTYPE_APPLICATION_SECURITY_DATA_SCANNER,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ApplicationSecurityDataScannerType) GetAllowedValues() []ApplicationSecurityDataScannerType {
	return allowedApplicationSecurityDataScannerTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ApplicationSecurityDataScannerType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ApplicationSecurityDataScannerType(value)
	return nil
}

// NewApplicationSecurityDataScannerTypeFromValue returns a pointer to a valid ApplicationSecurityDataScannerType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewApplicationSecurityDataScannerTypeFromValue(v string) (*ApplicationSecurityDataScannerType, error) {
	ev := ApplicationSecurityDataScannerType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ApplicationSecurityDataScannerType: valid values are %v", v, allowedApplicationSecurityDataScannerTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ApplicationSecurityDataScannerType) IsValid() bool {
	for _, existing := range allowedApplicationSecurityDataScannerTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ApplicationSecurityDataScannerType value.
func (v ApplicationSecurityDataScannerType) Ptr() *ApplicationSecurityDataScannerType {
	return &v
}
