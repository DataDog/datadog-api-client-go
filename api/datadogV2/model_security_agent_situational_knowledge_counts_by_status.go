// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeCountsByStatus Counts of non-deleted situational knowledge entries grouped by status.
type SecurityAgentSituationalKnowledgeCountsByStatus struct {
	// Number of disabled situational knowledge entries.
	Disabled int64 `json:"disabled"`
	// Number of enabled situational knowledge entries.
	Enabled int64 `json:"enabled"`
	// Number of AI-suggested entries pending approval.
	PendingApproval int64 `json:"pending_approval"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSituationalKnowledgeCountsByStatus instantiates a new SecurityAgentSituationalKnowledgeCountsByStatus object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeCountsByStatus(disabled int64, enabled int64, pendingApproval int64) *SecurityAgentSituationalKnowledgeCountsByStatus {
	this := SecurityAgentSituationalKnowledgeCountsByStatus{}
	this.Disabled = disabled
	this.Enabled = enabled
	this.PendingApproval = pendingApproval
	return &this
}

// NewSecurityAgentSituationalKnowledgeCountsByStatusWithDefaults instantiates a new SecurityAgentSituationalKnowledgeCountsByStatus object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeCountsByStatusWithDefaults() *SecurityAgentSituationalKnowledgeCountsByStatus {
	this := SecurityAgentSituationalKnowledgeCountsByStatus{}
	return &this
}

// GetDisabled returns the Disabled field value.
func (o *SecurityAgentSituationalKnowledgeCountsByStatus) GetDisabled() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Disabled
}

// GetDisabledOk returns a tuple with the Disabled field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCountsByStatus) GetDisabledOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Disabled, true
}

// SetDisabled sets field value.
func (o *SecurityAgentSituationalKnowledgeCountsByStatus) SetDisabled(v int64) {
	o.Disabled = v
}

// GetEnabled returns the Enabled field value.
func (o *SecurityAgentSituationalKnowledgeCountsByStatus) GetEnabled() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCountsByStatus) GetEnabledOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *SecurityAgentSituationalKnowledgeCountsByStatus) SetEnabled(v int64) {
	o.Enabled = v
}

// GetPendingApproval returns the PendingApproval field value.
func (o *SecurityAgentSituationalKnowledgeCountsByStatus) GetPendingApproval() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.PendingApproval
}

// GetPendingApprovalOk returns a tuple with the PendingApproval field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCountsByStatus) GetPendingApprovalOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PendingApproval, true
}

// SetPendingApproval sets field value.
func (o *SecurityAgentSituationalKnowledgeCountsByStatus) SetPendingApproval(v int64) {
	o.PendingApproval = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeCountsByStatus) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["disabled"] = o.Disabled
	toSerialize["enabled"] = o.Enabled
	toSerialize["pending_approval"] = o.PendingApproval

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSituationalKnowledgeCountsByStatus) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Disabled        *int64 `json:"disabled"`
		Enabled         *int64 `json:"enabled"`
		PendingApproval *int64 `json:"pending_approval"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Disabled == nil {
		return fmt.Errorf("required field disabled missing")
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	if all.PendingApproval == nil {
		return fmt.Errorf("required field pending_approval missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"disabled", "enabled", "pending_approval"})
	} else {
		return err
	}
	o.Disabled = *all.Disabled
	o.Enabled = *all.Enabled
	o.PendingApproval = *all.PendingApproval

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
