// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleRevisionAttributes The attributes of one revision of an IaC custom rule.
type SecurityIaCCustomRuleRevisionAttributes struct {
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
	// The creation time of the revision, in milliseconds since the Unix epoch, in UTC.
	CreatedAt int64 `json:"created_at"`
	// The UUID (universally unique identifier) of the user who stored the revision.
	CreatedById string `json:"created_by_id"`
	// The CWE (Common Weakness Enumeration) ID of the weakness that the rule detects, in the `CWE-<number>` format.
	// `null` when the revision has no CWE ID.
	CweId datadog.NullableString `json:"cwe_id"`
	// What the rule detects and why it matters.
	Description string `json:"description"`
	// `true` when this revision published the rule, so that scans ran it.
	// `false` when this revision kept the rule as a draft.
	IsPublished bool `json:"is_published"`
	// The display name of the rule.
	Name string `json:"name"`
	// The IaC (Infrastructure as Code) platform of the files that the rule scans, as stored.
	// Rules created outside this API can have a platform that custom rules don't support.
	// Scans don't run these rules, and create, update, and validate requests don't accept that platform.
	// - `ansible`: Ansible playbooks.
	// - `azure_resource_manager`: Azure Resource Manager templates. Custom rules don't support it.
	// - `buildah`: Buildah files. Custom rules don't support it.
	// - `cicd`: GitHub Actions workflows.
	// - `cloudformation`: AWS CloudFormation templates.
	// - `common`: Rules that aren't specific to one platform. Custom rules don't support it.
	// - `crossplane`: Crossplane manifests. Custom rules don't support it.
	// - `docker_compose`: Docker Compose files.
	// - `dockerfile`: Dockerfiles.
	// - `google_deployment_manager`: Google Cloud Deployment Manager templates. Custom rules don't support it.
	// - `grpc`: gRPC Protocol Buffers definitions. Custom rules don't support it.
	// - `knative`: Knative manifests. Custom rules don't support it.
	// - `kubernetes`: Kubernetes manifests.
	// - `openapi`: OpenAPI definitions. Custom rules don't support it.
	// - `pulumi`: Pulumi programs. Custom rules don't support it.
	// - `serverless_fw`: Serverless Framework files. Custom rules don't support it.
	// - `terraform`: Terraform configuration files.
	Platform SecurityIaCCustomRuleStoredPlatform `json:"platform"`
	// The cloud or service provider that the rule targets, in lowercase.
	// `null` when the revision has no provider.
	Provider datadog.NullableString `json:"provider"`
	// The Rego source of the rule, in plain text.
	RegoQuery string `json:"rego_query"`
	// The ID of the rule that the revision belongs to.
	RuleId string `json:"rule_id"`
	// An example IaC file, in plain text, that contains the misconfiguration that the rule detects.
	// `null` when the revision has no sample file.
	SampleFile datadog.NullableString `json:"sample_file"`
	// The severity of the findings that the rule reports.
	// - `critical`: The highest severity.
	// - `high`: The second highest severity.
	// - `medium`: The middle severity.
	// - `low`: The second lowest severity.
	// - `info`: The lowest severity, for informational findings.
	Severity SecurityIaCCustomRuleSeverity `json:"severity"`
	// The number of the revision, starting at `1`.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityIaCCustomRuleRevisionAttributes instantiates a new SecurityIaCCustomRuleRevisionAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityIaCCustomRuleRevisionAttributes(category SecurityIaCCustomRuleCategory, createdAt int64, createdById string, cweId datadog.NullableString, description string, isPublished bool, name string, platform SecurityIaCCustomRuleStoredPlatform, provider datadog.NullableString, regoQuery string, ruleId string, sampleFile datadog.NullableString, severity SecurityIaCCustomRuleSeverity, version int64) *SecurityIaCCustomRuleRevisionAttributes {
	this := SecurityIaCCustomRuleRevisionAttributes{}
	this.Category = category
	this.CreatedAt = createdAt
	this.CreatedById = createdById
	this.CweId = cweId
	this.Description = description
	this.IsPublished = isPublished
	this.Name = name
	this.Platform = platform
	this.Provider = provider
	this.RegoQuery = regoQuery
	this.RuleId = ruleId
	this.SampleFile = sampleFile
	this.Severity = severity
	this.Version = version
	return &this
}

// NewSecurityIaCCustomRuleRevisionAttributesWithDefaults instantiates a new SecurityIaCCustomRuleRevisionAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityIaCCustomRuleRevisionAttributesWithDefaults() *SecurityIaCCustomRuleRevisionAttributes {
	this := SecurityIaCCustomRuleRevisionAttributes{}
	return &this
}

// GetCategory returns the Category field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetCategory() SecurityIaCCustomRuleCategory {
	if o == nil {
		var ret SecurityIaCCustomRuleCategory
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetCategoryOk() (*SecurityIaCCustomRuleCategory, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetCategory(v SecurityIaCCustomRuleCategory) {
	o.Category = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetCreatedAt() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetCreatedAtOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetCreatedAt(v int64) {
	o.CreatedAt = v
}

// GetCreatedById returns the CreatedById field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetCreatedById() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CreatedById
}

// GetCreatedByIdOk returns a tuple with the CreatedById field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetCreatedByIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedById, true
}

// SetCreatedById sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetCreatedById(v string) {
	o.CreatedById = v
}

// GetCweId returns the CweId field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetCweId() string {
	if o == nil || o.CweId.Get() == nil {
		var ret string
		return ret
	}
	return *o.CweId.Get()
}

// GetCweIdOk returns a tuple with the CweId field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetCweIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.CweId.Get(), o.CweId.IsSet()
}

// SetCweId sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetCweId(v string) {
	o.CweId.Set(&v)
}

// GetDescription returns the Description field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetDescription() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Description
}

// GetDescriptionOk returns a tuple with the Description field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Description, true
}

// SetDescription sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetDescription(v string) {
	o.Description = v
}

// GetIsPublished returns the IsPublished field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetIsPublished() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsPublished
}

// GetIsPublishedOk returns a tuple with the IsPublished field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetIsPublishedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsPublished, true
}

// SetIsPublished sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetIsPublished(v bool) {
	o.IsPublished = v
}

// GetName returns the Name field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetName(v string) {
	o.Name = v
}

// GetPlatform returns the Platform field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetPlatform() SecurityIaCCustomRuleStoredPlatform {
	if o == nil {
		var ret SecurityIaCCustomRuleStoredPlatform
		return ret
	}
	return o.Platform
}

// GetPlatformOk returns a tuple with the Platform field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetPlatformOk() (*SecurityIaCCustomRuleStoredPlatform, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Platform, true
}

// SetPlatform sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetPlatform(v SecurityIaCCustomRuleStoredPlatform) {
	o.Platform = v
}

// GetProvider returns the Provider field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetProvider() string {
	if o == nil || o.Provider.Get() == nil {
		var ret string
		return ret
	}
	return *o.Provider.Get()
}

// GetProviderOk returns a tuple with the Provider field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetProviderOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Provider.Get(), o.Provider.IsSet()
}

// SetProvider sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetProvider(v string) {
	o.Provider.Set(&v)
}

// GetRegoQuery returns the RegoQuery field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetRegoQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RegoQuery
}

// GetRegoQueryOk returns a tuple with the RegoQuery field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetRegoQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RegoQuery, true
}

// SetRegoQuery sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetRegoQuery(v string) {
	o.RegoQuery = v
}

// GetRuleId returns the RuleId field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetRuleId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RuleId
}

// GetRuleIdOk returns a tuple with the RuleId field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetRuleIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleId, true
}

// SetRuleId sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetRuleId(v string) {
	o.RuleId = v
}

// GetSampleFile returns the SampleFile field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetSampleFile() string {
	if o == nil || o.SampleFile.Get() == nil {
		var ret string
		return ret
	}
	return *o.SampleFile.Get()
}

// GetSampleFileOk returns a tuple with the SampleFile field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetSampleFileOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.SampleFile.Get(), o.SampleFile.IsSet()
}

// SetSampleFile sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetSampleFile(v string) {
	o.SampleFile.Set(&v)
}

// GetSeverity returns the Severity field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetSeverity() SecurityIaCCustomRuleSeverity {
	if o == nil {
		var ret SecurityIaCCustomRuleSeverity
		return ret
	}
	return o.Severity
}

// GetSeverityOk returns a tuple with the Severity field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetSeverityOk() (*SecurityIaCCustomRuleSeverity, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Severity, true
}

// SetSeverity sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetSeverity(v SecurityIaCCustomRuleSeverity) {
	o.Severity = v
}

// GetVersion returns the Version field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleRevisionAttributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SecurityIaCCustomRuleRevisionAttributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityIaCCustomRuleRevisionAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["category"] = o.Category
	toSerialize["created_at"] = o.CreatedAt
	toSerialize["created_by_id"] = o.CreatedById
	toSerialize["cwe_id"] = o.CweId.Get()
	toSerialize["description"] = o.Description
	toSerialize["is_published"] = o.IsPublished
	toSerialize["name"] = o.Name
	toSerialize["platform"] = o.Platform
	toSerialize["provider"] = o.Provider.Get()
	toSerialize["rego_query"] = o.RegoQuery
	toSerialize["rule_id"] = o.RuleId
	toSerialize["sample_file"] = o.SampleFile.Get()
	toSerialize["severity"] = o.Severity
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityIaCCustomRuleRevisionAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category    *SecurityIaCCustomRuleCategory       `json:"category"`
		CreatedAt   *int64                               `json:"created_at"`
		CreatedById *string                              `json:"created_by_id"`
		CweId       datadog.NullableString               `json:"cwe_id"`
		Description *string                              `json:"description"`
		IsPublished *bool                                `json:"is_published"`
		Name        *string                              `json:"name"`
		Platform    *SecurityIaCCustomRuleStoredPlatform `json:"platform"`
		Provider    datadog.NullableString               `json:"provider"`
		RegoQuery   *string                              `json:"rego_query"`
		RuleId      *string                              `json:"rule_id"`
		SampleFile  datadog.NullableString               `json:"sample_file"`
		Severity    *SecurityIaCCustomRuleSeverity       `json:"severity"`
		Version     *int64                               `json:"version"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Category == nil {
		return fmt.Errorf("required field category missing")
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.CreatedById == nil {
		return fmt.Errorf("required field created_by_id missing")
	}
	if !all.CweId.IsSet() {
		return fmt.Errorf("required field cwe_id missing")
	}
	if all.Description == nil {
		return fmt.Errorf("required field description missing")
	}
	if all.IsPublished == nil {
		return fmt.Errorf("required field is_published missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Platform == nil {
		return fmt.Errorf("required field platform missing")
	}
	if !all.Provider.IsSet() {
		return fmt.Errorf("required field provider missing")
	}
	if all.RegoQuery == nil {
		return fmt.Errorf("required field rego_query missing")
	}
	if all.RuleId == nil {
		return fmt.Errorf("required field rule_id missing")
	}
	if !all.SampleFile.IsSet() {
		return fmt.Errorf("required field sample_file missing")
	}
	if all.Severity == nil {
		return fmt.Errorf("required field severity missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "created_at", "created_by_id", "cwe_id", "description", "is_published", "name", "platform", "provider", "rego_query", "rule_id", "sample_file", "severity", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Category.IsValid() {
		hasInvalidField = true
	} else {
		o.Category = *all.Category
	}
	o.CreatedAt = *all.CreatedAt
	o.CreatedById = *all.CreatedById
	o.CweId = all.CweId
	o.Description = *all.Description
	o.IsPublished = *all.IsPublished
	o.Name = *all.Name
	if !all.Platform.IsValid() {
		hasInvalidField = true
	} else {
		o.Platform = *all.Platform
	}
	o.Provider = all.Provider
	o.RegoQuery = *all.RegoQuery
	o.RuleId = *all.RuleId
	o.SampleFile = all.SampleFile
	if !all.Severity.IsValid() {
		hasInvalidField = true
	} else {
		o.Severity = *all.Severity
	}
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
