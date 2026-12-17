// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConfigurationPolicyViolationGroupBy How violations are grouped. `user_id` returns one group per user listing their teams; `team_id` returns one group per team listing its users.
type ConfigurationPolicyViolationGroupBy string

// List of ConfigurationPolicyViolationGroupBy.
const (
	CONFIGURATIONPOLICYVIOLATIONGROUPBY_USER_ID ConfigurationPolicyViolationGroupBy = "user_id"
	CONFIGURATIONPOLICYVIOLATIONGROUPBY_TEAM_ID ConfigurationPolicyViolationGroupBy = "team_id"
)

var allowedConfigurationPolicyViolationGroupByEnumValues = []ConfigurationPolicyViolationGroupBy{
	CONFIGURATIONPOLICYVIOLATIONGROUPBY_USER_ID,
	CONFIGURATIONPOLICYVIOLATIONGROUPBY_TEAM_ID,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ConfigurationPolicyViolationGroupBy) GetAllowedValues() []ConfigurationPolicyViolationGroupBy {
	return allowedConfigurationPolicyViolationGroupByEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ConfigurationPolicyViolationGroupBy) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ConfigurationPolicyViolationGroupBy(value)
	return nil
}

// NewConfigurationPolicyViolationGroupByFromValue returns a pointer to a valid ConfigurationPolicyViolationGroupBy
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewConfigurationPolicyViolationGroupByFromValue(v string) (*ConfigurationPolicyViolationGroupBy, error) {
	ev := ConfigurationPolicyViolationGroupBy(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ConfigurationPolicyViolationGroupBy: valid values are %v", v, allowedConfigurationPolicyViolationGroupByEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ConfigurationPolicyViolationGroupBy) IsValid() bool {
	for _, existing := range allowedConfigurationPolicyViolationGroupByEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ConfigurationPolicyViolationGroupBy value.
func (v ConfigurationPolicyViolationGroupBy) Ptr() *ConfigurationPolicyViolationGroupBy {
	return &v
}
