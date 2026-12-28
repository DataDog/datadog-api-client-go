// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LogsPatternsQueryStatus Execution status of the query. While it is `running`, poll the query to get more
// complete results.
type LogsPatternsQueryStatus string

// List of LogsPatternsQueryStatus.
const (
	LOGSPATTERNSQUERYSTATUS_RUNNING   LogsPatternsQueryStatus = "running"
	LOGSPATTERNSQUERYSTATUS_DONE      LogsPatternsQueryStatus = "done"
	LOGSPATTERNSQUERYSTATUS_CANCELLED LogsPatternsQueryStatus = "cancelled"
)

var allowedLogsPatternsQueryStatusEnumValues = []LogsPatternsQueryStatus{
	LOGSPATTERNSQUERYSTATUS_RUNNING,
	LOGSPATTERNSQUERYSTATUS_DONE,
	LOGSPATTERNSQUERYSTATUS_CANCELLED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *LogsPatternsQueryStatus) GetAllowedValues() []LogsPatternsQueryStatus {
	return allowedLogsPatternsQueryStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *LogsPatternsQueryStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = LogsPatternsQueryStatus(value)
	return nil
}

// NewLogsPatternsQueryStatusFromValue returns a pointer to a valid LogsPatternsQueryStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewLogsPatternsQueryStatusFromValue(v string) (*LogsPatternsQueryStatus, error) {
	ev := LogsPatternsQueryStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for LogsPatternsQueryStatus: valid values are %v", v, allowedLogsPatternsQueryStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v LogsPatternsQueryStatus) IsValid() bool {
	for _, existing := range allowedLogsPatternsQueryStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to LogsPatternsQueryStatus value.
func (v LogsPatternsQueryStatus) Ptr() *LogsPatternsQueryStatus {
	return &v
}
