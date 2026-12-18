// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentFollowUpModeMeta Follow-up routing information for the incident's organization.
type IncidentFollowUpModeMeta struct {
	// The follow-up mode for the incident's organization. `legacy` means the organization uses incident todos. `external` means it uses follow-up drafts and linked work items.
	FollowUpMode *IncidentFollowUpMode `json:"follow_up_mode,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentFollowUpModeMeta instantiates a new IncidentFollowUpModeMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentFollowUpModeMeta() *IncidentFollowUpModeMeta {
	this := IncidentFollowUpModeMeta{}
	return &this
}

// NewIncidentFollowUpModeMetaWithDefaults instantiates a new IncidentFollowUpModeMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentFollowUpModeMetaWithDefaults() *IncidentFollowUpModeMeta {
	this := IncidentFollowUpModeMeta{}
	return &this
}

// GetFollowUpMode returns the FollowUpMode field value if set, zero value otherwise.
func (o *IncidentFollowUpModeMeta) GetFollowUpMode() IncidentFollowUpMode {
	if o == nil || o.FollowUpMode == nil {
		var ret IncidentFollowUpMode
		return ret
	}
	return *o.FollowUpMode
}

// GetFollowUpModeOk returns a tuple with the FollowUpMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentFollowUpModeMeta) GetFollowUpModeOk() (*IncidentFollowUpMode, bool) {
	if o == nil || o.FollowUpMode == nil {
		return nil, false
	}
	return o.FollowUpMode, true
}

// HasFollowUpMode returns a boolean if a field has been set.
func (o *IncidentFollowUpModeMeta) HasFollowUpMode() bool {
	return o != nil && o.FollowUpMode != nil
}

// SetFollowUpMode gets a reference to the given IncidentFollowUpMode and assigns it to the FollowUpMode field.
func (o *IncidentFollowUpModeMeta) SetFollowUpMode(v IncidentFollowUpMode) {
	o.FollowUpMode = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentFollowUpModeMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.FollowUpMode != nil {
		toSerialize["follow_up_mode"] = o.FollowUpMode
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IncidentFollowUpModeMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		FollowUpMode *IncidentFollowUpMode `json:"follow_up_mode,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"follow_up_mode"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.FollowUpMode != nil && !all.FollowUpMode.IsValid() {
		hasInvalidField = true
	} else {
		o.FollowUpMode = all.FollowUpMode
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
