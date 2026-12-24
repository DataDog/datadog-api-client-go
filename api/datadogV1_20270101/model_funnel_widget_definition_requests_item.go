// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FunnelWidgetDefinitionRequestsItem - Funnel Widget Definition Requests Item.
type FunnelWidgetDefinitionRequestsItem struct {
	LegacyFunnelRequest_20270101      *LegacyFunnelRequest
	UserJourneyFunnelRequest_20270101 *UserJourneyFunnelRequest

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// LegacyFunnelRequest_20270101AsFunnelWidgetDefinitionRequestsItem is a convenience function that returns LegacyFunnelRequest wrapped in FunnelWidgetDefinitionRequestsItem.
func LegacyFunnelRequest_20270101AsFunnelWidgetDefinitionRequestsItem(v *LegacyFunnelRequest) FunnelWidgetDefinitionRequestsItem {
	return FunnelWidgetDefinitionRequestsItem{LegacyFunnelRequest_20270101: v}
}

// UserJourneyFunnelRequest_20270101AsFunnelWidgetDefinitionRequestsItem is a convenience function that returns UserJourneyFunnelRequest wrapped in FunnelWidgetDefinitionRequestsItem.
func UserJourneyFunnelRequest_20270101AsFunnelWidgetDefinitionRequestsItem(v *UserJourneyFunnelRequest) FunnelWidgetDefinitionRequestsItem {
	return FunnelWidgetDefinitionRequestsItem{UserJourneyFunnelRequest_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *FunnelWidgetDefinitionRequestsItem) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into LegacyFunnelRequest_20270101
	err = datadog.Unmarshal(data, &obj.LegacyFunnelRequest_20270101)
	if err == nil {
		if obj.LegacyFunnelRequest_20270101 != nil && obj.LegacyFunnelRequest_20270101.UnparsedObject == nil {
			jsonLegacyFunnelRequest_20270101, _ := datadog.Marshal(obj.LegacyFunnelRequest_20270101)
			if string(jsonLegacyFunnelRequest_20270101) == "{}" { // empty struct
				obj.LegacyFunnelRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.LegacyFunnelRequest_20270101 = nil
		}
	} else {
		obj.LegacyFunnelRequest_20270101 = nil
	}

	// try to unmarshal data into UserJourneyFunnelRequest_20270101
	err = datadog.Unmarshal(data, &obj.UserJourneyFunnelRequest_20270101)
	if err == nil {
		if obj.UserJourneyFunnelRequest_20270101 != nil && obj.UserJourneyFunnelRequest_20270101.UnparsedObject == nil {
			jsonUserJourneyFunnelRequest_20270101, _ := datadog.Marshal(obj.UserJourneyFunnelRequest_20270101)
			if string(jsonUserJourneyFunnelRequest_20270101) == "{}" { // empty struct
				obj.UserJourneyFunnelRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.UserJourneyFunnelRequest_20270101 = nil
		}
	} else {
		obj.UserJourneyFunnelRequest_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.LegacyFunnelRequest_20270101 = nil
		obj.UserJourneyFunnelRequest_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj FunnelWidgetDefinitionRequestsItem) MarshalJSON() ([]byte, error) {
	if obj.LegacyFunnelRequest_20270101 != nil {
		return datadog.Marshal(&obj.LegacyFunnelRequest_20270101)
	}

	if obj.UserJourneyFunnelRequest_20270101 != nil {
		return datadog.Marshal(&obj.UserJourneyFunnelRequest_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *FunnelWidgetDefinitionRequestsItem) GetActualInstance() interface{} {
	if obj.LegacyFunnelRequest_20270101 != nil {
		return obj.LegacyFunnelRequest_20270101
	}

	if obj.UserJourneyFunnelRequest_20270101 != nil {
		return obj.UserJourneyFunnelRequest_20270101
	}

	// all schemas are nil
	return nil
}
