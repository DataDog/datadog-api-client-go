// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// FindingNotificationPreviewResponseType The type of the notification preview response.
type FindingNotificationPreviewResponseType string

// List of FindingNotificationPreviewResponseType.
const (
	FINDINGNOTIFICATIONPREVIEWRESPONSETYPE_NOTIFICATION_PREVIEW_RESPONSE FindingNotificationPreviewResponseType = "notification_preview_response"
)

var allowedFindingNotificationPreviewResponseTypeEnumValues = []FindingNotificationPreviewResponseType{
	FINDINGNOTIFICATIONPREVIEWRESPONSETYPE_NOTIFICATION_PREVIEW_RESPONSE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FindingNotificationPreviewResponseType) GetAllowedValues() []FindingNotificationPreviewResponseType {
	return allowedFindingNotificationPreviewResponseTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FindingNotificationPreviewResponseType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FindingNotificationPreviewResponseType(value)
	return nil
}

// NewFindingNotificationPreviewResponseTypeFromValue returns a pointer to a valid FindingNotificationPreviewResponseType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFindingNotificationPreviewResponseTypeFromValue(v string) (*FindingNotificationPreviewResponseType, error) {
	ev := FindingNotificationPreviewResponseType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FindingNotificationPreviewResponseType: valid values are %v", v, allowedFindingNotificationPreviewResponseTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FindingNotificationPreviewResponseType) IsValid() bool {
	for _, existing := range allowedFindingNotificationPreviewResponseTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FindingNotificationPreviewResponseType value.
func (v FindingNotificationPreviewResponseType) Ptr() *FindingNotificationPreviewResponseType {
	return &v
}
