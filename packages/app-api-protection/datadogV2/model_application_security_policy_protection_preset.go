// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ApplicationSecurityPolicyProtectionPreset A protection preset, which makes a predefined set of Datadog-managed WAF rules blocking.
type ApplicationSecurityPolicyProtectionPreset string

// List of ApplicationSecurityPolicyProtectionPreset.
const (
	APPLICATIONSECURITYPOLICYPROTECTIONPRESET_ATTACK_TOOLS       ApplicationSecurityPolicyProtectionPreset = "attack-tools"
	APPLICATIONSECURITYPOLICYPROTECTIONPRESET_RASP               ApplicationSecurityPolicyProtectionPreset = "rasp"
	APPLICATIONSECURITYPOLICYPROTECTIONPRESET_ALL_CONFIDENCE_ONE ApplicationSecurityPolicyProtectionPreset = "all-confidence-one"
)

var allowedApplicationSecurityPolicyProtectionPresetEnumValues = []ApplicationSecurityPolicyProtectionPreset{
	APPLICATIONSECURITYPOLICYPROTECTIONPRESET_ATTACK_TOOLS,
	APPLICATIONSECURITYPOLICYPROTECTIONPRESET_RASP,
	APPLICATIONSECURITYPOLICYPROTECTIONPRESET_ALL_CONFIDENCE_ONE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ApplicationSecurityPolicyProtectionPreset) GetAllowedValues() []ApplicationSecurityPolicyProtectionPreset {
	return allowedApplicationSecurityPolicyProtectionPresetEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ApplicationSecurityPolicyProtectionPreset) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ApplicationSecurityPolicyProtectionPreset(value)
	return nil
}

// NewApplicationSecurityPolicyProtectionPresetFromValue returns a pointer to a valid ApplicationSecurityPolicyProtectionPreset
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewApplicationSecurityPolicyProtectionPresetFromValue(v string) (*ApplicationSecurityPolicyProtectionPreset, error) {
	ev := ApplicationSecurityPolicyProtectionPreset(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ApplicationSecurityPolicyProtectionPreset: valid values are %v", v, allowedApplicationSecurityPolicyProtectionPresetEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ApplicationSecurityPolicyProtectionPreset) IsValid() bool {
	for _, existing := range allowedApplicationSecurityPolicyProtectionPresetEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ApplicationSecurityPolicyProtectionPreset value.
func (v ApplicationSecurityPolicyProtectionPreset) Ptr() *ApplicationSecurityPolicyProtectionPreset {
	return &v
}
