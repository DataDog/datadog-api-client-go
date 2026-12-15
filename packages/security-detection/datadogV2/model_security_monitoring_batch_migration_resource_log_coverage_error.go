// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityMonitoringBatchMigrationResourceLogCoverageError Why the count is missing. `query_failed` means the count query failed.
type SecurityMonitoringBatchMigrationResourceLogCoverageError string

// List of SecurityMonitoringBatchMigrationResourceLogCoverageError.
const (
	SECURITYMONITORINGBATCHMIGRATIONRESOURCELOGCOVERAGEERROR_QUERY_FAILED SecurityMonitoringBatchMigrationResourceLogCoverageError = "query_failed"
)

var allowedSecurityMonitoringBatchMigrationResourceLogCoverageErrorEnumValues = []SecurityMonitoringBatchMigrationResourceLogCoverageError{
	SECURITYMONITORINGBATCHMIGRATIONRESOURCELOGCOVERAGEERROR_QUERY_FAILED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityMonitoringBatchMigrationResourceLogCoverageError) GetAllowedValues() []SecurityMonitoringBatchMigrationResourceLogCoverageError {
	return allowedSecurityMonitoringBatchMigrationResourceLogCoverageErrorEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityMonitoringBatchMigrationResourceLogCoverageError) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityMonitoringBatchMigrationResourceLogCoverageError(value)
	return nil
}

// NewSecurityMonitoringBatchMigrationResourceLogCoverageErrorFromValue returns a pointer to a valid SecurityMonitoringBatchMigrationResourceLogCoverageError
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityMonitoringBatchMigrationResourceLogCoverageErrorFromValue(v string) (*SecurityMonitoringBatchMigrationResourceLogCoverageError, error) {
	ev := SecurityMonitoringBatchMigrationResourceLogCoverageError(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityMonitoringBatchMigrationResourceLogCoverageError: valid values are %v", v, allowedSecurityMonitoringBatchMigrationResourceLogCoverageErrorEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityMonitoringBatchMigrationResourceLogCoverageError) IsValid() bool {
	for _, existing := range allowedSecurityMonitoringBatchMigrationResourceLogCoverageErrorEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityMonitoringBatchMigrationResourceLogCoverageError value.
func (v SecurityMonitoringBatchMigrationResourceLogCoverageError) Ptr() *SecurityMonitoringBatchMigrationResourceLogCoverageError {
	return &v
}
