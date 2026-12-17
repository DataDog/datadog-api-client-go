// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ApplicationSecurityDataScannerCondition A condition matched by an API data scanner.
type ApplicationSecurityDataScannerCondition struct {
	// The operator used to match the parameter name (`key`) or value (`value`) of an API request or response.
	// - `match_regex`: matches when the regular expression in `parameters.regex` matches.
	// - `match_regex_with_checksum`: matches when the regular expression in `parameters.regex` matches
	//   and the match also passes a checksum validation.
	// - `phrase_match`: matches when one of the phrases in `parameters.list` is found.
	// - `exact_match`: matches when the scanned string is exactly one of the strings in `parameters.list`.
	Operator ApplicationSecurityDataScannerConditionOperator `json:"operator"`
	// The parameters of an API data scanner condition. `regex` is required by the `match_regex`
	// and `match_regex_with_checksum` operators, and `list` by the `phrase_match` and `exact_match` operators.
	Parameters ApplicationSecurityDataScannerConditionParameters `json:"parameters"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityDataScannerCondition instantiates a new ApplicationSecurityDataScannerCondition object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityDataScannerCondition(operator ApplicationSecurityDataScannerConditionOperator, parameters ApplicationSecurityDataScannerConditionParameters) *ApplicationSecurityDataScannerCondition {
	this := ApplicationSecurityDataScannerCondition{}
	this.Operator = operator
	this.Parameters = parameters
	return &this
}

// NewApplicationSecurityDataScannerConditionWithDefaults instantiates a new ApplicationSecurityDataScannerCondition object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityDataScannerConditionWithDefaults() *ApplicationSecurityDataScannerCondition {
	this := ApplicationSecurityDataScannerCondition{}
	return &this
}

// GetOperator returns the Operator field value.
func (o *ApplicationSecurityDataScannerCondition) GetOperator() ApplicationSecurityDataScannerConditionOperator {
	if o == nil {
		var ret ApplicationSecurityDataScannerConditionOperator
		return ret
	}
	return o.Operator
}

// GetOperatorOk returns a tuple with the Operator field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerCondition) GetOperatorOk() (*ApplicationSecurityDataScannerConditionOperator, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Operator, true
}

// SetOperator sets field value.
func (o *ApplicationSecurityDataScannerCondition) SetOperator(v ApplicationSecurityDataScannerConditionOperator) {
	o.Operator = v
}

// GetParameters returns the Parameters field value.
func (o *ApplicationSecurityDataScannerCondition) GetParameters() ApplicationSecurityDataScannerConditionParameters {
	if o == nil {
		var ret ApplicationSecurityDataScannerConditionParameters
		return ret
	}
	return o.Parameters
}

// GetParametersOk returns a tuple with the Parameters field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerCondition) GetParametersOk() (*ApplicationSecurityDataScannerConditionParameters, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Parameters, true
}

// SetParameters sets field value.
func (o *ApplicationSecurityDataScannerCondition) SetParameters(v ApplicationSecurityDataScannerConditionParameters) {
	o.Parameters = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityDataScannerCondition) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["operator"] = o.Operator
	toSerialize["parameters"] = o.Parameters

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ApplicationSecurityDataScannerCondition) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Operator   *ApplicationSecurityDataScannerConditionOperator   `json:"operator"`
		Parameters *ApplicationSecurityDataScannerConditionParameters `json:"parameters"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Operator == nil {
		return fmt.Errorf("required field operator missing")
	}
	if all.Parameters == nil {
		return fmt.Errorf("required field parameters missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"operator", "parameters"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Operator.IsValid() {
		hasInvalidField = true
	} else {
		o.Operator = *all.Operator
	}
	if all.Parameters.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Parameters = *all.Parameters

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
