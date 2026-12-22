// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AiGatewayDeletionReviewType Identifies a deletion review.
type AiGatewayDeletionReviewType string

// List of AiGatewayDeletionReviewType.
const (
	AIGATEWAYDELETIONREVIEWTYPE_DELETION_REVIEWS AiGatewayDeletionReviewType = "deletion-reviews"
)

var allowedAiGatewayDeletionReviewTypeEnumValues = []AiGatewayDeletionReviewType{
	AIGATEWAYDELETIONREVIEWTYPE_DELETION_REVIEWS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AiGatewayDeletionReviewType) GetAllowedValues() []AiGatewayDeletionReviewType {
	return allowedAiGatewayDeletionReviewTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AiGatewayDeletionReviewType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AiGatewayDeletionReviewType(value)
	return nil
}

// NewAiGatewayDeletionReviewTypeFromValue returns a pointer to a valid AiGatewayDeletionReviewType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAiGatewayDeletionReviewTypeFromValue(v string) (*AiGatewayDeletionReviewType, error) {
	ev := AiGatewayDeletionReviewType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AiGatewayDeletionReviewType: valid values are %v", v, allowedAiGatewayDeletionReviewTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AiGatewayDeletionReviewType) IsValid() bool {
	for _, existing := range allowedAiGatewayDeletionReviewTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AiGatewayDeletionReviewType value.
func (v AiGatewayDeletionReviewType) Ptr() *AiGatewayDeletionReviewType {
	return &v
}
