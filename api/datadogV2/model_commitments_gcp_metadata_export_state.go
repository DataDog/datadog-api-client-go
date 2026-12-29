// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CommitmentsGcpMetadataExportState State of the committed use discount metadata export of a GCP billing account.
type CommitmentsGcpMetadataExportState string

// List of CommitmentsGcpMetadataExportState.
const (
	COMMITMENTSGCPMETADATAEXPORTSTATE_MISSING   CommitmentsGcpMetadataExportState = "missing"
	COMMITMENTSGCPMETADATAEXPORTSTATE_OPTED_OUT CommitmentsGcpMetadataExportState = "opted_out"
	COMMITMENTSGCPMETADATAEXPORTSTATE_PENDING   CommitmentsGcpMetadataExportState = "pending"
	COMMITMENTSGCPMETADATAEXPORTSTATE_OK        CommitmentsGcpMetadataExportState = "ok"
	COMMITMENTSGCPMETADATAEXPORTSTATE_ERROR     CommitmentsGcpMetadataExportState = "error"
)

var allowedCommitmentsGcpMetadataExportStateEnumValues = []CommitmentsGcpMetadataExportState{
	COMMITMENTSGCPMETADATAEXPORTSTATE_MISSING,
	COMMITMENTSGCPMETADATAEXPORTSTATE_OPTED_OUT,
	COMMITMENTSGCPMETADATAEXPORTSTATE_PENDING,
	COMMITMENTSGCPMETADATAEXPORTSTATE_OK,
	COMMITMENTSGCPMETADATAEXPORTSTATE_ERROR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CommitmentsGcpMetadataExportState) GetAllowedValues() []CommitmentsGcpMetadataExportState {
	return allowedCommitmentsGcpMetadataExportStateEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CommitmentsGcpMetadataExportState) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CommitmentsGcpMetadataExportState(value)
	return nil
}

// NewCommitmentsGcpMetadataExportStateFromValue returns a pointer to a valid CommitmentsGcpMetadataExportState
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCommitmentsGcpMetadataExportStateFromValue(v string) (*CommitmentsGcpMetadataExportState, error) {
	ev := CommitmentsGcpMetadataExportState(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CommitmentsGcpMetadataExportState: valid values are %v", v, allowedCommitmentsGcpMetadataExportStateEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CommitmentsGcpMetadataExportState) IsValid() bool {
	for _, existing := range allowedCommitmentsGcpMetadataExportStateEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CommitmentsGcpMetadataExportState value.
func (v CommitmentsGcpMetadataExportState) Ptr() *CommitmentsGcpMetadataExportState {
	return &v
}
