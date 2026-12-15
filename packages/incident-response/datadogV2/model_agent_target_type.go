// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AgentTargetType Indicates that the resource is an `agent` target. This feature is in preview and is subject to change. Contact [Datadog Support](https://docs.datadoghq.com/help/) for access.
type AgentTargetType string

// List of AgentTargetType.
const (
	AGENTTARGETTYPE_AGENT AgentTargetType = "agent"
)

var allowedAgentTargetTypeEnumValues = []AgentTargetType{
	AGENTTARGETTYPE_AGENT,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AgentTargetType) GetAllowedValues() []AgentTargetType {
	return allowedAgentTargetTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AgentTargetType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AgentTargetType(value)
	return nil
}

// NewAgentTargetTypeFromValue returns a pointer to a valid AgentTargetType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAgentTargetTypeFromValue(v string) (*AgentTargetType, error) {
	ev := AgentTargetType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AgentTargetType: valid values are %v", v, allowedAgentTargetTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AgentTargetType) IsValid() bool {
	for _, existing := range allowedAgentTargetTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AgentTargetType value.
func (v AgentTargetType) Ptr() *AgentTargetType {
	return &v
}
