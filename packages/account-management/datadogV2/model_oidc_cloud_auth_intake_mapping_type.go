// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OIDCCloudAuthIntakeMappingType Resource type for a Custom OIDC intake mapping.
type OIDCCloudAuthIntakeMappingType string

// List of OIDCCloudAuthIntakeMappingType.
const (
	OIDCCLOUDAUTHINTAKEMAPPINGTYPE_CUSTOM_OIDC_INTAKE_MAPPING OIDCCloudAuthIntakeMappingType = "custom_oidc_intake_mapping"
)

var allowedOIDCCloudAuthIntakeMappingTypeEnumValues = []OIDCCloudAuthIntakeMappingType{
	OIDCCLOUDAUTHINTAKEMAPPINGTYPE_CUSTOM_OIDC_INTAKE_MAPPING,
}

// GetAllowedValues reeturns the list of possible values.
func (v *OIDCCloudAuthIntakeMappingType) GetAllowedValues() []OIDCCloudAuthIntakeMappingType {
	return allowedOIDCCloudAuthIntakeMappingTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *OIDCCloudAuthIntakeMappingType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = OIDCCloudAuthIntakeMappingType(value)
	return nil
}

// NewOIDCCloudAuthIntakeMappingTypeFromValue returns a pointer to a valid OIDCCloudAuthIntakeMappingType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewOIDCCloudAuthIntakeMappingTypeFromValue(v string) (*OIDCCloudAuthIntakeMappingType, error) {
	ev := OIDCCloudAuthIntakeMappingType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for OIDCCloudAuthIntakeMappingType: valid values are %v", v, allowedOIDCCloudAuthIntakeMappingTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v OIDCCloudAuthIntakeMappingType) IsValid() bool {
	for _, existing := range allowedOIDCCloudAuthIntakeMappingTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to OIDCCloudAuthIntakeMappingType value.
func (v OIDCCloudAuthIntakeMappingType) Ptr() *OIDCCloudAuthIntakeMappingType {
	return &v
}
