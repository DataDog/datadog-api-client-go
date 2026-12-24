// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IssueStreamDataSource Data source for Error Tracking issue stream queries.
type IssueStreamDataSource string

// List of IssueStreamDataSource.
const (
	ISSUESTREAMDATASOURCE_APM_ISSUE_STREAM  IssueStreamDataSource = "apm_issue_stream"
	ISSUESTREAMDATASOURCE_RUM_ISSUE_STREAM  IssueStreamDataSource = "rum_issue_stream"
	ISSUESTREAMDATASOURCE_LOGS_ISSUE_STREAM IssueStreamDataSource = "logs_issue_stream"
	ISSUESTREAMDATASOURCE_ISSUE_STREAM      IssueStreamDataSource = "issue_stream"
)

var allowedIssueStreamDataSourceEnumValues = []IssueStreamDataSource{
	ISSUESTREAMDATASOURCE_APM_ISSUE_STREAM,
	ISSUESTREAMDATASOURCE_RUM_ISSUE_STREAM,
	ISSUESTREAMDATASOURCE_LOGS_ISSUE_STREAM,
	ISSUESTREAMDATASOURCE_ISSUE_STREAM,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IssueStreamDataSource) GetAllowedValues() []IssueStreamDataSource {
	return allowedIssueStreamDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IssueStreamDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IssueStreamDataSource(value)
	return nil
}

// NewIssueStreamDataSourceFromValue returns a pointer to a valid IssueStreamDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIssueStreamDataSourceFromValue(v string) (*IssueStreamDataSource, error) {
	ev := IssueStreamDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IssueStreamDataSource: valid values are %v", v, allowedIssueStreamDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IssueStreamDataSource) IsValid() bool {
	for _, existing := range allowedIssueStreamDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IssueStreamDataSource value.
func (v IssueStreamDataSource) Ptr() *IssueStreamDataSource {
	return &v
}
