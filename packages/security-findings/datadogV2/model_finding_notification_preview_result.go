// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// FindingNotificationPreviewResult The preview result for a single finding type.
type FindingNotificationPreviewResult struct {
	// The type of security finding that the notification rule applies to.
	FindingType FindingNotificationRuleFindingType `json:"finding_type"`
	// The notification status for the given finding type. `success` means a matching finding was found and the test notification was queued. `default` means no matching finding was found and a placeholder test notification was queued instead. `error` means the test notification couldn't be built or queued. A queued notification can still fail to reach its target later; the response doesn't report it.
	NotificationStatus FindingNotificationPreviewStatus `json:"notification_status"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFindingNotificationPreviewResult instantiates a new FindingNotificationPreviewResult object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFindingNotificationPreviewResult(findingType FindingNotificationRuleFindingType, notificationStatus FindingNotificationPreviewStatus) *FindingNotificationPreviewResult {
	this := FindingNotificationPreviewResult{}
	this.FindingType = findingType
	this.NotificationStatus = notificationStatus
	return &this
}

// NewFindingNotificationPreviewResultWithDefaults instantiates a new FindingNotificationPreviewResult object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFindingNotificationPreviewResultWithDefaults() *FindingNotificationPreviewResult {
	this := FindingNotificationPreviewResult{}
	return &this
}

// GetFindingType returns the FindingType field value.
func (o *FindingNotificationPreviewResult) GetFindingType() FindingNotificationRuleFindingType {
	if o == nil {
		var ret FindingNotificationRuleFindingType
		return ret
	}
	return o.FindingType
}

// GetFindingTypeOk returns a tuple with the FindingType field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationPreviewResult) GetFindingTypeOk() (*FindingNotificationRuleFindingType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FindingType, true
}

// SetFindingType sets field value.
func (o *FindingNotificationPreviewResult) SetFindingType(v FindingNotificationRuleFindingType) {
	o.FindingType = v
}

// GetNotificationStatus returns the NotificationStatus field value.
func (o *FindingNotificationPreviewResult) GetNotificationStatus() FindingNotificationPreviewStatus {
	if o == nil {
		var ret FindingNotificationPreviewStatus
		return ret
	}
	return o.NotificationStatus
}

// GetNotificationStatusOk returns a tuple with the NotificationStatus field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationPreviewResult) GetNotificationStatusOk() (*FindingNotificationPreviewStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.NotificationStatus, true
}

// SetNotificationStatus sets field value.
func (o *FindingNotificationPreviewResult) SetNotificationStatus(v FindingNotificationPreviewStatus) {
	o.NotificationStatus = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FindingNotificationPreviewResult) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["finding_type"] = o.FindingType
	toSerialize["notification_status"] = o.NotificationStatus

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FindingNotificationPreviewResult) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		FindingType        *FindingNotificationRuleFindingType `json:"finding_type"`
		NotificationStatus *FindingNotificationPreviewStatus   `json:"notification_status"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.FindingType == nil {
		return fmt.Errorf("required field finding_type missing")
	}
	if all.NotificationStatus == nil {
		return fmt.Errorf("required field notification_status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"finding_type", "notification_status"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.FindingType.IsValid() {
		hasInvalidField = true
	} else {
		o.FindingType = *all.FindingType
	}
	if !all.NotificationStatus.IsValid() {
		hasInvalidField = true
	} else {
		o.NotificationStatus = *all.NotificationStatus
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
