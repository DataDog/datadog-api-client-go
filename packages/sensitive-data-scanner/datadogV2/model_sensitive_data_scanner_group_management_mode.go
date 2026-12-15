// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SensitiveDataScannerGroupManagementMode How the rules of the scanning group are managed. A `managed` group includes every library rule
// with one of its subscribed rule labels. A `user` group only includes the rules added to it.
type SensitiveDataScannerGroupManagementMode string

// List of SensitiveDataScannerGroupManagementMode.
const (
	SENSITIVEDATASCANNERGROUPMANAGEMENTMODE_MANAGED SensitiveDataScannerGroupManagementMode = "managed"
	SENSITIVEDATASCANNERGROUPMANAGEMENTMODE_USER    SensitiveDataScannerGroupManagementMode = "user"
)

var allowedSensitiveDataScannerGroupManagementModeEnumValues = []SensitiveDataScannerGroupManagementMode{
	SENSITIVEDATASCANNERGROUPMANAGEMENTMODE_MANAGED,
	SENSITIVEDATASCANNERGROUPMANAGEMENTMODE_USER,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SensitiveDataScannerGroupManagementMode) GetAllowedValues() []SensitiveDataScannerGroupManagementMode {
	return allowedSensitiveDataScannerGroupManagementModeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SensitiveDataScannerGroupManagementMode) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SensitiveDataScannerGroupManagementMode(value)
	return nil
}

// NewSensitiveDataScannerGroupManagementModeFromValue returns a pointer to a valid SensitiveDataScannerGroupManagementMode
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSensitiveDataScannerGroupManagementModeFromValue(v string) (*SensitiveDataScannerGroupManagementMode, error) {
	ev := SensitiveDataScannerGroupManagementMode(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SensitiveDataScannerGroupManagementMode: valid values are %v", v, allowedSensitiveDataScannerGroupManagementModeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SensitiveDataScannerGroupManagementMode) IsValid() bool {
	for _, existing := range allowedSensitiveDataScannerGroupManagementModeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SensitiveDataScannerGroupManagementMode value.
func (v SensitiveDataScannerGroupManagementMode) Ptr() *SensitiveDataScannerGroupManagementMode {
	return &v
}
