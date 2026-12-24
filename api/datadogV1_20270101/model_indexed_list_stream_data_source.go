// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IndexedListStreamDataSource Data source for indexed list stream queries.
type IndexedListStreamDataSource string

// List of IndexedListStreamDataSource.
const (
	INDEXEDLISTSTREAMDATASOURCE_ERRORS_STREAM                   IndexedListStreamDataSource = "errors_stream"
	INDEXEDLISTSTREAMDATASOURCE_RECOMMENDATIONS_STREAM          IndexedListStreamDataSource = "recommendations_stream"
	INDEXEDLISTSTREAMDATASOURCE_SECURITY_RUNTIME_STREAM         IndexedListStreamDataSource = "security_runtime_stream"
	INDEXEDLISTSTREAMDATASOURCE_DATABASE_RECOMMENDATIONS_STREAM IndexedListStreamDataSource = "database_recommendations_stream"
)

var allowedIndexedListStreamDataSourceEnumValues = []IndexedListStreamDataSource{
	INDEXEDLISTSTREAMDATASOURCE_ERRORS_STREAM,
	INDEXEDLISTSTREAMDATASOURCE_RECOMMENDATIONS_STREAM,
	INDEXEDLISTSTREAMDATASOURCE_SECURITY_RUNTIME_STREAM,
	INDEXEDLISTSTREAMDATASOURCE_DATABASE_RECOMMENDATIONS_STREAM,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IndexedListStreamDataSource) GetAllowedValues() []IndexedListStreamDataSource {
	return allowedIndexedListStreamDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IndexedListStreamDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IndexedListStreamDataSource(value)
	return nil
}

// NewIndexedListStreamDataSourceFromValue returns a pointer to a valid IndexedListStreamDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIndexedListStreamDataSourceFromValue(v string) (*IndexedListStreamDataSource, error) {
	ev := IndexedListStreamDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IndexedListStreamDataSource: valid values are %v", v, allowedIndexedListStreamDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IndexedListStreamDataSource) IsValid() bool {
	for _, existing := range allowedIndexedListStreamDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IndexedListStreamDataSource value.
func (v IndexedListStreamDataSource) Ptr() *IndexedListStreamDataSource {
	return &v
}
