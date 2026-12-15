// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// TimelineCellType The type of the timeline event. `COMMENT` cells carry a comment message, `CASE_CREATED` the work item's initial fields, `CASE_LIFECYCLE` a status change, `ATTRIBUTE_UPDATE` and `CUSTOM_ATTRIBUTE_UPDATED` a field change. The other types have no typed content, so strictly typed clients receive their `cell_content` unparsed.
type TimelineCellType string

// List of TimelineCellType.
const (
	TIMELINECELLTYPE_COMMENT                           TimelineCellType = "COMMENT"
	TIMELINECELLTYPE_ATTRIBUTE_UPDATE                  TimelineCellType = "ATTRIBUTE_UPDATE"
	TIMELINECELLTYPE_CASE_LIFECYCLE                    TimelineCellType = "CASE_LIFECYCLE"
	TIMELINECELLTYPE_CASE_CREATED                      TimelineCellType = "CASE_CREATED"
	TIMELINECELLTYPE_INTEGRATION                       TimelineCellType = "INTEGRATION"
	TIMELINECELLTYPE_NOTEBOOK_ADDED                    TimelineCellType = "NOTEBOOK_ADDED"
	TIMELINECELLTYPE_AUTO_CLOSED                       TimelineCellType = "AUTO_CLOSED"
	TIMELINECELLTYPE_PROJECT_UPDATED                   TimelineCellType = "PROJECT_UPDATED"
	TIMELINECELLTYPE_EC_SIGNALS_DELETED                TimelineCellType = "EC_SIGNALS_DELETED"
	TIMELINECELLTYPE_CUSTOM                            TimelineCellType = "CUSTOM"
	TIMELINECELLTYPE_RECOMMENDATION_ERROR_TRACKING_FIX TimelineCellType = "RECOMMENDATION_ERROR_TRACKING_FIX"
	TIMELINECELLTYPE_CASE_LINK_AFFECTED                TimelineCellType = "CASE_LINK_AFFECTED"
	TIMELINECELLTYPE_CASE_MERGED                       TimelineCellType = "CASE_MERGED"
	TIMELINECELLTYPE_CUSTOM_ATTRIBUTE_UPDATED          TimelineCellType = "CUSTOM_ATTRIBUTE_UPDATED"
	TIMELINECELLTYPE_ATTACHMENT                        TimelineCellType = "ATTACHMENT"
	TIMELINECELLTYPE_REVIEW_DECISIONS_REQUESTED        TimelineCellType = "REVIEW_DECISIONS_REQUESTED"
	TIMELINECELLTYPE_REVIEW_DECISION_RESOLVED          TimelineCellType = "REVIEW_DECISION_RESOLVED"
	TIMELINECELLTYPE_REVIEW_DELETED                    TimelineCellType = "REVIEW_DELETED"
	TIMELINECELLTYPE_REVIEW_UPDATED                    TimelineCellType = "REVIEW_UPDATED"
	TIMELINECELLTYPE_AGENT_SESSION_STARTED             TimelineCellType = "AGENT_SESSION_STARTED"
)

var allowedTimelineCellTypeEnumValues = []TimelineCellType{
	TIMELINECELLTYPE_COMMENT,
	TIMELINECELLTYPE_ATTRIBUTE_UPDATE,
	TIMELINECELLTYPE_CASE_LIFECYCLE,
	TIMELINECELLTYPE_CASE_CREATED,
	TIMELINECELLTYPE_INTEGRATION,
	TIMELINECELLTYPE_NOTEBOOK_ADDED,
	TIMELINECELLTYPE_AUTO_CLOSED,
	TIMELINECELLTYPE_PROJECT_UPDATED,
	TIMELINECELLTYPE_EC_SIGNALS_DELETED,
	TIMELINECELLTYPE_CUSTOM,
	TIMELINECELLTYPE_RECOMMENDATION_ERROR_TRACKING_FIX,
	TIMELINECELLTYPE_CASE_LINK_AFFECTED,
	TIMELINECELLTYPE_CASE_MERGED,
	TIMELINECELLTYPE_CUSTOM_ATTRIBUTE_UPDATED,
	TIMELINECELLTYPE_ATTACHMENT,
	TIMELINECELLTYPE_REVIEW_DECISIONS_REQUESTED,
	TIMELINECELLTYPE_REVIEW_DECISION_RESOLVED,
	TIMELINECELLTYPE_REVIEW_DELETED,
	TIMELINECELLTYPE_REVIEW_UPDATED,
	TIMELINECELLTYPE_AGENT_SESSION_STARTED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TimelineCellType) GetAllowedValues() []TimelineCellType {
	return allowedTimelineCellTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TimelineCellType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TimelineCellType(value)
	return nil
}

// NewTimelineCellTypeFromValue returns a pointer to a valid TimelineCellType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTimelineCellTypeFromValue(v string) (*TimelineCellType, error) {
	ev := TimelineCellType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TimelineCellType: valid values are %v", v, allowedTimelineCellTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TimelineCellType) IsValid() bool {
	for _, existing := range allowedTimelineCellTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TimelineCellType value.
func (v TimelineCellType) Ptr() *TimelineCellType {
	return &v
}
