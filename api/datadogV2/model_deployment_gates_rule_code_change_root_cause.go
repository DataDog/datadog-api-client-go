// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGatesRuleCodeChangeRootCause A commit in the deployed range that caused a Bits Deployment Analysis rule failure.
type DeploymentGatesRuleCodeChangeRootCause struct {
	// The commit in the deployed range that caused the failure.
	CommitSha string `json:"commit_sha"`
	// The type identifier for a code change root cause.
	Type DeploymentGatesRuleCodeChangeRootCauseType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewDeploymentGatesRuleCodeChangeRootCause instantiates a new DeploymentGatesRuleCodeChangeRootCause object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDeploymentGatesRuleCodeChangeRootCause(commitSha string, typeVar DeploymentGatesRuleCodeChangeRootCauseType) *DeploymentGatesRuleCodeChangeRootCause {
	this := DeploymentGatesRuleCodeChangeRootCause{}
	this.CommitSha = commitSha
	this.Type = typeVar
	return &this
}

// NewDeploymentGatesRuleCodeChangeRootCauseWithDefaults instantiates a new DeploymentGatesRuleCodeChangeRootCause object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDeploymentGatesRuleCodeChangeRootCauseWithDefaults() *DeploymentGatesRuleCodeChangeRootCause {
	this := DeploymentGatesRuleCodeChangeRootCause{}
	return &this
}

// GetCommitSha returns the CommitSha field value.
func (o *DeploymentGatesRuleCodeChangeRootCause) GetCommitSha() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CommitSha
}

// GetCommitShaOk returns a tuple with the CommitSha field value
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleCodeChangeRootCause) GetCommitShaOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CommitSha, true
}

// SetCommitSha sets field value.
func (o *DeploymentGatesRuleCodeChangeRootCause) SetCommitSha(v string) {
	o.CommitSha = v
}

// GetType returns the Type field value.
func (o *DeploymentGatesRuleCodeChangeRootCause) GetType() DeploymentGatesRuleCodeChangeRootCauseType {
	if o == nil {
		var ret DeploymentGatesRuleCodeChangeRootCauseType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleCodeChangeRootCause) GetTypeOk() (*DeploymentGatesRuleCodeChangeRootCauseType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *DeploymentGatesRuleCodeChangeRootCause) SetType(v DeploymentGatesRuleCodeChangeRootCauseType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o DeploymentGatesRuleCodeChangeRootCause) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["commit_sha"] = o.CommitSha
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DeploymentGatesRuleCodeChangeRootCause) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CommitSha *string                                     `json:"commit_sha"`
		Type      *DeploymentGatesRuleCodeChangeRootCauseType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CommitSha == nil {
		return fmt.Errorf("required field commit_sha missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}

	hasInvalidField := false
	o.CommitSha = *all.CommitSha
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
