// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DataStreamsTopologyQueryDataSource Data source for the query.
type DataStreamsTopologyQueryDataSource string

// List of DataStreamsTopologyQueryDataSource.
const (
	DATASTREAMSTOPOLOGYQUERYDATASOURCE_DATA_STREAMS DataStreamsTopologyQueryDataSource = "data_streams"
)

var allowedDataStreamsTopologyQueryDataSourceEnumValues = []DataStreamsTopologyQueryDataSource{
	DATASTREAMSTOPOLOGYQUERYDATASOURCE_DATA_STREAMS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DataStreamsTopologyQueryDataSource) GetAllowedValues() []DataStreamsTopologyQueryDataSource {
	return allowedDataStreamsTopologyQueryDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DataStreamsTopologyQueryDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DataStreamsTopologyQueryDataSource(value)
	return nil
}

// NewDataStreamsTopologyQueryDataSourceFromValue returns a pointer to a valid DataStreamsTopologyQueryDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDataStreamsTopologyQueryDataSourceFromValue(v string) (*DataStreamsTopologyQueryDataSource, error) {
	ev := DataStreamsTopologyQueryDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DataStreamsTopologyQueryDataSource: valid values are %v", v, allowedDataStreamsTopologyQueryDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DataStreamsTopologyQueryDataSource) IsValid() bool {
	for _, existing := range allowedDataStreamsTopologyQueryDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DataStreamsTopologyQueryDataSource value.
func (v DataStreamsTopologyQueryDataSource) Ptr() *DataStreamsTopologyQueryDataSource {
	return &v
}
