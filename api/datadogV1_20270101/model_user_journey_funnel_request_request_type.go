// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// UserJourneyFunnelRequestRequestType Request type discriminator.
type UserJourneyFunnelRequestRequestType string

// List of UserJourneyFunnelRequestRequestType.
const (
	USERJOURNEYFUNNELREQUESTREQUESTTYPE_USER_JOURNEY_FUNNEL UserJourneyFunnelRequestRequestType = "user_journey_funnel"
)

var allowedUserJourneyFunnelRequestRequestTypeEnumValues = []UserJourneyFunnelRequestRequestType{
	USERJOURNEYFUNNELREQUESTREQUESTTYPE_USER_JOURNEY_FUNNEL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *UserJourneyFunnelRequestRequestType) GetAllowedValues() []UserJourneyFunnelRequestRequestType {
	return allowedUserJourneyFunnelRequestRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *UserJourneyFunnelRequestRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = UserJourneyFunnelRequestRequestType(value)
	return nil
}

// NewUserJourneyFunnelRequestRequestTypeFromValue returns a pointer to a valid UserJourneyFunnelRequestRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewUserJourneyFunnelRequestRequestTypeFromValue(v string) (*UserJourneyFunnelRequestRequestType, error) {
	ev := UserJourneyFunnelRequestRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for UserJourneyFunnelRequestRequestType: valid values are %v", v, allowedUserJourneyFunnelRequestRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v UserJourneyFunnelRequestRequestType) IsValid() bool {
	for _, existing := range allowedUserJourneyFunnelRequestRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to UserJourneyFunnelRequestRequestType value.
func (v UserJourneyFunnelRequestRequestType) Ptr() *UserJourneyFunnelRequestRequestType {
	return &v
}
