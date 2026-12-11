// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeAttributes - Object containing the information of a state change. Its `reason` explains why the state changed and
// determines which other attributes are present.
type IssueStateChangeAttributes struct {
	IssueStateChangeByUnknownAttributes                              *IssueStateChangeByUnknownAttributes
	IssueStateChangeByUserAttributes                                 *IssueStateChangeByUserAttributes
	IssueStateChangeByPublicApiAttributes                            *IssueStateChangeByPublicApiAttributes
	IssueStateChangeByBitsErrorTrackingAttributes                    *IssueStateChangeByBitsErrorTrackingAttributes
	IssueStateChangeByAssignmentAttributes                           *IssueStateChangeByAssignmentAttributes
	IssueStateChangeByCaseCreationAttributes                         *IssueStateChangeByCaseCreationAttributes
	IssueStateChangeByCaseSyncAttributes                             *IssueStateChangeByCaseSyncAttributes
	IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes *IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes
	IssueStateChangeByAutoResolveNaiveAttributes                     *IssueStateChangeByAutoResolveNaiveAttributes
	IssueStateChangeByAutoResolveVersionAwareAttributes              *IssueStateChangeByAutoResolveVersionAwareAttributes
	IssueStateChangeByRegressionNaiveAttributes                      *IssueStateChangeByRegressionNaiveAttributes
	IssueStateChangeByRegressionVersionAwareAttributes               *IssueStateChangeByRegressionVersionAwareAttributes
	IssueStateChangeByIssueWatchAttributes                           *IssueStateChangeByIssueWatchAttributes
	IssueStateChangeByPullRequestLinkAttributes                      *IssueStateChangeByPullRequestLinkAttributes

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// IssueStateChangeByUnknownAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByUnknownAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByUnknownAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByUnknownAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByUnknownAttributes: v}
}

// IssueStateChangeByUserAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByUserAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByUserAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByUserAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByUserAttributes: v}
}

// IssueStateChangeByPublicApiAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByPublicApiAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByPublicApiAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByPublicApiAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByPublicApiAttributes: v}
}

// IssueStateChangeByBitsErrorTrackingAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByBitsErrorTrackingAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByBitsErrorTrackingAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByBitsErrorTrackingAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByBitsErrorTrackingAttributes: v}
}

// IssueStateChangeByAssignmentAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByAssignmentAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByAssignmentAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByAssignmentAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByAssignmentAttributes: v}
}

// IssueStateChangeByCaseCreationAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByCaseCreationAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByCaseCreationAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByCaseCreationAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByCaseCreationAttributes: v}
}

// IssueStateChangeByCaseSyncAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByCaseSyncAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByCaseSyncAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByCaseSyncAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByCaseSyncAttributes: v}
}

// IssueStateChangeByAutoResolveUndetectedRecommendationsAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByAutoResolveUndetectedRecommendationsAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes: v}
}

// IssueStateChangeByAutoResolveNaiveAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByAutoResolveNaiveAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByAutoResolveNaiveAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByAutoResolveNaiveAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByAutoResolveNaiveAttributes: v}
}

// IssueStateChangeByAutoResolveVersionAwareAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByAutoResolveVersionAwareAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByAutoResolveVersionAwareAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByAutoResolveVersionAwareAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByAutoResolveVersionAwareAttributes: v}
}

// IssueStateChangeByRegressionNaiveAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByRegressionNaiveAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByRegressionNaiveAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByRegressionNaiveAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByRegressionNaiveAttributes: v}
}

// IssueStateChangeByRegressionVersionAwareAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByRegressionVersionAwareAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByRegressionVersionAwareAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByRegressionVersionAwareAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByRegressionVersionAwareAttributes: v}
}

// IssueStateChangeByIssueWatchAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByIssueWatchAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByIssueWatchAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByIssueWatchAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByIssueWatchAttributes: v}
}

// IssueStateChangeByPullRequestLinkAttributesAsIssueStateChangeAttributes is a convenience function that returns IssueStateChangeByPullRequestLinkAttributes wrapped in IssueStateChangeAttributes.
func IssueStateChangeByPullRequestLinkAttributesAsIssueStateChangeAttributes(v *IssueStateChangeByPullRequestLinkAttributes) IssueStateChangeAttributes {
	return IssueStateChangeAttributes{IssueStateChangeByPullRequestLinkAttributes: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *IssueStateChangeAttributes) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into IssueStateChangeByUnknownAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByUnknownAttributes)
	if err == nil {
		if obj.IssueStateChangeByUnknownAttributes != nil && obj.IssueStateChangeByUnknownAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByUnknownAttributes, _ := datadog.Marshal(obj.IssueStateChangeByUnknownAttributes)
			if string(jsonIssueStateChangeByUnknownAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByUnknownAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByUnknownAttributes = nil
		}
	} else {
		obj.IssueStateChangeByUnknownAttributes = nil
	}

	// try to unmarshal data into IssueStateChangeByUserAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByUserAttributes)
	if err == nil {
		if obj.IssueStateChangeByUserAttributes != nil && obj.IssueStateChangeByUserAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByUserAttributes, _ := datadog.Marshal(obj.IssueStateChangeByUserAttributes)
			if string(jsonIssueStateChangeByUserAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByUserAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByUserAttributes = nil
		}
	} else {
		obj.IssueStateChangeByUserAttributes = nil
	}

	// try to unmarshal data into IssueStateChangeByPublicApiAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByPublicApiAttributes)
	if err == nil {
		if obj.IssueStateChangeByPublicApiAttributes != nil && obj.IssueStateChangeByPublicApiAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByPublicApiAttributes, _ := datadog.Marshal(obj.IssueStateChangeByPublicApiAttributes)
			if string(jsonIssueStateChangeByPublicApiAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByPublicApiAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByPublicApiAttributes = nil
		}
	} else {
		obj.IssueStateChangeByPublicApiAttributes = nil
	}

	// try to unmarshal data into IssueStateChangeByBitsErrorTrackingAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByBitsErrorTrackingAttributes)
	if err == nil {
		if obj.IssueStateChangeByBitsErrorTrackingAttributes != nil && obj.IssueStateChangeByBitsErrorTrackingAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByBitsErrorTrackingAttributes, _ := datadog.Marshal(obj.IssueStateChangeByBitsErrorTrackingAttributes)
			if string(jsonIssueStateChangeByBitsErrorTrackingAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByBitsErrorTrackingAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByBitsErrorTrackingAttributes = nil
		}
	} else {
		obj.IssueStateChangeByBitsErrorTrackingAttributes = nil
	}

	// try to unmarshal data into IssueStateChangeByAssignmentAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByAssignmentAttributes)
	if err == nil {
		if obj.IssueStateChangeByAssignmentAttributes != nil && obj.IssueStateChangeByAssignmentAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByAssignmentAttributes, _ := datadog.Marshal(obj.IssueStateChangeByAssignmentAttributes)
			if string(jsonIssueStateChangeByAssignmentAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByAssignmentAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByAssignmentAttributes = nil
		}
	} else {
		obj.IssueStateChangeByAssignmentAttributes = nil
	}

	// try to unmarshal data into IssueStateChangeByCaseCreationAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByCaseCreationAttributes)
	if err == nil {
		if obj.IssueStateChangeByCaseCreationAttributes != nil && obj.IssueStateChangeByCaseCreationAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByCaseCreationAttributes, _ := datadog.Marshal(obj.IssueStateChangeByCaseCreationAttributes)
			if string(jsonIssueStateChangeByCaseCreationAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByCaseCreationAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByCaseCreationAttributes = nil
		}
	} else {
		obj.IssueStateChangeByCaseCreationAttributes = nil
	}

	// try to unmarshal data into IssueStateChangeByCaseSyncAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByCaseSyncAttributes)
	if err == nil {
		if obj.IssueStateChangeByCaseSyncAttributes != nil && obj.IssueStateChangeByCaseSyncAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByCaseSyncAttributes, _ := datadog.Marshal(obj.IssueStateChangeByCaseSyncAttributes)
			if string(jsonIssueStateChangeByCaseSyncAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByCaseSyncAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByCaseSyncAttributes = nil
		}
	} else {
		obj.IssueStateChangeByCaseSyncAttributes = nil
	}

	// try to unmarshal data into IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes)
	if err == nil {
		if obj.IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes != nil && obj.IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByAutoResolveUndetectedRecommendationsAttributes, _ := datadog.Marshal(obj.IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes)
			if string(jsonIssueStateChangeByAutoResolveUndetectedRecommendationsAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes = nil
		}
	} else {
		obj.IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes = nil
	}

	// try to unmarshal data into IssueStateChangeByAutoResolveNaiveAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByAutoResolveNaiveAttributes)
	if err == nil {
		if obj.IssueStateChangeByAutoResolveNaiveAttributes != nil && obj.IssueStateChangeByAutoResolveNaiveAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByAutoResolveNaiveAttributes, _ := datadog.Marshal(obj.IssueStateChangeByAutoResolveNaiveAttributes)
			if string(jsonIssueStateChangeByAutoResolveNaiveAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByAutoResolveNaiveAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByAutoResolveNaiveAttributes = nil
		}
	} else {
		obj.IssueStateChangeByAutoResolveNaiveAttributes = nil
	}

	// try to unmarshal data into IssueStateChangeByAutoResolveVersionAwareAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByAutoResolveVersionAwareAttributes)
	if err == nil {
		if obj.IssueStateChangeByAutoResolveVersionAwareAttributes != nil && obj.IssueStateChangeByAutoResolveVersionAwareAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByAutoResolveVersionAwareAttributes, _ := datadog.Marshal(obj.IssueStateChangeByAutoResolveVersionAwareAttributes)
			if string(jsonIssueStateChangeByAutoResolveVersionAwareAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByAutoResolveVersionAwareAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByAutoResolveVersionAwareAttributes = nil
		}
	} else {
		obj.IssueStateChangeByAutoResolveVersionAwareAttributes = nil
	}

	// try to unmarshal data into IssueStateChangeByRegressionNaiveAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByRegressionNaiveAttributes)
	if err == nil {
		if obj.IssueStateChangeByRegressionNaiveAttributes != nil && obj.IssueStateChangeByRegressionNaiveAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByRegressionNaiveAttributes, _ := datadog.Marshal(obj.IssueStateChangeByRegressionNaiveAttributes)
			if string(jsonIssueStateChangeByRegressionNaiveAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByRegressionNaiveAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByRegressionNaiveAttributes = nil
		}
	} else {
		obj.IssueStateChangeByRegressionNaiveAttributes = nil
	}

	// try to unmarshal data into IssueStateChangeByRegressionVersionAwareAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByRegressionVersionAwareAttributes)
	if err == nil {
		if obj.IssueStateChangeByRegressionVersionAwareAttributes != nil && obj.IssueStateChangeByRegressionVersionAwareAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByRegressionVersionAwareAttributes, _ := datadog.Marshal(obj.IssueStateChangeByRegressionVersionAwareAttributes)
			if string(jsonIssueStateChangeByRegressionVersionAwareAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByRegressionVersionAwareAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByRegressionVersionAwareAttributes = nil
		}
	} else {
		obj.IssueStateChangeByRegressionVersionAwareAttributes = nil
	}

	// try to unmarshal data into IssueStateChangeByIssueWatchAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByIssueWatchAttributes)
	if err == nil {
		if obj.IssueStateChangeByIssueWatchAttributes != nil && obj.IssueStateChangeByIssueWatchAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByIssueWatchAttributes, _ := datadog.Marshal(obj.IssueStateChangeByIssueWatchAttributes)
			if string(jsonIssueStateChangeByIssueWatchAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByIssueWatchAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByIssueWatchAttributes = nil
		}
	} else {
		obj.IssueStateChangeByIssueWatchAttributes = nil
	}

	// try to unmarshal data into IssueStateChangeByPullRequestLinkAttributes
	err = datadog.Unmarshal(data, &obj.IssueStateChangeByPullRequestLinkAttributes)
	if err == nil {
		if obj.IssueStateChangeByPullRequestLinkAttributes != nil && obj.IssueStateChangeByPullRequestLinkAttributes.UnparsedObject == nil {
			jsonIssueStateChangeByPullRequestLinkAttributes, _ := datadog.Marshal(obj.IssueStateChangeByPullRequestLinkAttributes)
			if string(jsonIssueStateChangeByPullRequestLinkAttributes) == "{}" { // empty struct
				obj.IssueStateChangeByPullRequestLinkAttributes = nil
			} else {
				match++
			}
		} else {
			obj.IssueStateChangeByPullRequestLinkAttributes = nil
		}
	} else {
		obj.IssueStateChangeByPullRequestLinkAttributes = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.IssueStateChangeByUnknownAttributes = nil
		obj.IssueStateChangeByUserAttributes = nil
		obj.IssueStateChangeByPublicApiAttributes = nil
		obj.IssueStateChangeByBitsErrorTrackingAttributes = nil
		obj.IssueStateChangeByAssignmentAttributes = nil
		obj.IssueStateChangeByCaseCreationAttributes = nil
		obj.IssueStateChangeByCaseSyncAttributes = nil
		obj.IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes = nil
		obj.IssueStateChangeByAutoResolveNaiveAttributes = nil
		obj.IssueStateChangeByAutoResolveVersionAwareAttributes = nil
		obj.IssueStateChangeByRegressionNaiveAttributes = nil
		obj.IssueStateChangeByRegressionVersionAwareAttributes = nil
		obj.IssueStateChangeByIssueWatchAttributes = nil
		obj.IssueStateChangeByPullRequestLinkAttributes = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj IssueStateChangeAttributes) MarshalJSON() ([]byte, error) {
	if obj.IssueStateChangeByUnknownAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByUnknownAttributes)
	}

	if obj.IssueStateChangeByUserAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByUserAttributes)
	}

	if obj.IssueStateChangeByPublicApiAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByPublicApiAttributes)
	}

	if obj.IssueStateChangeByBitsErrorTrackingAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByBitsErrorTrackingAttributes)
	}

	if obj.IssueStateChangeByAssignmentAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByAssignmentAttributes)
	}

	if obj.IssueStateChangeByCaseCreationAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByCaseCreationAttributes)
	}

	if obj.IssueStateChangeByCaseSyncAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByCaseSyncAttributes)
	}

	if obj.IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes)
	}

	if obj.IssueStateChangeByAutoResolveNaiveAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByAutoResolveNaiveAttributes)
	}

	if obj.IssueStateChangeByAutoResolveVersionAwareAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByAutoResolveVersionAwareAttributes)
	}

	if obj.IssueStateChangeByRegressionNaiveAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByRegressionNaiveAttributes)
	}

	if obj.IssueStateChangeByRegressionVersionAwareAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByRegressionVersionAwareAttributes)
	}

	if obj.IssueStateChangeByIssueWatchAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByIssueWatchAttributes)
	}

	if obj.IssueStateChangeByPullRequestLinkAttributes != nil {
		return datadog.Marshal(&obj.IssueStateChangeByPullRequestLinkAttributes)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *IssueStateChangeAttributes) GetActualInstance() interface{} {
	if obj.IssueStateChangeByUnknownAttributes != nil {
		return obj.IssueStateChangeByUnknownAttributes
	}

	if obj.IssueStateChangeByUserAttributes != nil {
		return obj.IssueStateChangeByUserAttributes
	}

	if obj.IssueStateChangeByPublicApiAttributes != nil {
		return obj.IssueStateChangeByPublicApiAttributes
	}

	if obj.IssueStateChangeByBitsErrorTrackingAttributes != nil {
		return obj.IssueStateChangeByBitsErrorTrackingAttributes
	}

	if obj.IssueStateChangeByAssignmentAttributes != nil {
		return obj.IssueStateChangeByAssignmentAttributes
	}

	if obj.IssueStateChangeByCaseCreationAttributes != nil {
		return obj.IssueStateChangeByCaseCreationAttributes
	}

	if obj.IssueStateChangeByCaseSyncAttributes != nil {
		return obj.IssueStateChangeByCaseSyncAttributes
	}

	if obj.IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes != nil {
		return obj.IssueStateChangeByAutoResolveUndetectedRecommendationsAttributes
	}

	if obj.IssueStateChangeByAutoResolveNaiveAttributes != nil {
		return obj.IssueStateChangeByAutoResolveNaiveAttributes
	}

	if obj.IssueStateChangeByAutoResolveVersionAwareAttributes != nil {
		return obj.IssueStateChangeByAutoResolveVersionAwareAttributes
	}

	if obj.IssueStateChangeByRegressionNaiveAttributes != nil {
		return obj.IssueStateChangeByRegressionNaiveAttributes
	}

	if obj.IssueStateChangeByRegressionVersionAwareAttributes != nil {
		return obj.IssueStateChangeByRegressionVersionAwareAttributes
	}

	if obj.IssueStateChangeByIssueWatchAttributes != nil {
		return obj.IssueStateChangeByIssueWatchAttributes
	}

	if obj.IssueStateChangeByPullRequestLinkAttributes != nil {
		return obj.IssueStateChangeByPullRequestLinkAttributes
	}

	// all schemas are nil
	return nil
}
