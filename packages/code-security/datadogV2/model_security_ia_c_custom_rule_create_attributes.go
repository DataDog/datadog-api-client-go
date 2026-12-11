// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleCreateAttributes The attributes of the IaC custom rule to create.
type SecurityIaCCustomRuleCreateAttributes struct {
	// The category of the misconfiguration that the rule detects.
	// - `access_control`: Access to resources.
	// - `availability`: Resilience and uptime of resources.
	// - `backup`: Backups, snapshots, and versioning.
	// - `best_practices`: General configuration practices.
	// - `bill_of_materials`: Inventory of the components that the configuration declares.
	// - `build_process`: Build and image instructions.
	// - `encryption`: Encryption of data at rest and in transit.
	// - `insecure_configurations`: Settings that weaken security.
	// - `insecure_defaults`: Default values that weaken security.
	// - `least_privilege`: Permissions broader than the resource needs.
	// - `networking_and_firewall`: Network exposure and firewall rules.
	// - `observability`: Logging, monitoring, and auditing.
	// - `resource_management`: Resource limits and quotas.
	// - `secret_management`: Secrets and credentials in the configuration.
	// - `structure_and_semantics`: Syntax and structure of the configuration.
	// - `supply_chain`: Origin and integrity of dependencies and images.
	Category SecurityIaCCustomRuleCategory `json:"category"`
	// The CWE (Common Weakness Enumeration) ID of the weakness that the rule detects, in the `CWE-<number>` format.
	CweId *string `json:"cwe_id,omitempty"`
	// What the rule detects and why it matters, at most 10,000 bytes in UTF-8. Defaults to an empty string.
	Description *string `json:"description,omitempty"`
	// The display name of the rule, between 1 and 60 bytes in UTF-8.
	Name string `json:"name"`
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
	// The cloud or service provider that the rule targets, at most 64 bytes in UTF-8, for example `aws`. The API stores it in lowercase.
	Provider *string `json:"provider,omitempty"`
	// The Rego source of the rule, in plain text, at most 75,000 bytes in UTF-8.
	// The rule runs only if it declares `package datadog`.
	// Check it with `POST /api/v2/security/code_security/iac_custom_rules/validate` first.
	RegoQuery string `json:"rego_query"`
	// An example IaC file, in plain text, that contains the misconfiguration that the rule detects, at most 75,000 bytes in UTF-8.
	SampleFile *string `json:"sample_file,omitempty"`
	// The severity of the findings that the rule reports.
	// - `critical`: The highest severity.
	// - `high`: The second highest severity.
	// - `medium`: The middle severity.
	// - `low`: The second lowest severity.
	// - `info`: The lowest severity, for informational findings.
	Severity SecurityIaCCustomRuleSeverity `json:"severity"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityIaCCustomRuleCreateAttributes instantiates a new SecurityIaCCustomRuleCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityIaCCustomRuleCreateAttributes(category SecurityIaCCustomRuleCategory, name string, platform SecurityIaCCustomRulePlatform, regoQuery string, severity SecurityIaCCustomRuleSeverity) *SecurityIaCCustomRuleCreateAttributes {
	this := SecurityIaCCustomRuleCreateAttributes{}
	this.Category = category
	this.Name = name
	this.Platform = platform
	this.RegoQuery = regoQuery
	this.Severity = severity
	return &this
}

// NewSecurityIaCCustomRuleCreateAttributesWithDefaults instantiates a new SecurityIaCCustomRuleCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityIaCCustomRuleCreateAttributesWithDefaults() *SecurityIaCCustomRuleCreateAttributes {
	this := SecurityIaCCustomRuleCreateAttributes{}
	return &this
}

// GetCategory returns the Category field value.
func (o *SecurityIaCCustomRuleCreateAttributes) GetCategory() SecurityIaCCustomRuleCategory {
	if o == nil {
		var ret SecurityIaCCustomRuleCategory
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleCreateAttributes) GetCategoryOk() (*SecurityIaCCustomRuleCategory, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *SecurityIaCCustomRuleCreateAttributes) SetCategory(v SecurityIaCCustomRuleCategory) {
	o.Category = v
}

// GetCweId returns the CweId field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleCreateAttributes) GetCweId() string {
	if o == nil || o.CweId == nil {
		var ret string
		return ret
	}
	return *o.CweId
}

// GetCweIdOk returns a tuple with the CweId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleCreateAttributes) GetCweIdOk() (*string, bool) {
	if o == nil || o.CweId == nil {
		return nil, false
	}
	return o.CweId, true
}

// HasCweId returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleCreateAttributes) HasCweId() bool {
	return o != nil && o.CweId != nil
}

// SetCweId gets a reference to the given string and assigns it to the CweId field.
func (o *SecurityIaCCustomRuleCreateAttributes) SetCweId(v string) {
	o.CweId = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleCreateAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleCreateAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleCreateAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *SecurityIaCCustomRuleCreateAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetName returns the Name field value.
func (o *SecurityIaCCustomRuleCreateAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleCreateAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SecurityIaCCustomRuleCreateAttributes) SetName(v string) {
	o.Name = v
}

// GetPlatform returns the Platform field value.
func (o *SecurityIaCCustomRuleCreateAttributes) GetPlatform() SecurityIaCCustomRulePlatform {
	if o == nil {
		var ret SecurityIaCCustomRulePlatform
		return ret
	}
	return o.Platform
}

// GetPlatformOk returns a tuple with the Platform field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleCreateAttributes) GetPlatformOk() (*SecurityIaCCustomRulePlatform, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Platform, true
}

// SetPlatform sets field value.
func (o *SecurityIaCCustomRuleCreateAttributes) SetPlatform(v SecurityIaCCustomRulePlatform) {
	o.Platform = v
}

// GetProvider returns the Provider field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleCreateAttributes) GetProvider() string {
	if o == nil || o.Provider == nil {
		var ret string
		return ret
	}
	return *o.Provider
}

// GetProviderOk returns a tuple with the Provider field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleCreateAttributes) GetProviderOk() (*string, bool) {
	if o == nil || o.Provider == nil {
		return nil, false
	}
	return o.Provider, true
}

// HasProvider returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleCreateAttributes) HasProvider() bool {
	return o != nil && o.Provider != nil
}

// SetProvider gets a reference to the given string and assigns it to the Provider field.
func (o *SecurityIaCCustomRuleCreateAttributes) SetProvider(v string) {
	o.Provider = &v
}

// GetRegoQuery returns the RegoQuery field value.
func (o *SecurityIaCCustomRuleCreateAttributes) GetRegoQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RegoQuery
}

// GetRegoQueryOk returns a tuple with the RegoQuery field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleCreateAttributes) GetRegoQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RegoQuery, true
}

// SetRegoQuery sets field value.
func (o *SecurityIaCCustomRuleCreateAttributes) SetRegoQuery(v string) {
	o.RegoQuery = v
}

// GetSampleFile returns the SampleFile field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleCreateAttributes) GetSampleFile() string {
	if o == nil || o.SampleFile == nil {
		var ret string
		return ret
	}
	return *o.SampleFile
}

// GetSampleFileOk returns a tuple with the SampleFile field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleCreateAttributes) GetSampleFileOk() (*string, bool) {
	if o == nil || o.SampleFile == nil {
		return nil, false
	}
	return o.SampleFile, true
}

// HasSampleFile returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleCreateAttributes) HasSampleFile() bool {
	return o != nil && o.SampleFile != nil
}

// SetSampleFile gets a reference to the given string and assigns it to the SampleFile field.
func (o *SecurityIaCCustomRuleCreateAttributes) SetSampleFile(v string) {
	o.SampleFile = &v
}

// GetSeverity returns the Severity field value.
func (o *SecurityIaCCustomRuleCreateAttributes) GetSeverity() SecurityIaCCustomRuleSeverity {
	if o == nil {
		var ret SecurityIaCCustomRuleSeverity
		return ret
	}
	return o.Severity
}

// GetSeverityOk returns a tuple with the Severity field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleCreateAttributes) GetSeverityOk() (*SecurityIaCCustomRuleSeverity, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Severity, true
}

// SetSeverity sets field value.
func (o *SecurityIaCCustomRuleCreateAttributes) SetSeverity(v SecurityIaCCustomRuleSeverity) {
	o.Severity = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityIaCCustomRuleCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["category"] = o.Category
	if o.CweId != nil {
		toSerialize["cwe_id"] = o.CweId
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	toSerialize["name"] = o.Name
	toSerialize["platform"] = o.Platform
	if o.Provider != nil {
		toSerialize["provider"] = o.Provider
	}
	toSerialize["rego_query"] = o.RegoQuery
	if o.SampleFile != nil {
		toSerialize["sample_file"] = o.SampleFile
	}
	toSerialize["severity"] = o.Severity

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityIaCCustomRuleCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category    *SecurityIaCCustomRuleCategory `json:"category"`
		CweId       *string                        `json:"cwe_id,omitempty"`
		Description *string                        `json:"description,omitempty"`
		Name        *string                        `json:"name"`
		Platform    *SecurityIaCCustomRulePlatform `json:"platform"`
		Provider    *string                        `json:"provider,omitempty"`
		RegoQuery   *string                        `json:"rego_query"`
		SampleFile  *string                        `json:"sample_file,omitempty"`
		Severity    *SecurityIaCCustomRuleSeverity `json:"severity"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Category == nil {
		return fmt.Errorf("required field category missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Platform == nil {
		return fmt.Errorf("required field platform missing")
	}
	if all.RegoQuery == nil {
		return fmt.Errorf("required field rego_query missing")
	}
	if all.Severity == nil {
		return fmt.Errorf("required field severity missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "cwe_id", "description", "name", "platform", "provider", "rego_query", "sample_file", "severity"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Category.IsValid() {
		hasInvalidField = true
	} else {
		o.Category = *all.Category
	}
	o.CweId = all.CweId
	o.Description = all.Description
	o.Name = *all.Name
	if !all.Platform.IsValid() {
		hasInvalidField = true
	} else {
		o.Platform = *all.Platform
	}
	o.Provider = all.Provider
	o.RegoQuery = *all.RegoQuery
	o.SampleFile = all.SampleFile
	if !all.Severity.IsValid() {
		hasInvalidField = true
	} else {
		o.Severity = *all.Severity
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
