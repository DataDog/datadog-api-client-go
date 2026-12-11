// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AiGatewayBudgetTrackExistingStatus Result of the `track_existing` recount. Present on update responses only when the request sets
// `track_existing` to `true`. A failed recount leaves the other changes, including a scope change, saved.
// Retry it with another update.
type AiGatewayBudgetTrackExistingStatus string

// List of AiGatewayBudgetTrackExistingStatus.
const (
	AIGATEWAYBUDGETTRACKEXISTINGSTATUS_SUCCEEDED AiGatewayBudgetTrackExistingStatus = "succeeded"
	AIGATEWAYBUDGETTRACKEXISTINGSTATUS_FAILED    AiGatewayBudgetTrackExistingStatus = "failed"
)

var allowedAiGatewayBudgetTrackExistingStatusEnumValues = []AiGatewayBudgetTrackExistingStatus{
	AIGATEWAYBUDGETTRACKEXISTINGSTATUS_SUCCEEDED,
	AIGATEWAYBUDGETTRACKEXISTINGSTATUS_FAILED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AiGatewayBudgetTrackExistingStatus) GetAllowedValues() []AiGatewayBudgetTrackExistingStatus {
	return allowedAiGatewayBudgetTrackExistingStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AiGatewayBudgetTrackExistingStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AiGatewayBudgetTrackExistingStatus(value)
	return nil
}

// NewAiGatewayBudgetTrackExistingStatusFromValue returns a pointer to a valid AiGatewayBudgetTrackExistingStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAiGatewayBudgetTrackExistingStatusFromValue(v string) (*AiGatewayBudgetTrackExistingStatus, error) {
	ev := AiGatewayBudgetTrackExistingStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AiGatewayBudgetTrackExistingStatus: valid values are %v", v, allowedAiGatewayBudgetTrackExistingStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AiGatewayBudgetTrackExistingStatus) IsValid() bool {
	for _, existing := range allowedAiGatewayBudgetTrackExistingStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AiGatewayBudgetTrackExistingStatus value.
func (v AiGatewayBudgetTrackExistingStatus) Ptr() *AiGatewayBudgetTrackExistingStatus {
	return &v
}
