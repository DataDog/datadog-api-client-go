// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ContainerViewEnum Container View Enum.
type ContainerViewEnum string

// List of ContainerViewEnum.
const (
	CONTAINERVIEWENUM_PROCESS   ContainerViewEnum = "process"
	CONTAINERVIEWENUM_CONTAINER ContainerViewEnum = "container"
)

var allowedContainerViewEnumEnumValues = []ContainerViewEnum{
	CONTAINERVIEWENUM_PROCESS,
	CONTAINERVIEWENUM_CONTAINER,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ContainerViewEnum) GetAllowedValues() []ContainerViewEnum {
	return allowedContainerViewEnumEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ContainerViewEnum) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ContainerViewEnum(value)
	return nil
}

// NewContainerViewEnumFromValue returns a pointer to a valid ContainerViewEnum
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewContainerViewEnumFromValue(v string) (*ContainerViewEnum, error) {
	ev := ContainerViewEnum(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ContainerViewEnum: valid values are %v", v, allowedContainerViewEnumEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ContainerViewEnum) IsValid() bool {
	for _, existing := range allowedContainerViewEnumEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ContainerViewEnum value.
func (v ContainerViewEnum) Ptr() *ContainerViewEnum {
	return &v
}
