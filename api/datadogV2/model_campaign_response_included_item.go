// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CampaignResponseIncludedItem - A resource related to a campaign.
type CampaignResponseIncludedItem struct {
	ScorecardIncludedPolicyScope *ScorecardIncludedPolicyScope
	CampaignIncludedScore        *CampaignIncludedScore

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// ScorecardIncludedPolicyScopeAsCampaignResponseIncludedItem is a convenience function that returns ScorecardIncludedPolicyScope wrapped in CampaignResponseIncludedItem.
func ScorecardIncludedPolicyScopeAsCampaignResponseIncludedItem(v *ScorecardIncludedPolicyScope) CampaignResponseIncludedItem {
	return CampaignResponseIncludedItem{ScorecardIncludedPolicyScope: v}
}

// CampaignIncludedScoreAsCampaignResponseIncludedItem is a convenience function that returns CampaignIncludedScore wrapped in CampaignResponseIncludedItem.
func CampaignIncludedScoreAsCampaignResponseIncludedItem(v *CampaignIncludedScore) CampaignResponseIncludedItem {
	return CampaignResponseIncludedItem{CampaignIncludedScore: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *CampaignResponseIncludedItem) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into ScorecardIncludedPolicyScope
	err = datadog.Unmarshal(data, &obj.ScorecardIncludedPolicyScope)
	if err == nil {
		if obj.ScorecardIncludedPolicyScope != nil && obj.ScorecardIncludedPolicyScope.UnparsedObject == nil {
			jsonScorecardIncludedPolicyScope, _ := datadog.Marshal(obj.ScorecardIncludedPolicyScope)
			if string(jsonScorecardIncludedPolicyScope) == "{}" { // empty struct
				obj.ScorecardIncludedPolicyScope = nil
			} else {
				match++
			}
		} else {
			obj.ScorecardIncludedPolicyScope = nil
		}
	} else {
		obj.ScorecardIncludedPolicyScope = nil
	}

	// try to unmarshal data into CampaignIncludedScore
	err = datadog.Unmarshal(data, &obj.CampaignIncludedScore)
	if err == nil {
		if obj.CampaignIncludedScore != nil && obj.CampaignIncludedScore.UnparsedObject == nil {
			jsonCampaignIncludedScore, _ := datadog.Marshal(obj.CampaignIncludedScore)
			if string(jsonCampaignIncludedScore) == "{}" { // empty struct
				obj.CampaignIncludedScore = nil
			} else {
				match++
			}
		} else {
			obj.CampaignIncludedScore = nil
		}
	} else {
		obj.CampaignIncludedScore = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.ScorecardIncludedPolicyScope = nil
		obj.CampaignIncludedScore = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj CampaignResponseIncludedItem) MarshalJSON() ([]byte, error) {
	if obj.ScorecardIncludedPolicyScope != nil {
		return datadog.Marshal(&obj.ScorecardIncludedPolicyScope)
	}

	if obj.CampaignIncludedScore != nil {
		return datadog.Marshal(&obj.CampaignIncludedScore)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *CampaignResponseIncludedItem) GetActualInstance() interface{} {
	if obj.ScorecardIncludedPolicyScope != nil {
		return obj.ScorecardIncludedPolicyScope
	}

	if obj.CampaignIncludedScore != nil {
		return obj.CampaignIncludedScore
	}

	// all schemas are nil
	return nil
}
