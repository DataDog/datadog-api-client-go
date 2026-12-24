// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// BasicListStreamDataSource Data source for basic list stream queries.
type BasicListStreamDataSource string

// List of BasicListStreamDataSource.
const (
	BASICLISTSTREAMDATASOURCE_CASE_STREAM               BasicListStreamDataSource = "case_stream"
	BASICLISTSTREAMDATASOURCE_WATCHDOG_ALERTS           BasicListStreamDataSource = "watchdog_alerts"
	BASICLISTSTREAMDATASOURCE_INCIDENTS_STREAM          BasicListStreamDataSource = "incidents_stream"
	BASICLISTSTREAMDATASOURCE_DETECTION_RULES           BasicListStreamDataSource = "detection_rules"
	BASICLISTSTREAMDATASOURCE_DATA_OBSERVABILITY_ASSETS BasicListStreamDataSource = "data_observability_assets"
)

var allowedBasicListStreamDataSourceEnumValues = []BasicListStreamDataSource{
	BASICLISTSTREAMDATASOURCE_CASE_STREAM,
	BASICLISTSTREAMDATASOURCE_WATCHDOG_ALERTS,
	BASICLISTSTREAMDATASOURCE_INCIDENTS_STREAM,
	BASICLISTSTREAMDATASOURCE_DETECTION_RULES,
	BASICLISTSTREAMDATASOURCE_DATA_OBSERVABILITY_ASSETS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *BasicListStreamDataSource) GetAllowedValues() []BasicListStreamDataSource {
	return allowedBasicListStreamDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *BasicListStreamDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = BasicListStreamDataSource(value)
	return nil
}

// NewBasicListStreamDataSourceFromValue returns a pointer to a valid BasicListStreamDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewBasicListStreamDataSourceFromValue(v string) (*BasicListStreamDataSource, error) {
	ev := BasicListStreamDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for BasicListStreamDataSource: valid values are %v", v, allowedBasicListStreamDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v BasicListStreamDataSource) IsValid() bool {
	for _, existing := range allowedBasicListStreamDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to BasicListStreamDataSource value.
func (v BasicListStreamDataSource) Ptr() *BasicListStreamDataSource {
	return &v
}
