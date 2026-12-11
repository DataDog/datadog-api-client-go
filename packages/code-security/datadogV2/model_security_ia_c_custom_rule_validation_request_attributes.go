// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleValidationRequestAttributes The rule to validate.
type SecurityIaCCustomRuleValidationRequestAttributes struct {
	// The IaC (Infrastructure as Code) platform of the files that the rule scans.
	// - `ansible`: Ansible playbooks.
	// - `cicd`: GitHub Actions workflows.
	// - `cloudformation`: AWS CloudFormation templates.
	// - `docker_compose`: Docker Compose files.
	// - `dockerfile`: Dockerfiles.
	// - `kubernetes`: Kubernetes manifests.
	// - `terraform`: Terraform configuration files.
	//
	// List operations filter on it with `filter[platform]=terraform`.
	Platform SecurityIaCCustomRulePlatform `json:"platform"`
	// The Rego source of the rule, in plain text, at most 75,000 bytes in UTF-8.
	RegoQuery string `json:"rego_query"`
	// An IaC file to run the rule on, in plain text, at most 75,000 bytes in UTF-8. Omit it to only compile the rule.
	SampleFile *string `json:"sample_file,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityIaCCustomRuleValidationRequestAttributes instantiates a new SecurityIaCCustomRuleValidationRequestAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityIaCCustomRuleValidationRequestAttributes(platform SecurityIaCCustomRulePlatform, regoQuery string) *SecurityIaCCustomRuleValidationRequestAttributes {
	this := SecurityIaCCustomRuleValidationRequestAttributes{}
	this.Platform = platform
	this.RegoQuery = regoQuery
	return &this
}

// NewSecurityIaCCustomRuleValidationRequestAttributesWithDefaults instantiates a new SecurityIaCCustomRuleValidationRequestAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityIaCCustomRuleValidationRequestAttributesWithDefaults() *SecurityIaCCustomRuleValidationRequestAttributes {
	this := SecurityIaCCustomRuleValidationRequestAttributes{}
	return &this
}

// GetPlatform returns the Platform field value.
func (o *SecurityIaCCustomRuleValidationRequestAttributes) GetPlatform() SecurityIaCCustomRulePlatform {
	if o == nil {
		var ret SecurityIaCCustomRulePlatform
		return ret
	}
	return o.Platform
}

// GetPlatformOk returns a tuple with the Platform field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationRequestAttributes) GetPlatformOk() (*SecurityIaCCustomRulePlatform, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Platform, true
}

// SetPlatform sets field value.
func (o *SecurityIaCCustomRuleValidationRequestAttributes) SetPlatform(v SecurityIaCCustomRulePlatform) {
	o.Platform = v
}

// GetRegoQuery returns the RegoQuery field value.
func (o *SecurityIaCCustomRuleValidationRequestAttributes) GetRegoQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RegoQuery
}

// GetRegoQueryOk returns a tuple with the RegoQuery field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationRequestAttributes) GetRegoQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RegoQuery, true
}

// SetRegoQuery sets field value.
func (o *SecurityIaCCustomRuleValidationRequestAttributes) SetRegoQuery(v string) {
	o.RegoQuery = v
}

// GetSampleFile returns the SampleFile field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleValidationRequestAttributes) GetSampleFile() string {
	if o == nil || o.SampleFile == nil {
		var ret string
		return ret
	}
	return *o.SampleFile
}

// GetSampleFileOk returns a tuple with the SampleFile field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationRequestAttributes) GetSampleFileOk() (*string, bool) {
	if o == nil || o.SampleFile == nil {
		return nil, false
	}
	return o.SampleFile, true
}

// HasSampleFile returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleValidationRequestAttributes) HasSampleFile() bool {
	return o != nil && o.SampleFile != nil
}

// SetSampleFile gets a reference to the given string and assigns it to the SampleFile field.
func (o *SecurityIaCCustomRuleValidationRequestAttributes) SetSampleFile(v string) {
	o.SampleFile = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityIaCCustomRuleValidationRequestAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["platform"] = o.Platform
	toSerialize["rego_query"] = o.RegoQuery
	if o.SampleFile != nil {
		toSerialize["sample_file"] = o.SampleFile
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityIaCCustomRuleValidationRequestAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Platform   *SecurityIaCCustomRulePlatform `json:"platform"`
		RegoQuery  *string                        `json:"rego_query"`
		SampleFile *string                        `json:"sample_file,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Platform == nil {
		return fmt.Errorf("required field platform missing")
	}
	if all.RegoQuery == nil {
		return fmt.Errorf("required field rego_query missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"platform", "rego_query", "sample_file"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Platform.IsValid() {
		hasInvalidField = true
	} else {
		o.Platform = *all.Platform
	}
	o.RegoQuery = *all.RegoQuery
	o.SampleFile = all.SampleFile

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
