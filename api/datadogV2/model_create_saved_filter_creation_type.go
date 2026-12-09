// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CreateSavedFilterCreationType How the saved filter was authored. RULES indicates rule-based authoring and LIST indicates list import. Omitted, null, and empty values default to RULES.
type CreateSavedFilterCreationType string

// List of CreateSavedFilterCreationType.
const (
	CREATESAVEDFILTERCREATIONTYPE_RULES   CreateSavedFilterCreationType = "RULES"
	CREATESAVEDFILTERCREATIONTYPE_LIST    CreateSavedFilterCreationType = "LIST"
	CREATESAVEDFILTERCREATIONTYPE_DEFAULT CreateSavedFilterCreationType = ""
)

var allowedCreateSavedFilterCreationTypeEnumValues = []CreateSavedFilterCreationType{
	CREATESAVEDFILTERCREATIONTYPE_RULES,
	CREATESAVEDFILTERCREATIONTYPE_LIST,
	CREATESAVEDFILTERCREATIONTYPE_DEFAULT,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CreateSavedFilterCreationType) GetAllowedValues() []CreateSavedFilterCreationType {
	return allowedCreateSavedFilterCreationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CreateSavedFilterCreationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CreateSavedFilterCreationType(value)
	return nil
}

// NewCreateSavedFilterCreationTypeFromValue returns a pointer to a valid CreateSavedFilterCreationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCreateSavedFilterCreationTypeFromValue(v string) (*CreateSavedFilterCreationType, error) {
	ev := CreateSavedFilterCreationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CreateSavedFilterCreationType: valid values are %v", v, allowedCreateSavedFilterCreationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CreateSavedFilterCreationType) IsValid() bool {
	for _, existing := range allowedCreateSavedFilterCreationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CreateSavedFilterCreationType value.
func (v CreateSavedFilterCreationType) Ptr() *CreateSavedFilterCreationType {
	return &v
}

// NullableCreateSavedFilterCreationType handles when a null is used for CreateSavedFilterCreationType.
type NullableCreateSavedFilterCreationType struct {
	value *CreateSavedFilterCreationType
	isSet bool
}

// Get returns the associated value.
func (v NullableCreateSavedFilterCreationType) Get() *CreateSavedFilterCreationType {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableCreateSavedFilterCreationType) Set(val *CreateSavedFilterCreationType) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableCreateSavedFilterCreationType) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag.
func (v *NullableCreateSavedFilterCreationType) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableCreateSavedFilterCreationType initializes the struct as if Set has been called.
func NewNullableCreateSavedFilterCreationType(val *CreateSavedFilterCreationType) *NullableCreateSavedFilterCreationType {
	return &NullableCreateSavedFilterCreationType{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableCreateSavedFilterCreationType) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableCreateSavedFilterCreationType) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return datadog.Unmarshal(src, &v.value)
}
