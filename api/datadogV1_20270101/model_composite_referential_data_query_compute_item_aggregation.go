// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CompositeReferentialDataQueryComputeItemAggregation Composite Referential Data Query Compute Item Aggregation.
type CompositeReferentialDataQueryComputeItemAggregation string

// List of CompositeReferentialDataQueryComputeItemAggregation.
const (
	COMPOSITEREFERENTIALDATAQUERYCOMPUTEITEMAGGREGATION_MIN   CompositeReferentialDataQueryComputeItemAggregation = "min"
	COMPOSITEREFERENTIALDATAQUERYCOMPUTEITEMAGGREGATION_AVG   CompositeReferentialDataQueryComputeItemAggregation = "avg"
	COMPOSITEREFERENTIALDATAQUERYCOMPUTEITEMAGGREGATION_SUM   CompositeReferentialDataQueryComputeItemAggregation = "sum"
	COMPOSITEREFERENTIALDATAQUERYCOMPUTEITEMAGGREGATION_MAX   CompositeReferentialDataQueryComputeItemAggregation = "max"
	COMPOSITEREFERENTIALDATAQUERYCOMPUTEITEMAGGREGATION_COUNT CompositeReferentialDataQueryComputeItemAggregation = "count"
)

var allowedCompositeReferentialDataQueryComputeItemAggregationEnumValues = []CompositeReferentialDataQueryComputeItemAggregation{
	COMPOSITEREFERENTIALDATAQUERYCOMPUTEITEMAGGREGATION_MIN,
	COMPOSITEREFERENTIALDATAQUERYCOMPUTEITEMAGGREGATION_AVG,
	COMPOSITEREFERENTIALDATAQUERYCOMPUTEITEMAGGREGATION_SUM,
	COMPOSITEREFERENTIALDATAQUERYCOMPUTEITEMAGGREGATION_MAX,
	COMPOSITEREFERENTIALDATAQUERYCOMPUTEITEMAGGREGATION_COUNT,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CompositeReferentialDataQueryComputeItemAggregation) GetAllowedValues() []CompositeReferentialDataQueryComputeItemAggregation {
	return allowedCompositeReferentialDataQueryComputeItemAggregationEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CompositeReferentialDataQueryComputeItemAggregation) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CompositeReferentialDataQueryComputeItemAggregation(value)
	return nil
}

// NewCompositeReferentialDataQueryComputeItemAggregationFromValue returns a pointer to a valid CompositeReferentialDataQueryComputeItemAggregation
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCompositeReferentialDataQueryComputeItemAggregationFromValue(v string) (*CompositeReferentialDataQueryComputeItemAggregation, error) {
	ev := CompositeReferentialDataQueryComputeItemAggregation(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CompositeReferentialDataQueryComputeItemAggregation: valid values are %v", v, allowedCompositeReferentialDataQueryComputeItemAggregationEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CompositeReferentialDataQueryComputeItemAggregation) IsValid() bool {
	for _, existing := range allowedCompositeReferentialDataQueryComputeItemAggregationEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CompositeReferentialDataQueryComputeItemAggregation value.
func (v CompositeReferentialDataQueryComputeItemAggregation) Ptr() *CompositeReferentialDataQueryComputeItemAggregation {
	return &v
}
