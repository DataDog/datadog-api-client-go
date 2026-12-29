// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CommitmentsProductScope Whether an Azure request covers a single product or all products.
type CommitmentsProductScope string

// List of CommitmentsProductScope.
const (
	COMMITMENTSPRODUCTSCOPE_SINGLE CommitmentsProductScope = "single"
	COMMITMENTSPRODUCTSCOPE_ALL    CommitmentsProductScope = "all"
)

var allowedCommitmentsProductScopeEnumValues = []CommitmentsProductScope{
	COMMITMENTSPRODUCTSCOPE_SINGLE,
	COMMITMENTSPRODUCTSCOPE_ALL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CommitmentsProductScope) GetAllowedValues() []CommitmentsProductScope {
	return allowedCommitmentsProductScopeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CommitmentsProductScope) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CommitmentsProductScope(value)
	return nil
}

// NewCommitmentsProductScopeFromValue returns a pointer to a valid CommitmentsProductScope
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCommitmentsProductScopeFromValue(v string) (*CommitmentsProductScope, error) {
	ev := CommitmentsProductScope(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CommitmentsProductScope: valid values are %v", v, allowedCommitmentsProductScopeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CommitmentsProductScope) IsValid() bool {
	for _, existing := range allowedCommitmentsProductScopeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CommitmentsProductScope value.
func (v CommitmentsProductScope) Ptr() *CommitmentsProductScope {
	return &v
}
