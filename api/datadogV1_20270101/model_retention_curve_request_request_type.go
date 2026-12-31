// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RetentionCurveRequestRequestType Request type discriminator.
type RetentionCurveRequestRequestType string

// List of RetentionCurveRequestRequestType.
const (
	RETENTIONCURVEREQUESTREQUESTTYPE_RETENTION_CURVE RetentionCurveRequestRequestType = "retention_curve"
)

var allowedRetentionCurveRequestRequestTypeEnumValues = []RetentionCurveRequestRequestType{
	RETENTIONCURVEREQUESTREQUESTTYPE_RETENTION_CURVE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RetentionCurveRequestRequestType) GetAllowedValues() []RetentionCurveRequestRequestType {
	return allowedRetentionCurveRequestRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RetentionCurveRequestRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RetentionCurveRequestRequestType(value)
	return nil
}

// NewRetentionCurveRequestRequestTypeFromValue returns a pointer to a valid RetentionCurveRequestRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRetentionCurveRequestRequestTypeFromValue(v string) (*RetentionCurveRequestRequestType, error) {
	ev := RetentionCurveRequestRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RetentionCurveRequestRequestType: valid values are %v", v, allowedRetentionCurveRequestRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RetentionCurveRequestRequestType) IsValid() bool {
	for _, existing := range allowedRetentionCurveRequestRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RetentionCurveRequestRequestType value.
func (v RetentionCurveRequestRequestType) Ptr() *RetentionCurveRequestRequestType {
	return &v
}
