// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityMonitoringBatchMigrationResourceLogCoverageScope What was counted: `rule_query` for the rule's own query, or `log_source` for one source
// it names, counted because the rule query matched nothing.
type SecurityMonitoringBatchMigrationResourceLogCoverageScope string

// List of SecurityMonitoringBatchMigrationResourceLogCoverageScope.
const (
	SECURITYMONITORINGBATCHMIGRATIONRESOURCELOGCOVERAGESCOPE_RULE_QUERY SecurityMonitoringBatchMigrationResourceLogCoverageScope = "rule_query"
	SECURITYMONITORINGBATCHMIGRATIONRESOURCELOGCOVERAGESCOPE_LOG_SOURCE SecurityMonitoringBatchMigrationResourceLogCoverageScope = "log_source"
)

var allowedSecurityMonitoringBatchMigrationResourceLogCoverageScopeEnumValues = []SecurityMonitoringBatchMigrationResourceLogCoverageScope{
	SECURITYMONITORINGBATCHMIGRATIONRESOURCELOGCOVERAGESCOPE_RULE_QUERY,
	SECURITYMONITORINGBATCHMIGRATIONRESOURCELOGCOVERAGESCOPE_LOG_SOURCE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityMonitoringBatchMigrationResourceLogCoverageScope) GetAllowedValues() []SecurityMonitoringBatchMigrationResourceLogCoverageScope {
	return allowedSecurityMonitoringBatchMigrationResourceLogCoverageScopeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityMonitoringBatchMigrationResourceLogCoverageScope) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityMonitoringBatchMigrationResourceLogCoverageScope(value)
	return nil
}

// NewSecurityMonitoringBatchMigrationResourceLogCoverageScopeFromValue returns a pointer to a valid SecurityMonitoringBatchMigrationResourceLogCoverageScope
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityMonitoringBatchMigrationResourceLogCoverageScopeFromValue(v string) (*SecurityMonitoringBatchMigrationResourceLogCoverageScope, error) {
	ev := SecurityMonitoringBatchMigrationResourceLogCoverageScope(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityMonitoringBatchMigrationResourceLogCoverageScope: valid values are %v", v, allowedSecurityMonitoringBatchMigrationResourceLogCoverageScopeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityMonitoringBatchMigrationResourceLogCoverageScope) IsValid() bool {
	for _, existing := range allowedSecurityMonitoringBatchMigrationResourceLogCoverageScopeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityMonitoringBatchMigrationResourceLogCoverageScope value.
func (v SecurityMonitoringBatchMigrationResourceLogCoverageScope) Ptr() *SecurityMonitoringBatchMigrationResourceLogCoverageScope {
	return &v
}
