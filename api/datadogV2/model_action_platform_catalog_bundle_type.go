// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformCatalogBundleType Bundle resource type returned by the catalog API.
type ActionPlatformCatalogBundleType string

// List of ActionPlatformCatalogBundleType.
const (
	ACTIONPLATFORMCATALOGBUNDLETYPE_ACTION_BUNDLE ActionPlatformCatalogBundleType = "action_bundle"
)

var allowedActionPlatformCatalogBundleTypeEnumValues = []ActionPlatformCatalogBundleType{
	ACTIONPLATFORMCATALOGBUNDLETYPE_ACTION_BUNDLE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ActionPlatformCatalogBundleType) GetAllowedValues() []ActionPlatformCatalogBundleType {
	return allowedActionPlatformCatalogBundleTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ActionPlatformCatalogBundleType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ActionPlatformCatalogBundleType(value)
	return nil
}

// NewActionPlatformCatalogBundleTypeFromValue returns a pointer to a valid ActionPlatformCatalogBundleType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewActionPlatformCatalogBundleTypeFromValue(v string) (*ActionPlatformCatalogBundleType, error) {
	ev := ActionPlatformCatalogBundleType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ActionPlatformCatalogBundleType: valid values are %v", v, allowedActionPlatformCatalogBundleTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ActionPlatformCatalogBundleType) IsValid() bool {
	for _, existing := range allowedActionPlatformCatalogBundleTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ActionPlatformCatalogBundleType value.
func (v ActionPlatformCatalogBundleType) Ptr() *ActionPlatformCatalogBundleType {
	return &v
}
