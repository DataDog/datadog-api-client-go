// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ApplicationSecurityWafExclusionFilterConditionParameters The parameters of an exclusion filter condition.
type ApplicationSecurityWafExclusionFilterConditionParameters struct {
	// The request inputs on which the condition is evaluated.
	Inputs []ApplicationSecurityWafExclusionFilterInput `json:"inputs"`
	// The values used by list operators such as `phrase_match`, `exact_match`, and `ip_match`.
	List []string `json:"list,omitempty"`
	// Options for the operator of this condition.
	Options *ApplicationSecurityWafCustomRuleConditionOptions `json:"options,omitempty"`
	// The regular expression used by the `match_regex` and `!match_regex` operators.
	Regex *string `json:"regex,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityWafExclusionFilterConditionParameters instantiates a new ApplicationSecurityWafExclusionFilterConditionParameters object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityWafExclusionFilterConditionParameters(inputs []ApplicationSecurityWafExclusionFilterInput) *ApplicationSecurityWafExclusionFilterConditionParameters {
	this := ApplicationSecurityWafExclusionFilterConditionParameters{}
	this.Inputs = inputs
	return &this
}

// NewApplicationSecurityWafExclusionFilterConditionParametersWithDefaults instantiates a new ApplicationSecurityWafExclusionFilterConditionParameters object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityWafExclusionFilterConditionParametersWithDefaults() *ApplicationSecurityWafExclusionFilterConditionParameters {
	this := ApplicationSecurityWafExclusionFilterConditionParameters{}
	return &this
}

// GetInputs returns the Inputs field value.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) GetInputs() []ApplicationSecurityWafExclusionFilterInput {
	if o == nil {
		var ret []ApplicationSecurityWafExclusionFilterInput
		return ret
	}
	return o.Inputs
}

// GetInputsOk returns a tuple with the Inputs field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) GetInputsOk() (*[]ApplicationSecurityWafExclusionFilterInput, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Inputs, true
}

// SetInputs sets field value.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) SetInputs(v []ApplicationSecurityWafExclusionFilterInput) {
	o.Inputs = v
}

// GetList returns the List field value if set, zero value otherwise.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) GetList() []string {
	if o == nil || o.List == nil {
		var ret []string
		return ret
	}
	return o.List
}

// GetListOk returns a tuple with the List field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) GetListOk() (*[]string, bool) {
	if o == nil || o.List == nil {
		return nil, false
	}
	return &o.List, true
}

// HasList returns a boolean if a field has been set.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) HasList() bool {
	return o != nil && o.List != nil
}

// SetList gets a reference to the given []string and assigns it to the List field.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) SetList(v []string) {
	o.List = v
}

// GetOptions returns the Options field value if set, zero value otherwise.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) GetOptions() ApplicationSecurityWafCustomRuleConditionOptions {
	if o == nil || o.Options == nil {
		var ret ApplicationSecurityWafCustomRuleConditionOptions
		return ret
	}
	return *o.Options
}

// GetOptionsOk returns a tuple with the Options field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) GetOptionsOk() (*ApplicationSecurityWafCustomRuleConditionOptions, bool) {
	if o == nil || o.Options == nil {
		return nil, false
	}
	return o.Options, true
}

// HasOptions returns a boolean if a field has been set.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) HasOptions() bool {
	return o != nil && o.Options != nil
}

// SetOptions gets a reference to the given ApplicationSecurityWafCustomRuleConditionOptions and assigns it to the Options field.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) SetOptions(v ApplicationSecurityWafCustomRuleConditionOptions) {
	o.Options = &v
}

// GetRegex returns the Regex field value if set, zero value otherwise.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) GetRegex() string {
	if o == nil || o.Regex == nil {
		var ret string
		return ret
	}
	return *o.Regex
}

// GetRegexOk returns a tuple with the Regex field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) GetRegexOk() (*string, bool) {
	if o == nil || o.Regex == nil {
		return nil, false
	}
	return o.Regex, true
}

// HasRegex returns a boolean if a field has been set.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) HasRegex() bool {
	return o != nil && o.Regex != nil
}

// SetRegex gets a reference to the given string and assigns it to the Regex field.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) SetRegex(v string) {
	o.Regex = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityWafExclusionFilterConditionParameters) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["inputs"] = o.Inputs
	if o.List != nil {
		toSerialize["list"] = o.List
	}
	if o.Options != nil {
		toSerialize["options"] = o.Options
	}
	if o.Regex != nil {
		toSerialize["regex"] = o.Regex
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ApplicationSecurityWafExclusionFilterConditionParameters) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Inputs  *[]ApplicationSecurityWafExclusionFilterInput     `json:"inputs"`
		List    []string                                          `json:"list,omitempty"`
		Options *ApplicationSecurityWafCustomRuleConditionOptions `json:"options,omitempty"`
		Regex   *string                                           `json:"regex,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Inputs == nil {
		return fmt.Errorf("required field inputs missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"inputs", "list", "options", "regex"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Inputs = *all.Inputs
	o.List = all.List
	if all.Options != nil && all.Options.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Options = all.Options
	o.Regex = all.Regex

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
