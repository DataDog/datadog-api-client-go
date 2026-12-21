// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AiGatewayMonitorStatus Result of the last attempt to sync the Datadog monitor with this rule. `rejected` means Datadog refused the change, for example because of the organization's monitor tag policy, so the monitor doesn't reflect the latest saved rule. Saving the rule again retries the sync. Absent until the first attempt is recorded.
type AiGatewayMonitorStatus string

// List of AiGatewayMonitorStatus.
const (
	AIGATEWAYMONITORSTATUS_OK       AiGatewayMonitorStatus = "ok"
	AIGATEWAYMONITORSTATUS_REJECTED AiGatewayMonitorStatus = "rejected"
)

var allowedAiGatewayMonitorStatusEnumValues = []AiGatewayMonitorStatus{
	AIGATEWAYMONITORSTATUS_OK,
	AIGATEWAYMONITORSTATUS_REJECTED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AiGatewayMonitorStatus) GetAllowedValues() []AiGatewayMonitorStatus {
	return allowedAiGatewayMonitorStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AiGatewayMonitorStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AiGatewayMonitorStatus(value)
	return nil
}

// NewAiGatewayMonitorStatusFromValue returns a pointer to a valid AiGatewayMonitorStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAiGatewayMonitorStatusFromValue(v string) (*AiGatewayMonitorStatus, error) {
	ev := AiGatewayMonitorStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AiGatewayMonitorStatus: valid values are %v", v, allowedAiGatewayMonitorStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AiGatewayMonitorStatus) IsValid() bool {
	for _, existing := range allowedAiGatewayMonitorStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AiGatewayMonitorStatus value.
func (v AiGatewayMonitorStatus) Ptr() *AiGatewayMonitorStatus {
	return &v
}
