// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MutedIndicatorScope Where the indicator is muted: `global` for the Datadog known-good list, `org` for
// indicators muted by the organization, or `all` when both apply. To filter for `all`
// rows, query `scope:global AND scope:org`.
type MutedIndicatorScope string

// List of MutedIndicatorScope.
const (
	MUTEDINDICATORSCOPE_ALL    MutedIndicatorScope = "all"
	MUTEDINDICATORSCOPE_GLOBAL MutedIndicatorScope = "global"
	MUTEDINDICATORSCOPE_ORG    MutedIndicatorScope = "org"
)

var allowedMutedIndicatorScopeEnumValues = []MutedIndicatorScope{
	MUTEDINDICATORSCOPE_ALL,
	MUTEDINDICATORSCOPE_GLOBAL,
	MUTEDINDICATORSCOPE_ORG,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MutedIndicatorScope) GetAllowedValues() []MutedIndicatorScope {
	return allowedMutedIndicatorScopeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MutedIndicatorScope) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MutedIndicatorScope(value)
	return nil
}

// NewMutedIndicatorScopeFromValue returns a pointer to a valid MutedIndicatorScope
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMutedIndicatorScopeFromValue(v string) (*MutedIndicatorScope, error) {
	ev := MutedIndicatorScope(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MutedIndicatorScope: valid values are %v", v, allowedMutedIndicatorScopeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MutedIndicatorScope) IsValid() bool {
	for _, existing := range allowedMutedIndicatorScopeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MutedIndicatorScope value.
func (v MutedIndicatorScope) Ptr() *MutedIndicatorScope {
	return &v
}
