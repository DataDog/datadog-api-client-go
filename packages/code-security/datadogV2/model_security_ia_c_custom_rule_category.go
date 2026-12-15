// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleCategory The category of the misconfiguration that the rule detects.
// - `access_control`: Access to resources.
// - `availability`: Resilience and uptime of resources.
// - `backup`: Backups, snapshots, and versioning.
// - `best_practices`: General configuration practices.
// - `bill_of_materials`: Inventory of the components that the configuration declares.
// - `build_process`: Build and image instructions.
// - `encryption`: Encryption of data at rest and in transit.
// - `insecure_configurations`: Settings that weaken security.
// - `insecure_defaults`: Default values that weaken security.
// - `least_privilege`: Permissions broader than the resource needs.
// - `networking_and_firewall`: Network exposure and firewall rules.
// - `observability`: Logging, monitoring, and auditing.
// - `resource_management`: Resource limits and quotas.
// - `secret_management`: Secrets and credentials in the configuration.
// - `structure_and_semantics`: Syntax and structure of the configuration.
// - `supply_chain`: Origin and integrity of dependencies and images.
type SecurityIaCCustomRuleCategory string

// List of SecurityIaCCustomRuleCategory.
const (
	SECURITYIACCUSTOMRULECATEGORY_ACCESS_CONTROL          SecurityIaCCustomRuleCategory = "access_control"
	SECURITYIACCUSTOMRULECATEGORY_AVAILABILITY            SecurityIaCCustomRuleCategory = "availability"
	SECURITYIACCUSTOMRULECATEGORY_BACKUP                  SecurityIaCCustomRuleCategory = "backup"
	SECURITYIACCUSTOMRULECATEGORY_BEST_PRACTICES          SecurityIaCCustomRuleCategory = "best_practices"
	SECURITYIACCUSTOMRULECATEGORY_BILL_OF_MATERIALS       SecurityIaCCustomRuleCategory = "bill_of_materials"
	SECURITYIACCUSTOMRULECATEGORY_BUILD_PROCESS           SecurityIaCCustomRuleCategory = "build_process"
	SECURITYIACCUSTOMRULECATEGORY_ENCRYPTION              SecurityIaCCustomRuleCategory = "encryption"
	SECURITYIACCUSTOMRULECATEGORY_INSECURE_CONFIGURATIONS SecurityIaCCustomRuleCategory = "insecure_configurations"
	SECURITYIACCUSTOMRULECATEGORY_INSECURE_DEFAULTS       SecurityIaCCustomRuleCategory = "insecure_defaults"
	SECURITYIACCUSTOMRULECATEGORY_LEAST_PRIVILEGE         SecurityIaCCustomRuleCategory = "least_privilege"
	SECURITYIACCUSTOMRULECATEGORY_NETWORKING_AND_FIREWALL SecurityIaCCustomRuleCategory = "networking_and_firewall"
	SECURITYIACCUSTOMRULECATEGORY_OBSERVABILITY           SecurityIaCCustomRuleCategory = "observability"
	SECURITYIACCUSTOMRULECATEGORY_RESOURCE_MANAGEMENT     SecurityIaCCustomRuleCategory = "resource_management"
	SECURITYIACCUSTOMRULECATEGORY_SECRET_MANAGEMENT       SecurityIaCCustomRuleCategory = "secret_management"
	SECURITYIACCUSTOMRULECATEGORY_STRUCTURE_AND_SEMANTICS SecurityIaCCustomRuleCategory = "structure_and_semantics"
	SECURITYIACCUSTOMRULECATEGORY_SUPPLY_CHAIN            SecurityIaCCustomRuleCategory = "supply_chain"
)

var allowedSecurityIaCCustomRuleCategoryEnumValues = []SecurityIaCCustomRuleCategory{
	SECURITYIACCUSTOMRULECATEGORY_ACCESS_CONTROL,
	SECURITYIACCUSTOMRULECATEGORY_AVAILABILITY,
	SECURITYIACCUSTOMRULECATEGORY_BACKUP,
	SECURITYIACCUSTOMRULECATEGORY_BEST_PRACTICES,
	SECURITYIACCUSTOMRULECATEGORY_BILL_OF_MATERIALS,
	SECURITYIACCUSTOMRULECATEGORY_BUILD_PROCESS,
	SECURITYIACCUSTOMRULECATEGORY_ENCRYPTION,
	SECURITYIACCUSTOMRULECATEGORY_INSECURE_CONFIGURATIONS,
	SECURITYIACCUSTOMRULECATEGORY_INSECURE_DEFAULTS,
	SECURITYIACCUSTOMRULECATEGORY_LEAST_PRIVILEGE,
	SECURITYIACCUSTOMRULECATEGORY_NETWORKING_AND_FIREWALL,
	SECURITYIACCUSTOMRULECATEGORY_OBSERVABILITY,
	SECURITYIACCUSTOMRULECATEGORY_RESOURCE_MANAGEMENT,
	SECURITYIACCUSTOMRULECATEGORY_SECRET_MANAGEMENT,
	SECURITYIACCUSTOMRULECATEGORY_STRUCTURE_AND_SEMANTICS,
	SECURITYIACCUSTOMRULECATEGORY_SUPPLY_CHAIN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityIaCCustomRuleCategory) GetAllowedValues() []SecurityIaCCustomRuleCategory {
	return allowedSecurityIaCCustomRuleCategoryEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityIaCCustomRuleCategory) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityIaCCustomRuleCategory(value)
	return nil
}

// NewSecurityIaCCustomRuleCategoryFromValue returns a pointer to a valid SecurityIaCCustomRuleCategory
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityIaCCustomRuleCategoryFromValue(v string) (*SecurityIaCCustomRuleCategory, error) {
	ev := SecurityIaCCustomRuleCategory(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityIaCCustomRuleCategory: valid values are %v", v, allowedSecurityIaCCustomRuleCategoryEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityIaCCustomRuleCategory) IsValid() bool {
	for _, existing := range allowedSecurityIaCCustomRuleCategoryEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityIaCCustomRuleCategory value.
func (v SecurityIaCCustomRuleCategory) Ptr() *SecurityIaCCustomRuleCategory {
	return &v
}
