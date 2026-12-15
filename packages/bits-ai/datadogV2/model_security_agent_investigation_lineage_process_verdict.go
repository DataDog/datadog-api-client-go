// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityAgentInvestigationLineageProcessVerdict Verdict on the process. Absent when the process has none.
type SecurityAgentInvestigationLineageProcessVerdict string

// List of SecurityAgentInvestigationLineageProcessVerdict.
const (
	SECURITYAGENTINVESTIGATIONLINEAGEPROCESSVERDICT_BENIGN         SecurityAgentInvestigationLineageProcessVerdict = "benign"
	SECURITYAGENTINVESTIGATIONLINEAGEPROCESSVERDICT_SUSPICIOUS     SecurityAgentInvestigationLineageProcessVerdict = "suspicious"
	SECURITYAGENTINVESTIGATIONLINEAGEPROCESSVERDICT_UNINVESTIGATED SecurityAgentInvestigationLineageProcessVerdict = "uninvestigated"
)

var allowedSecurityAgentInvestigationLineageProcessVerdictEnumValues = []SecurityAgentInvestigationLineageProcessVerdict{
	SECURITYAGENTINVESTIGATIONLINEAGEPROCESSVERDICT_BENIGN,
	SECURITYAGENTINVESTIGATIONLINEAGEPROCESSVERDICT_SUSPICIOUS,
	SECURITYAGENTINVESTIGATIONLINEAGEPROCESSVERDICT_UNINVESTIGATED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentInvestigationLineageProcessVerdict) GetAllowedValues() []SecurityAgentInvestigationLineageProcessVerdict {
	return allowedSecurityAgentInvestigationLineageProcessVerdictEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentInvestigationLineageProcessVerdict) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentInvestigationLineageProcessVerdict(value)
	return nil
}

// NewSecurityAgentInvestigationLineageProcessVerdictFromValue returns a pointer to a valid SecurityAgentInvestigationLineageProcessVerdict
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentInvestigationLineageProcessVerdictFromValue(v string) (*SecurityAgentInvestigationLineageProcessVerdict, error) {
	ev := SecurityAgentInvestigationLineageProcessVerdict(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentInvestigationLineageProcessVerdict: valid values are %v", v, allowedSecurityAgentInvestigationLineageProcessVerdictEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentInvestigationLineageProcessVerdict) IsValid() bool {
	for _, existing := range allowedSecurityAgentInvestigationLineageProcessVerdictEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentInvestigationLineageProcessVerdict value.
func (v SecurityAgentInvestigationLineageProcessVerdict) Ptr() *SecurityAgentInvestigationLineageProcessVerdict {
	return &v
}
