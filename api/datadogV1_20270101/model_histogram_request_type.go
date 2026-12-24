// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HistogramRequestType Histogram request type discriminator.
type HistogramRequestType string

// List of HistogramRequestType.
const (
	HISTOGRAMREQUESTTYPE_HISTOGRAM HistogramRequestType = "histogram"
)

var allowedHistogramRequestTypeEnumValues = []HistogramRequestType{
	HISTOGRAMREQUESTTYPE_HISTOGRAM,
}

// GetAllowedValues reeturns the list of possible values.
func (v *HistogramRequestType) GetAllowedValues() []HistogramRequestType {
	return allowedHistogramRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *HistogramRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = HistogramRequestType(value)
	return nil
}

// NewHistogramRequestTypeFromValue returns a pointer to a valid HistogramRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewHistogramRequestTypeFromValue(v string) (*HistogramRequestType, error) {
	ev := HistogramRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for HistogramRequestType: valid values are %v", v, allowedHistogramRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v HistogramRequestType) IsValid() bool {
	for _, existing := range allowedHistogramRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to HistogramRequestType value.
func (v HistogramRequestType) Ptr() *HistogramRequestType {
	return &v
}
