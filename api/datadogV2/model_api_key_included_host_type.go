// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// APIKeyIncludedHostType Hosts resource type.
type APIKeyIncludedHostType string

// List of APIKeyIncludedHostType.
const (
	APIKEYINCLUDEDHOSTTYPE_HOSTS APIKeyIncludedHostType = "hosts"
)

var allowedAPIKeyIncludedHostTypeEnumValues = []APIKeyIncludedHostType{
	APIKEYINCLUDEDHOSTTYPE_HOSTS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *APIKeyIncludedHostType) GetAllowedValues() []APIKeyIncludedHostType {
	return allowedAPIKeyIncludedHostTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *APIKeyIncludedHostType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = APIKeyIncludedHostType(value)
	return nil
}

// NewAPIKeyIncludedHostTypeFromValue returns a pointer to a valid APIKeyIncludedHostType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAPIKeyIncludedHostTypeFromValue(v string) (*APIKeyIncludedHostType, error) {
	ev := APIKeyIncludedHostType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for APIKeyIncludedHostType: valid values are %v", v, allowedAPIKeyIncludedHostTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v APIKeyIncludedHostType) IsValid() bool {
	for _, existing := range allowedAPIKeyIncludedHostTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to APIKeyIncludedHostType value.
func (v APIKeyIncludedHostType) Ptr() *APIKeyIncludedHostType {
	return &v
}
