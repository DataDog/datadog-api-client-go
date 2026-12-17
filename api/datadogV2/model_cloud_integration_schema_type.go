// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CloudIntegrationSchemaType The type of the cloud integration schema resource. Always `integration-schema`.
type CloudIntegrationSchemaType string

// List of CloudIntegrationSchemaType.
const (
	CLOUDINTEGRATIONSCHEMATYPE_INTEGRATION_SCHEMA CloudIntegrationSchemaType = "integration-schema"
)

var allowedCloudIntegrationSchemaTypeEnumValues = []CloudIntegrationSchemaType{
	CLOUDINTEGRATIONSCHEMATYPE_INTEGRATION_SCHEMA,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CloudIntegrationSchemaType) GetAllowedValues() []CloudIntegrationSchemaType {
	return allowedCloudIntegrationSchemaTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CloudIntegrationSchemaType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CloudIntegrationSchemaType(value)
	return nil
}

// NewCloudIntegrationSchemaTypeFromValue returns a pointer to a valid CloudIntegrationSchemaType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCloudIntegrationSchemaTypeFromValue(v string) (*CloudIntegrationSchemaType, error) {
	ev := CloudIntegrationSchemaType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CloudIntegrationSchemaType: valid values are %v", v, allowedCloudIntegrationSchemaTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CloudIntegrationSchemaType) IsValid() bool {
	for _, existing := range allowedCloudIntegrationSchemaTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CloudIntegrationSchemaType value.
func (v CloudIntegrationSchemaType) Ptr() *CloudIntegrationSchemaType {
	return &v
}
