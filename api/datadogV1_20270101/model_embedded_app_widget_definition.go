// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EmbeddedAppWidgetDefinition - The embedded app widget displays an App Builder app on a dashboard. Exactly one of `app_id` or `template_id` must be provided; they cannot be provided together.
type EmbeddedAppWidgetDefinition struct {
	EmbeddedAppWidgetDefinitionAppId_20270101      *EmbeddedAppWidgetDefinitionAppId
	EmbeddedAppWidgetDefinitionTemplateId_20270101 *EmbeddedAppWidgetDefinitionTemplateId

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// EmbeddedAppWidgetDefinitionAppId_20270101AsEmbeddedAppWidgetDefinition is a convenience function that returns EmbeddedAppWidgetDefinitionAppId wrapped in EmbeddedAppWidgetDefinition.
func EmbeddedAppWidgetDefinitionAppId_20270101AsEmbeddedAppWidgetDefinition(v *EmbeddedAppWidgetDefinitionAppId) EmbeddedAppWidgetDefinition {
	return EmbeddedAppWidgetDefinition{EmbeddedAppWidgetDefinitionAppId_20270101: v}
}

// EmbeddedAppWidgetDefinitionTemplateId_20270101AsEmbeddedAppWidgetDefinition is a convenience function that returns EmbeddedAppWidgetDefinitionTemplateId wrapped in EmbeddedAppWidgetDefinition.
func EmbeddedAppWidgetDefinitionTemplateId_20270101AsEmbeddedAppWidgetDefinition(v *EmbeddedAppWidgetDefinitionTemplateId) EmbeddedAppWidgetDefinition {
	return EmbeddedAppWidgetDefinition{EmbeddedAppWidgetDefinitionTemplateId_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *EmbeddedAppWidgetDefinition) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into EmbeddedAppWidgetDefinitionAppId_20270101
	err = datadog.Unmarshal(data, &obj.EmbeddedAppWidgetDefinitionAppId_20270101)
	if err == nil {
		if obj.EmbeddedAppWidgetDefinitionAppId_20270101 != nil && obj.EmbeddedAppWidgetDefinitionAppId_20270101.UnparsedObject == nil {
			jsonEmbeddedAppWidgetDefinitionAppId_20270101, _ := datadog.Marshal(obj.EmbeddedAppWidgetDefinitionAppId_20270101)
			if string(jsonEmbeddedAppWidgetDefinitionAppId_20270101) == "{}" { // empty struct
				obj.EmbeddedAppWidgetDefinitionAppId_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.EmbeddedAppWidgetDefinitionAppId_20270101 = nil
		}
	} else {
		obj.EmbeddedAppWidgetDefinitionAppId_20270101 = nil
	}

	// try to unmarshal data into EmbeddedAppWidgetDefinitionTemplateId_20270101
	err = datadog.Unmarshal(data, &obj.EmbeddedAppWidgetDefinitionTemplateId_20270101)
	if err == nil {
		if obj.EmbeddedAppWidgetDefinitionTemplateId_20270101 != nil && obj.EmbeddedAppWidgetDefinitionTemplateId_20270101.UnparsedObject == nil {
			jsonEmbeddedAppWidgetDefinitionTemplateId_20270101, _ := datadog.Marshal(obj.EmbeddedAppWidgetDefinitionTemplateId_20270101)
			if string(jsonEmbeddedAppWidgetDefinitionTemplateId_20270101) == "{}" { // empty struct
				obj.EmbeddedAppWidgetDefinitionTemplateId_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.EmbeddedAppWidgetDefinitionTemplateId_20270101 = nil
		}
	} else {
		obj.EmbeddedAppWidgetDefinitionTemplateId_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.EmbeddedAppWidgetDefinitionAppId_20270101 = nil
		obj.EmbeddedAppWidgetDefinitionTemplateId_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj EmbeddedAppWidgetDefinition) MarshalJSON() ([]byte, error) {
	if obj.EmbeddedAppWidgetDefinitionAppId_20270101 != nil {
		return datadog.Marshal(&obj.EmbeddedAppWidgetDefinitionAppId_20270101)
	}

	if obj.EmbeddedAppWidgetDefinitionTemplateId_20270101 != nil {
		return datadog.Marshal(&obj.EmbeddedAppWidgetDefinitionTemplateId_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *EmbeddedAppWidgetDefinition) GetActualInstance() interface{} {
	if obj.EmbeddedAppWidgetDefinitionAppId_20270101 != nil {
		return obj.EmbeddedAppWidgetDefinitionAppId_20270101
	}

	if obj.EmbeddedAppWidgetDefinitionTemplateId_20270101 != nil {
		return obj.EmbeddedAppWidgetDefinitionTemplateId_20270101
	}

	// all schemas are nil
	return nil
}
