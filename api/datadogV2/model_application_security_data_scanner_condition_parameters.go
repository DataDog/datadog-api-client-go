// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ApplicationSecurityDataScannerConditionParameters The parameters of an API data scanner condition. `regex` is required by the `match_regex`
// and `match_regex_with_checksum` operators, and `list` by the `phrase_match` and `exact_match` operators.
type ApplicationSecurityDataScannerConditionParameters struct {
	// The strings used by the `phrase_match` and `exact_match` operators.
	List []string `json:"list,omitempty"`
	// Options of an API data scanner condition.
	Options *ApplicationSecurityDataScannerConditionOptions `json:"options,omitempty"`
	// The regular expression used by the `match_regex` and `match_regex_with_checksum` operators.
	Regex *string `json:"regex,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityDataScannerConditionParameters instantiates a new ApplicationSecurityDataScannerConditionParameters object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityDataScannerConditionParameters() *ApplicationSecurityDataScannerConditionParameters {
	this := ApplicationSecurityDataScannerConditionParameters{}
	return &this
}

// NewApplicationSecurityDataScannerConditionParametersWithDefaults instantiates a new ApplicationSecurityDataScannerConditionParameters object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityDataScannerConditionParametersWithDefaults() *ApplicationSecurityDataScannerConditionParameters {
	this := ApplicationSecurityDataScannerConditionParameters{}
	return &this
}

// GetList returns the List field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerConditionParameters) GetList() []string {
	if o == nil || o.List == nil {
		var ret []string
		return ret
	}
	return o.List
}

// GetListOk returns a tuple with the List field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerConditionParameters) GetListOk() (*[]string, bool) {
	if o == nil || o.List == nil {
		return nil, false
	}
	return &o.List, true
}

// HasList returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerConditionParameters) HasList() bool {
	return o != nil && o.List != nil
}

// SetList gets a reference to the given []string and assigns it to the List field.
func (o *ApplicationSecurityDataScannerConditionParameters) SetList(v []string) {
	o.List = v
}

// GetOptions returns the Options field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerConditionParameters) GetOptions() ApplicationSecurityDataScannerConditionOptions {
	if o == nil || o.Options == nil {
		var ret ApplicationSecurityDataScannerConditionOptions
		return ret
	}
	return *o.Options
}

// GetOptionsOk returns a tuple with the Options field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerConditionParameters) GetOptionsOk() (*ApplicationSecurityDataScannerConditionOptions, bool) {
	if o == nil || o.Options == nil {
		return nil, false
	}
	return o.Options, true
}

// HasOptions returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerConditionParameters) HasOptions() bool {
	return o != nil && o.Options != nil
}

// SetOptions gets a reference to the given ApplicationSecurityDataScannerConditionOptions and assigns it to the Options field.
func (o *ApplicationSecurityDataScannerConditionParameters) SetOptions(v ApplicationSecurityDataScannerConditionOptions) {
	o.Options = &v
}

// GetRegex returns the Regex field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerConditionParameters) GetRegex() string {
	if o == nil || o.Regex == nil {
		var ret string
		return ret
	}
	return *o.Regex
}

// GetRegexOk returns a tuple with the Regex field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerConditionParameters) GetRegexOk() (*string, bool) {
	if o == nil || o.Regex == nil {
		return nil, false
	}
	return o.Regex, true
}

// HasRegex returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerConditionParameters) HasRegex() bool {
	return o != nil && o.Regex != nil
}

// SetRegex gets a reference to the given string and assigns it to the Regex field.
func (o *ApplicationSecurityDataScannerConditionParameters) SetRegex(v string) {
	o.Regex = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityDataScannerConditionParameters) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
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
func (o *ApplicationSecurityDataScannerConditionParameters) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		List    []string                                        `json:"list,omitempty"`
		Options *ApplicationSecurityDataScannerConditionOptions `json:"options,omitempty"`
		Regex   *string                                         `json:"regex,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"list", "options", "regex"})
	} else {
		return err
	}

	hasInvalidField := false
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
