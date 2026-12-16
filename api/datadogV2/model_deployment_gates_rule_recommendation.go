// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGatesRuleRecommendation The follow-up action suggested for a failed Bits Deployment Analysis rule.
// Only set when a Bits Deployment Analysis rule fails, including in dry-run mode.
// Recommendations from dry-run rules or gates are informational; check both
// the rule-level and gate-level `dry_run` flags before acting on the action.
type DeploymentGatesRuleRecommendation struct {
	// The suggested follow-up action.
	// - `rollback`: Roll the deployment back.
	// - `roll_forward`: Keep the deployment and ship a fix forward.
	// - `none`: No appropriate follow-up could be identified.
	Action DeploymentGatesRuleRecommendationAction `json:"action"`
	// Why the action is recommended.
	Rationale string `json:"rationale"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewDeploymentGatesRuleRecommendation instantiates a new DeploymentGatesRuleRecommendation object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDeploymentGatesRuleRecommendation(action DeploymentGatesRuleRecommendationAction, rationale string) *DeploymentGatesRuleRecommendation {
	this := DeploymentGatesRuleRecommendation{}
	this.Action = action
	this.Rationale = rationale
	return &this
}

// NewDeploymentGatesRuleRecommendationWithDefaults instantiates a new DeploymentGatesRuleRecommendation object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDeploymentGatesRuleRecommendationWithDefaults() *DeploymentGatesRuleRecommendation {
	this := DeploymentGatesRuleRecommendation{}
	return &this
}

// GetAction returns the Action field value.
func (o *DeploymentGatesRuleRecommendation) GetAction() DeploymentGatesRuleRecommendationAction {
	if o == nil {
		var ret DeploymentGatesRuleRecommendationAction
		return ret
	}
	return o.Action
}

// GetActionOk returns a tuple with the Action field value
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleRecommendation) GetActionOk() (*DeploymentGatesRuleRecommendationAction, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Action, true
}

// SetAction sets field value.
func (o *DeploymentGatesRuleRecommendation) SetAction(v DeploymentGatesRuleRecommendationAction) {
	o.Action = v
}

// GetRationale returns the Rationale field value.
func (o *DeploymentGatesRuleRecommendation) GetRationale() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Rationale
}

// GetRationaleOk returns a tuple with the Rationale field value
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleRecommendation) GetRationaleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Rationale, true
}

// SetRationale sets field value.
func (o *DeploymentGatesRuleRecommendation) SetRationale(v string) {
	o.Rationale = v
}

// MarshalJSON serializes the struct using spec logic.
func (o DeploymentGatesRuleRecommendation) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["action"] = o.Action
	toSerialize["rationale"] = o.Rationale

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DeploymentGatesRuleRecommendation) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Action    *DeploymentGatesRuleRecommendationAction `json:"action"`
		Rationale *string                                  `json:"rationale"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Action == nil {
		return fmt.Errorf("required field action missing")
	}
	if all.Rationale == nil {
		return fmt.Errorf("required field rationale missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"action", "rationale"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Action.IsValid() {
		hasInvalidField = true
	} else {
		o.Action = *all.Action
	}
	o.Rationale = *all.Rationale

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
