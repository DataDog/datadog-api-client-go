// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleValidationFinding A resource of the sample file that the rule detects.
type SecurityIaCCustomRuleValidationFinding struct {
	// The last line of the finding in `sample_file`, starting at `1`.
	EndLine int64 `json:"end_line"`
	// The name of the detected resource, as the rule reports it.
	ResourceName string `json:"resource_name"`
	// The type of the detected resource, as the rule reports it.
	ResourceType string `json:"resource_type"`
	// The search key that the rule reports, which locates the detected value in `sample_file`.
	SearchKey string `json:"search_key"`
	// The first line of the finding in `sample_file`, starting at `1`.
	StartLine int64 `json:"start_line"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityIaCCustomRuleValidationFinding instantiates a new SecurityIaCCustomRuleValidationFinding object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityIaCCustomRuleValidationFinding(endLine int64, resourceName string, resourceType string, searchKey string, startLine int64) *SecurityIaCCustomRuleValidationFinding {
	this := SecurityIaCCustomRuleValidationFinding{}
	this.EndLine = endLine
	this.ResourceName = resourceName
	this.ResourceType = resourceType
	this.SearchKey = searchKey
	this.StartLine = startLine
	return &this
}

// NewSecurityIaCCustomRuleValidationFindingWithDefaults instantiates a new SecurityIaCCustomRuleValidationFinding object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityIaCCustomRuleValidationFindingWithDefaults() *SecurityIaCCustomRuleValidationFinding {
	this := SecurityIaCCustomRuleValidationFinding{}
	return &this
}

// GetEndLine returns the EndLine field value.
func (o *SecurityIaCCustomRuleValidationFinding) GetEndLine() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.EndLine
}

// GetEndLineOk returns a tuple with the EndLine field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationFinding) GetEndLineOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.EndLine, true
}

// SetEndLine sets field value.
func (o *SecurityIaCCustomRuleValidationFinding) SetEndLine(v int64) {
	o.EndLine = v
}

// GetResourceName returns the ResourceName field value.
func (o *SecurityIaCCustomRuleValidationFinding) GetResourceName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ResourceName
}

// GetResourceNameOk returns a tuple with the ResourceName field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationFinding) GetResourceNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceName, true
}

// SetResourceName sets field value.
func (o *SecurityIaCCustomRuleValidationFinding) SetResourceName(v string) {
	o.ResourceName = v
}

// GetResourceType returns the ResourceType field value.
func (o *SecurityIaCCustomRuleValidationFinding) GetResourceType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ResourceType
}

// GetResourceTypeOk returns a tuple with the ResourceType field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationFinding) GetResourceTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceType, true
}

// SetResourceType sets field value.
func (o *SecurityIaCCustomRuleValidationFinding) SetResourceType(v string) {
	o.ResourceType = v
}

// GetSearchKey returns the SearchKey field value.
func (o *SecurityIaCCustomRuleValidationFinding) GetSearchKey() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.SearchKey
}

// GetSearchKeyOk returns a tuple with the SearchKey field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationFinding) GetSearchKeyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SearchKey, true
}

// SetSearchKey sets field value.
func (o *SecurityIaCCustomRuleValidationFinding) SetSearchKey(v string) {
	o.SearchKey = v
}

// GetStartLine returns the StartLine field value.
func (o *SecurityIaCCustomRuleValidationFinding) GetStartLine() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.StartLine
}

// GetStartLineOk returns a tuple with the StartLine field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationFinding) GetStartLineOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.StartLine, true
}

// SetStartLine sets field value.
func (o *SecurityIaCCustomRuleValidationFinding) SetStartLine(v int64) {
	o.StartLine = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityIaCCustomRuleValidationFinding) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["end_line"] = o.EndLine
	toSerialize["resource_name"] = o.ResourceName
	toSerialize["resource_type"] = o.ResourceType
	toSerialize["search_key"] = o.SearchKey
	toSerialize["start_line"] = o.StartLine

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityIaCCustomRuleValidationFinding) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		EndLine      *int64  `json:"end_line"`
		ResourceName *string `json:"resource_name"`
		ResourceType *string `json:"resource_type"`
		SearchKey    *string `json:"search_key"`
		StartLine    *int64  `json:"start_line"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.EndLine == nil {
		return fmt.Errorf("required field end_line missing")
	}
	if all.ResourceName == nil {
		return fmt.Errorf("required field resource_name missing")
	}
	if all.ResourceType == nil {
		return fmt.Errorf("required field resource_type missing")
	}
	if all.SearchKey == nil {
		return fmt.Errorf("required field search_key missing")
	}
	if all.StartLine == nil {
		return fmt.Errorf("required field start_line missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"end_line", "resource_name", "resource_type", "search_key", "start_line"})
	} else {
		return err
	}
	o.EndLine = *all.EndLine
	o.ResourceName = *all.ResourceName
	o.ResourceType = *all.ResourceType
	o.SearchKey = *all.SearchKey
	o.StartLine = *all.StartLine

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
