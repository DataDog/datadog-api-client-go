// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// DeploymentGateRuleFailureEvidence Supporting evidence item for a deployment gate rule failure.
type DeploymentGateRuleFailureEvidence struct {
	// Category of the finding, such as `error_rate`.
	Category string `json:"category"`
	// Human-readable explanation of what the analysis found.
	Finding string `json:"finding"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewDeploymentGateRuleFailureEvidence instantiates a new DeploymentGateRuleFailureEvidence object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDeploymentGateRuleFailureEvidence(category string, finding string) *DeploymentGateRuleFailureEvidence {
	this := DeploymentGateRuleFailureEvidence{}
	this.Category = category
	this.Finding = finding
	return &this
}

// NewDeploymentGateRuleFailureEvidenceWithDefaults instantiates a new DeploymentGateRuleFailureEvidence object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDeploymentGateRuleFailureEvidenceWithDefaults() *DeploymentGateRuleFailureEvidence {
	this := DeploymentGateRuleFailureEvidence{}
	return &this
}

// GetCategory returns the Category field value.
func (o *DeploymentGateRuleFailureEvidence) GetCategory() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateRuleFailureEvidence) GetCategoryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *DeploymentGateRuleFailureEvidence) SetCategory(v string) {
	o.Category = v
}

// GetFinding returns the Finding field value.
func (o *DeploymentGateRuleFailureEvidence) GetFinding() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Finding
}

// GetFindingOk returns a tuple with the Finding field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateRuleFailureEvidence) GetFindingOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Finding, true
}

// SetFinding sets field value.
func (o *DeploymentGateRuleFailureEvidence) SetFinding(v string) {
	o.Finding = v
}

// MarshalJSON serializes the struct using spec logic.
func (o DeploymentGateRuleFailureEvidence) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["category"] = o.Category
	toSerialize["finding"] = o.Finding

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DeploymentGateRuleFailureEvidence) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category *string `json:"category"`
		Finding  *string `json:"finding"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Category == nil {
		return fmt.Errorf("required field category missing")
	}
	if all.Finding == nil {
		return fmt.Errorf("required field finding missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "finding"})
	} else {
		return err
	}
	o.Category = *all.Category
	o.Finding = *all.Finding

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
