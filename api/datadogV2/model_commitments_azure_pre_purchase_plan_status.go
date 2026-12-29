// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CommitmentsAzurePrePurchasePlanStatus Status of an Azure pre-purchase plan. `null` when the expiration date is unknown.
type CommitmentsAzurePrePurchasePlanStatus string

// List of CommitmentsAzurePrePurchasePlanStatus.
const (
	COMMITMENTSAZUREPREPURCHASEPLANSTATUS_ACTIVE  CommitmentsAzurePrePurchasePlanStatus = "active"
	COMMITMENTSAZUREPREPURCHASEPLANSTATUS_EXPIRED CommitmentsAzurePrePurchasePlanStatus = "expired"
)

var allowedCommitmentsAzurePrePurchasePlanStatusEnumValues = []CommitmentsAzurePrePurchasePlanStatus{
	COMMITMENTSAZUREPREPURCHASEPLANSTATUS_ACTIVE,
	COMMITMENTSAZUREPREPURCHASEPLANSTATUS_EXPIRED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CommitmentsAzurePrePurchasePlanStatus) GetAllowedValues() []CommitmentsAzurePrePurchasePlanStatus {
	return allowedCommitmentsAzurePrePurchasePlanStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CommitmentsAzurePrePurchasePlanStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CommitmentsAzurePrePurchasePlanStatus(value)
	return nil
}

// NewCommitmentsAzurePrePurchasePlanStatusFromValue returns a pointer to a valid CommitmentsAzurePrePurchasePlanStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCommitmentsAzurePrePurchasePlanStatusFromValue(v string) (*CommitmentsAzurePrePurchasePlanStatus, error) {
	ev := CommitmentsAzurePrePurchasePlanStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CommitmentsAzurePrePurchasePlanStatus: valid values are %v", v, allowedCommitmentsAzurePrePurchasePlanStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CommitmentsAzurePrePurchasePlanStatus) IsValid() bool {
	for _, existing := range allowedCommitmentsAzurePrePurchasePlanStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CommitmentsAzurePrePurchasePlanStatus value.
func (v CommitmentsAzurePrePurchasePlanStatus) Ptr() *CommitmentsAzurePrePurchasePlanStatus {
	return &v
}

// NullableCommitmentsAzurePrePurchasePlanStatus handles when a null is used for CommitmentsAzurePrePurchasePlanStatus.
type NullableCommitmentsAzurePrePurchasePlanStatus struct {
	value *CommitmentsAzurePrePurchasePlanStatus
	isSet bool
}

// Get returns the associated value.
func (v NullableCommitmentsAzurePrePurchasePlanStatus) Get() *CommitmentsAzurePrePurchasePlanStatus {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableCommitmentsAzurePrePurchasePlanStatus) Set(val *CommitmentsAzurePrePurchasePlanStatus) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableCommitmentsAzurePrePurchasePlanStatus) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag.
func (v *NullableCommitmentsAzurePrePurchasePlanStatus) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableCommitmentsAzurePrePurchasePlanStatus initializes the struct as if Set has been called.
func NewNullableCommitmentsAzurePrePurchasePlanStatus(val *CommitmentsAzurePrePurchasePlanStatus) *NullableCommitmentsAzurePrePurchasePlanStatus {
	return &NullableCommitmentsAzurePrePurchasePlanStatus{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableCommitmentsAzurePrePurchasePlanStatus) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableCommitmentsAzurePrePurchasePlanStatus) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return datadog.Unmarshal(src, &v.value)
}
