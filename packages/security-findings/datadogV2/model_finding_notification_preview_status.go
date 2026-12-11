// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// FindingNotificationPreviewStatus The notification status for the given finding type. `success` means a matching finding was found and the test notification was queued. `default` means no matching finding was found and a placeholder test notification was queued instead. `error` means the test notification couldn't be built or queued. A queued notification can still fail to reach its target later; the response doesn't report it.
type FindingNotificationPreviewStatus string

// List of FindingNotificationPreviewStatus.
const (
	FINDINGNOTIFICATIONPREVIEWSTATUS_SUCCESS FindingNotificationPreviewStatus = "success"
	FINDINGNOTIFICATIONPREVIEWSTATUS_DEFAULT FindingNotificationPreviewStatus = "default"
	FINDINGNOTIFICATIONPREVIEWSTATUS_ERROR   FindingNotificationPreviewStatus = "error"
)

var allowedFindingNotificationPreviewStatusEnumValues = []FindingNotificationPreviewStatus{
	FINDINGNOTIFICATIONPREVIEWSTATUS_SUCCESS,
	FINDINGNOTIFICATIONPREVIEWSTATUS_DEFAULT,
	FINDINGNOTIFICATIONPREVIEWSTATUS_ERROR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FindingNotificationPreviewStatus) GetAllowedValues() []FindingNotificationPreviewStatus {
	return allowedFindingNotificationPreviewStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FindingNotificationPreviewStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FindingNotificationPreviewStatus(value)
	return nil
}

// NewFindingNotificationPreviewStatusFromValue returns a pointer to a valid FindingNotificationPreviewStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFindingNotificationPreviewStatusFromValue(v string) (*FindingNotificationPreviewStatus, error) {
	ev := FindingNotificationPreviewStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FindingNotificationPreviewStatus: valid values are %v", v, allowedFindingNotificationPreviewStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FindingNotificationPreviewStatus) IsValid() bool {
	for _, existing := range allowedFindingNotificationPreviewStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FindingNotificationPreviewStatus value.
func (v FindingNotificationPreviewStatus) Ptr() *FindingNotificationPreviewStatus {
	return &v
}
