// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleValidationResultAttributes The outcome of the validation.
type SecurityIaCCustomRuleValidationResultAttributes struct {
	// The compilation and runtime errors, ordered by position. Empty when the rule is valid.
	Errors []SecurityIaCCustomRuleValidationError `json:"errors"`
	// The resources of `sample_file` that the rule detects. Empty when the request has no `sample_file`, or when the rule matches nothing.
	Findings []SecurityIaCCustomRuleValidationFinding `json:"findings"`
	// `true` when the rule compiles, and runs on `sample_file` without errors when the request has one.
	// `false` when `errors` isn't empty.
	IsValid bool `json:"is_valid"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityIaCCustomRuleValidationResultAttributes instantiates a new SecurityIaCCustomRuleValidationResultAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityIaCCustomRuleValidationResultAttributes(errors []SecurityIaCCustomRuleValidationError, findings []SecurityIaCCustomRuleValidationFinding, isValid bool) *SecurityIaCCustomRuleValidationResultAttributes {
	this := SecurityIaCCustomRuleValidationResultAttributes{}
	this.Errors = errors
	this.Findings = findings
	this.IsValid = isValid
	return &this
}

// NewSecurityIaCCustomRuleValidationResultAttributesWithDefaults instantiates a new SecurityIaCCustomRuleValidationResultAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityIaCCustomRuleValidationResultAttributesWithDefaults() *SecurityIaCCustomRuleValidationResultAttributes {
	this := SecurityIaCCustomRuleValidationResultAttributes{}
	return &this
}

// GetErrors returns the Errors field value.
func (o *SecurityIaCCustomRuleValidationResultAttributes) GetErrors() []SecurityIaCCustomRuleValidationError {
	if o == nil {
		var ret []SecurityIaCCustomRuleValidationError
		return ret
	}
	return o.Errors
}

// GetErrorsOk returns a tuple with the Errors field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationResultAttributes) GetErrorsOk() (*[]SecurityIaCCustomRuleValidationError, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Errors, true
}

// SetErrors sets field value.
func (o *SecurityIaCCustomRuleValidationResultAttributes) SetErrors(v []SecurityIaCCustomRuleValidationError) {
	o.Errors = v
}

// GetFindings returns the Findings field value.
func (o *SecurityIaCCustomRuleValidationResultAttributes) GetFindings() []SecurityIaCCustomRuleValidationFinding {
	if o == nil {
		var ret []SecurityIaCCustomRuleValidationFinding
		return ret
	}
	return o.Findings
}

// GetFindingsOk returns a tuple with the Findings field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationResultAttributes) GetFindingsOk() (*[]SecurityIaCCustomRuleValidationFinding, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Findings, true
}

// SetFindings sets field value.
func (o *SecurityIaCCustomRuleValidationResultAttributes) SetFindings(v []SecurityIaCCustomRuleValidationFinding) {
	o.Findings = v
}

// GetIsValid returns the IsValid field value.
func (o *SecurityIaCCustomRuleValidationResultAttributes) GetIsValid() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsValid
}

// GetIsValidOk returns a tuple with the IsValid field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationResultAttributes) GetIsValidOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsValid, true
}

// SetIsValid sets field value.
func (o *SecurityIaCCustomRuleValidationResultAttributes) SetIsValid(v bool) {
	o.IsValid = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityIaCCustomRuleValidationResultAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["errors"] = o.Errors
	toSerialize["findings"] = o.Findings
	toSerialize["is_valid"] = o.IsValid

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityIaCCustomRuleValidationResultAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Errors   *[]SecurityIaCCustomRuleValidationError   `json:"errors"`
		Findings *[]SecurityIaCCustomRuleValidationFinding `json:"findings"`
		IsValid  *bool                                     `json:"is_valid"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Errors == nil {
		return fmt.Errorf("required field errors missing")
	}
	if all.Findings == nil {
		return fmt.Errorf("required field findings missing")
	}
	if all.IsValid == nil {
		return fmt.Errorf("required field is_valid missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"errors", "findings", "is_valid"})
	} else {
		return err
	}
	o.Errors = *all.Errors
	o.Findings = *all.Findings
	o.IsValid = *all.IsValid

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
