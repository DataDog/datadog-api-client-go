// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CommitmentsAzureSPStatus Status of an Azure Savings Plan.
type CommitmentsAzureSPStatus string

// List of CommitmentsAzureSPStatus.
const (
	COMMITMENTSAZURESPSTATUS_ACTIVE  CommitmentsAzureSPStatus = "active"
	COMMITMENTSAZURESPSTATUS_EXPIRED CommitmentsAzureSPStatus = "expired"
)

var allowedCommitmentsAzureSPStatusEnumValues = []CommitmentsAzureSPStatus{
	COMMITMENTSAZURESPSTATUS_ACTIVE,
	COMMITMENTSAZURESPSTATUS_EXPIRED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CommitmentsAzureSPStatus) GetAllowedValues() []CommitmentsAzureSPStatus {
	return allowedCommitmentsAzureSPStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CommitmentsAzureSPStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CommitmentsAzureSPStatus(value)
	return nil
}

// NewCommitmentsAzureSPStatusFromValue returns a pointer to a valid CommitmentsAzureSPStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCommitmentsAzureSPStatusFromValue(v string) (*CommitmentsAzureSPStatus, error) {
	ev := CommitmentsAzureSPStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CommitmentsAzureSPStatus: valid values are %v", v, allowedCommitmentsAzureSPStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CommitmentsAzureSPStatus) IsValid() bool {
	for _, existing := range allowedCommitmentsAzureSPStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CommitmentsAzureSPStatus value.
func (v CommitmentsAzureSPStatus) Ptr() *CommitmentsAzureSPStatus {
	return &v
}
