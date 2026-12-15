// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMSdkConfigDynamicOptionSerializedType The type identifier for a dynamic option. Always `dynamic`.
type RUMSdkConfigDynamicOptionSerializedType string

// List of RUMSdkConfigDynamicOptionSerializedType.
const (
	RUMSDKCONFIGDYNAMICOPTIONSERIALIZEDTYPE_DYNAMIC RUMSdkConfigDynamicOptionSerializedType = "dynamic"
)

var allowedRUMSdkConfigDynamicOptionSerializedTypeEnumValues = []RUMSdkConfigDynamicOptionSerializedType{
	RUMSDKCONFIGDYNAMICOPTIONSERIALIZEDTYPE_DYNAMIC,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMSdkConfigDynamicOptionSerializedType) GetAllowedValues() []RUMSdkConfigDynamicOptionSerializedType {
	return allowedRUMSdkConfigDynamicOptionSerializedTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMSdkConfigDynamicOptionSerializedType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMSdkConfigDynamicOptionSerializedType(value)
	return nil
}

// NewRUMSdkConfigDynamicOptionSerializedTypeFromValue returns a pointer to a valid RUMSdkConfigDynamicOptionSerializedType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMSdkConfigDynamicOptionSerializedTypeFromValue(v string) (*RUMSdkConfigDynamicOptionSerializedType, error) {
	ev := RUMSdkConfigDynamicOptionSerializedType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMSdkConfigDynamicOptionSerializedType: valid values are %v", v, allowedRUMSdkConfigDynamicOptionSerializedTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMSdkConfigDynamicOptionSerializedType) IsValid() bool {
	for _, existing := range allowedRUMSdkConfigDynamicOptionSerializedTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMSdkConfigDynamicOptionSerializedType value.
func (v RUMSdkConfigDynamicOptionSerializedType) Ptr() *RUMSdkConfigDynamicOptionSerializedType {
	return &v
}
