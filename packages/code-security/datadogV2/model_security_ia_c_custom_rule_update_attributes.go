// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleUpdateAttributes The attributes to change.
// Omitted attributes keep their current values.
type SecurityIaCCustomRuleUpdateAttributes struct {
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
	Category *SecurityIaCCustomRuleCategory `json:"category,omitempty"`
	// The CWE (Common Weakness Enumeration) ID of the weakness that the rule detects, in the `CWE-<number>` format. An empty string removes it.
	CweId *string `json:"cwe_id,omitempty"`
	// What the rule detects and why it matters, at most 10,000 bytes in UTF-8.
	Description *string `json:"description,omitempty"`
	// `true` to publish the rule, so that scans run it.
	// `false` to unpublish it, so that scans skip it.
	IsPublished *bool `json:"is_published,omitempty"`
	// The display name of the rule, between 1 and 60 bytes in UTF-8.
	Name *string `json:"name,omitempty"`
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
	Platform *SecurityIaCCustomRulePlatform `json:"platform,omitempty"`
	// The cloud or service provider that the rule targets, at most 64 bytes in UTF-8, for example `aws`. An empty string removes it.
	Provider *string `json:"provider,omitempty"`
	// The Rego source of the rule, in plain text, at most 75,000 bytes in UTF-8.
	RegoQuery *string `json:"rego_query,omitempty"`
	// An example IaC file, in plain text, at most 75,000 bytes in UTF-8. An empty string removes it.
	// It replaces all the test files of the rule.
	SampleFile *string `json:"sample_file,omitempty"`
	// The severity of the findings that the rule reports.
	// - `critical`: The highest severity.
	// - `high`: The second highest severity.
	// - `medium`: The middle severity.
	// - `low`: The second lowest severity.
	// - `info`: The lowest severity, for informational findings.
	Severity *SecurityIaCCustomRuleSeverity `json:"severity,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityIaCCustomRuleUpdateAttributes instantiates a new SecurityIaCCustomRuleUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityIaCCustomRuleUpdateAttributes() *SecurityIaCCustomRuleUpdateAttributes {
	this := SecurityIaCCustomRuleUpdateAttributes{}
	return &this
}

// NewSecurityIaCCustomRuleUpdateAttributesWithDefaults instantiates a new SecurityIaCCustomRuleUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityIaCCustomRuleUpdateAttributesWithDefaults() *SecurityIaCCustomRuleUpdateAttributes {
	this := SecurityIaCCustomRuleUpdateAttributes{}
	return &this
}

// GetCategory returns the Category field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetCategory() SecurityIaCCustomRuleCategory {
	if o == nil || o.Category == nil {
		var ret SecurityIaCCustomRuleCategory
		return ret
	}
	return *o.Category
}

// GetCategoryOk returns a tuple with the Category field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetCategoryOk() (*SecurityIaCCustomRuleCategory, bool) {
	if o == nil || o.Category == nil {
		return nil, false
	}
	return o.Category, true
}

// HasCategory returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) HasCategory() bool {
	return o != nil && o.Category != nil
}

// SetCategory gets a reference to the given SecurityIaCCustomRuleCategory and assigns it to the Category field.
func (o *SecurityIaCCustomRuleUpdateAttributes) SetCategory(v SecurityIaCCustomRuleCategory) {
	o.Category = &v
}

// GetCweId returns the CweId field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetCweId() string {
	if o == nil || o.CweId == nil {
		var ret string
		return ret
	}
	return *o.CweId
}

// GetCweIdOk returns a tuple with the CweId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetCweIdOk() (*string, bool) {
	if o == nil || o.CweId == nil {
		return nil, false
	}
	return o.CweId, true
}

// HasCweId returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) HasCweId() bool {
	return o != nil && o.CweId != nil
}

// SetCweId gets a reference to the given string and assigns it to the CweId field.
func (o *SecurityIaCCustomRuleUpdateAttributes) SetCweId(v string) {
	o.CweId = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *SecurityIaCCustomRuleUpdateAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetIsPublished returns the IsPublished field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetIsPublished() bool {
	if o == nil || o.IsPublished == nil {
		var ret bool
		return ret
	}
	return *o.IsPublished
}

// GetIsPublishedOk returns a tuple with the IsPublished field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetIsPublishedOk() (*bool, bool) {
	if o == nil || o.IsPublished == nil {
		return nil, false
	}
	return o.IsPublished, true
}

// HasIsPublished returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) HasIsPublished() bool {
	return o != nil && o.IsPublished != nil
}

// SetIsPublished gets a reference to the given bool and assigns it to the IsPublished field.
func (o *SecurityIaCCustomRuleUpdateAttributes) SetIsPublished(v bool) {
	o.IsPublished = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *SecurityIaCCustomRuleUpdateAttributes) SetName(v string) {
	o.Name = &v
}

// GetPlatform returns the Platform field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetPlatform() SecurityIaCCustomRulePlatform {
	if o == nil || o.Platform == nil {
		var ret SecurityIaCCustomRulePlatform
		return ret
	}
	return *o.Platform
}

// GetPlatformOk returns a tuple with the Platform field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetPlatformOk() (*SecurityIaCCustomRulePlatform, bool) {
	if o == nil || o.Platform == nil {
		return nil, false
	}
	return o.Platform, true
}

// HasPlatform returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) HasPlatform() bool {
	return o != nil && o.Platform != nil
}

// SetPlatform gets a reference to the given SecurityIaCCustomRulePlatform and assigns it to the Platform field.
func (o *SecurityIaCCustomRuleUpdateAttributes) SetPlatform(v SecurityIaCCustomRulePlatform) {
	o.Platform = &v
}

// GetProvider returns the Provider field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetProvider() string {
	if o == nil || o.Provider == nil {
		var ret string
		return ret
	}
	return *o.Provider
}

// GetProviderOk returns a tuple with the Provider field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetProviderOk() (*string, bool) {
	if o == nil || o.Provider == nil {
		return nil, false
	}
	return o.Provider, true
}

// HasProvider returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) HasProvider() bool {
	return o != nil && o.Provider != nil
}

// SetProvider gets a reference to the given string and assigns it to the Provider field.
func (o *SecurityIaCCustomRuleUpdateAttributes) SetProvider(v string) {
	o.Provider = &v
}

// GetRegoQuery returns the RegoQuery field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetRegoQuery() string {
	if o == nil || o.RegoQuery == nil {
		var ret string
		return ret
	}
	return *o.RegoQuery
}

// GetRegoQueryOk returns a tuple with the RegoQuery field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetRegoQueryOk() (*string, bool) {
	if o == nil || o.RegoQuery == nil {
		return nil, false
	}
	return o.RegoQuery, true
}

// HasRegoQuery returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) HasRegoQuery() bool {
	return o != nil && o.RegoQuery != nil
}

// SetRegoQuery gets a reference to the given string and assigns it to the RegoQuery field.
func (o *SecurityIaCCustomRuleUpdateAttributes) SetRegoQuery(v string) {
	o.RegoQuery = &v
}

// GetSampleFile returns the SampleFile field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetSampleFile() string {
	if o == nil || o.SampleFile == nil {
		var ret string
		return ret
	}
	return *o.SampleFile
}

// GetSampleFileOk returns a tuple with the SampleFile field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetSampleFileOk() (*string, bool) {
	if o == nil || o.SampleFile == nil {
		return nil, false
	}
	return o.SampleFile, true
}

// HasSampleFile returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) HasSampleFile() bool {
	return o != nil && o.SampleFile != nil
}

// SetSampleFile gets a reference to the given string and assigns it to the SampleFile field.
func (o *SecurityIaCCustomRuleUpdateAttributes) SetSampleFile(v string) {
	o.SampleFile = &v
}

// GetSeverity returns the Severity field value if set, zero value otherwise.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetSeverity() SecurityIaCCustomRuleSeverity {
	if o == nil || o.Severity == nil {
		var ret SecurityIaCCustomRuleSeverity
		return ret
	}
	return *o.Severity
}

// GetSeverityOk returns a tuple with the Severity field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) GetSeverityOk() (*SecurityIaCCustomRuleSeverity, bool) {
	if o == nil || o.Severity == nil {
		return nil, false
	}
	return o.Severity, true
}

// HasSeverity returns a boolean if a field has been set.
func (o *SecurityIaCCustomRuleUpdateAttributes) HasSeverity() bool {
	return o != nil && o.Severity != nil
}

// SetSeverity gets a reference to the given SecurityIaCCustomRuleSeverity and assigns it to the Severity field.
func (o *SecurityIaCCustomRuleUpdateAttributes) SetSeverity(v SecurityIaCCustomRuleSeverity) {
	o.Severity = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityIaCCustomRuleUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Category != nil {
		toSerialize["category"] = o.Category
	}
	if o.CweId != nil {
		toSerialize["cwe_id"] = o.CweId
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.IsPublished != nil {
		toSerialize["is_published"] = o.IsPublished
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Platform != nil {
		toSerialize["platform"] = o.Platform
	}
	if o.Provider != nil {
		toSerialize["provider"] = o.Provider
	}
	if o.RegoQuery != nil {
		toSerialize["rego_query"] = o.RegoQuery
	}
	if o.SampleFile != nil {
		toSerialize["sample_file"] = o.SampleFile
	}
	if o.Severity != nil {
		toSerialize["severity"] = o.Severity
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityIaCCustomRuleUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category    *SecurityIaCCustomRuleCategory `json:"category,omitempty"`
		CweId       *string                        `json:"cwe_id,omitempty"`
		Description *string                        `json:"description,omitempty"`
		IsPublished *bool                          `json:"is_published,omitempty"`
		Name        *string                        `json:"name,omitempty"`
		Platform    *SecurityIaCCustomRulePlatform `json:"platform,omitempty"`
		Provider    *string                        `json:"provider,omitempty"`
		RegoQuery   *string                        `json:"rego_query,omitempty"`
		SampleFile  *string                        `json:"sample_file,omitempty"`
		Severity    *SecurityIaCCustomRuleSeverity `json:"severity,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "cwe_id", "description", "is_published", "name", "platform", "provider", "rego_query", "sample_file", "severity"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Category != nil && !all.Category.IsValid() {
		hasInvalidField = true
	} else {
		o.Category = all.Category
	}
	o.CweId = all.CweId
	o.Description = all.Description
	o.IsPublished = all.IsPublished
	o.Name = all.Name
	if all.Platform != nil && !all.Platform.IsValid() {
		hasInvalidField = true
	} else {
		o.Platform = all.Platform
	}
	o.Provider = all.Provider
	o.RegoQuery = all.RegoQuery
	o.SampleFile = all.SampleFile
	if all.Severity != nil && !all.Severity.IsValid() {
		hasInvalidField = true
	} else {
		o.Severity = all.Severity
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
