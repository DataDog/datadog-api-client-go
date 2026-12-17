// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGatesRuleInfraRootCause Failing infrastructure that caused a Bits Deployment Analysis rule failure.
type DeploymentGatesRuleInfraRootCause struct {
	// The failing infrastructure, as a Datadog tag.
	Resource string `json:"resource"`
	// The type identifier for an infrastructure root cause.
	Type DeploymentGatesRuleInfraRootCauseType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewDeploymentGatesRuleInfraRootCause instantiates a new DeploymentGatesRuleInfraRootCause object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDeploymentGatesRuleInfraRootCause(resource string, typeVar DeploymentGatesRuleInfraRootCauseType) *DeploymentGatesRuleInfraRootCause {
	this := DeploymentGatesRuleInfraRootCause{}
	this.Resource = resource
	this.Type = typeVar
	return &this
}

// NewDeploymentGatesRuleInfraRootCauseWithDefaults instantiates a new DeploymentGatesRuleInfraRootCause object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDeploymentGatesRuleInfraRootCauseWithDefaults() *DeploymentGatesRuleInfraRootCause {
	this := DeploymentGatesRuleInfraRootCause{}
	return &this
}

// GetResource returns the Resource field value.
func (o *DeploymentGatesRuleInfraRootCause) GetResource() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Resource
}

// GetResourceOk returns a tuple with the Resource field value
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleInfraRootCause) GetResourceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Resource, true
}

// SetResource sets field value.
func (o *DeploymentGatesRuleInfraRootCause) SetResource(v string) {
	o.Resource = v
}

// GetType returns the Type field value.
func (o *DeploymentGatesRuleInfraRootCause) GetType() DeploymentGatesRuleInfraRootCauseType {
	if o == nil {
		var ret DeploymentGatesRuleInfraRootCauseType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleInfraRootCause) GetTypeOk() (*DeploymentGatesRuleInfraRootCauseType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *DeploymentGatesRuleInfraRootCause) SetType(v DeploymentGatesRuleInfraRootCauseType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o DeploymentGatesRuleInfraRootCause) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["resource"] = o.Resource
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DeploymentGatesRuleInfraRootCause) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Resource *string                                `json:"resource"`
		Type     *DeploymentGatesRuleInfraRootCauseType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Resource == nil {
		return fmt.Errorf("required field resource missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}

	hasInvalidField := false
	o.Resource = *all.Resource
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
