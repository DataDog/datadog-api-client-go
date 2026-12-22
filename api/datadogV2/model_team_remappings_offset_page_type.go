// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TeamRemappingsOffsetPageType Offset-limit pagination mode.
type TeamRemappingsOffsetPageType string

// List of TeamRemappingsOffsetPageType.
const (
	TEAMREMAPPINGSOFFSETPAGETYPE_OFFSET_LIMIT TeamRemappingsOffsetPageType = "offset_limit"
)

var allowedTeamRemappingsOffsetPageTypeEnumValues = []TeamRemappingsOffsetPageType{
	TEAMREMAPPINGSOFFSETPAGETYPE_OFFSET_LIMIT,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TeamRemappingsOffsetPageType) GetAllowedValues() []TeamRemappingsOffsetPageType {
	return allowedTeamRemappingsOffsetPageTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TeamRemappingsOffsetPageType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TeamRemappingsOffsetPageType(value)
	return nil
}

// NewTeamRemappingsOffsetPageTypeFromValue returns a pointer to a valid TeamRemappingsOffsetPageType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTeamRemappingsOffsetPageTypeFromValue(v string) (*TeamRemappingsOffsetPageType, error) {
	ev := TeamRemappingsOffsetPageType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TeamRemappingsOffsetPageType: valid values are %v", v, allowedTeamRemappingsOffsetPageTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TeamRemappingsOffsetPageType) IsValid() bool {
	for _, existing := range allowedTeamRemappingsOffsetPageTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TeamRemappingsOffsetPageType value.
func (v TeamRemappingsOffsetPageType) Ptr() *TeamRemappingsOffsetPageType {
	return &v
}
