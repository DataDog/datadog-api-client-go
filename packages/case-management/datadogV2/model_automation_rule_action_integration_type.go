// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AutomationRuleActionIntegrationType Target third-party integration type for a `ROUTE_TO_INTEGRATION` action. Derived server-side from the referenced integration template.
type AutomationRuleActionIntegrationType string

// List of AutomationRuleActionIntegrationType.
const (
	AUTOMATIONRULEACTIONINTEGRATIONTYPE_JIRA       AutomationRuleActionIntegrationType = "JIRA"
	AUTOMATIONRULEACTIONINTEGRATIONTYPE_SERVICENOW AutomationRuleActionIntegrationType = "SERVICENOW"
	AUTOMATIONRULEACTIONINTEGRATIONTYPE_LINEAR     AutomationRuleActionIntegrationType = "LINEAR"
)

var allowedAutomationRuleActionIntegrationTypeEnumValues = []AutomationRuleActionIntegrationType{
	AUTOMATIONRULEACTIONINTEGRATIONTYPE_JIRA,
	AUTOMATIONRULEACTIONINTEGRATIONTYPE_SERVICENOW,
	AUTOMATIONRULEACTIONINTEGRATIONTYPE_LINEAR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AutomationRuleActionIntegrationType) GetAllowedValues() []AutomationRuleActionIntegrationType {
	return allowedAutomationRuleActionIntegrationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AutomationRuleActionIntegrationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AutomationRuleActionIntegrationType(value)
	return nil
}

// NewAutomationRuleActionIntegrationTypeFromValue returns a pointer to a valid AutomationRuleActionIntegrationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAutomationRuleActionIntegrationTypeFromValue(v string) (*AutomationRuleActionIntegrationType, error) {
	ev := AutomationRuleActionIntegrationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AutomationRuleActionIntegrationType: valid values are %v", v, allowedAutomationRuleActionIntegrationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AutomationRuleActionIntegrationType) IsValid() bool {
	for _, existing := range allowedAutomationRuleActionIntegrationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AutomationRuleActionIntegrationType value.
func (v AutomationRuleActionIntegrationType) Ptr() *AutomationRuleActionIntegrationType {
	return &v
}
