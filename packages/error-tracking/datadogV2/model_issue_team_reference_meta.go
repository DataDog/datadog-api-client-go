// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueTeamReferenceMeta Details of the team's ownership of the issue.
type IssueTeamReferenceMeta struct {
	// Why the team owns the issue: `manual` when a user added it, `codeowners` from the repository's CODEOWNERS file,
	// or `attribute` from the `team` attribute of the issue's errors.
	Reason IssueTeamOwnershipReason `json:"reason"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueTeamReferenceMeta instantiates a new IssueTeamReferenceMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueTeamReferenceMeta(reason IssueTeamOwnershipReason) *IssueTeamReferenceMeta {
	this := IssueTeamReferenceMeta{}
	this.Reason = reason
	return &this
}

// NewIssueTeamReferenceMetaWithDefaults instantiates a new IssueTeamReferenceMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueTeamReferenceMetaWithDefaults() *IssueTeamReferenceMeta {
	this := IssueTeamReferenceMeta{}
	return &this
}

// GetReason returns the Reason field value.
func (o *IssueTeamReferenceMeta) GetReason() IssueTeamOwnershipReason {
	if o == nil {
		var ret IssueTeamOwnershipReason
		return ret
	}
	return o.Reason
}

// GetReasonOk returns a tuple with the Reason field value
// and a boolean to check if the value has been set.
func (o *IssueTeamReferenceMeta) GetReasonOk() (*IssueTeamOwnershipReason, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Reason, true
}

// SetReason sets field value.
func (o *IssueTeamReferenceMeta) SetReason(v IssueTeamOwnershipReason) {
	o.Reason = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueTeamReferenceMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["reason"] = o.Reason

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueTeamReferenceMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Reason *IssueTeamOwnershipReason `json:"reason"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Reason == nil {
		return fmt.Errorf("required field reason missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"reason"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Reason.IsValid() {
		hasInvalidField = true
	} else {
		o.Reason = *all.Reason
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
