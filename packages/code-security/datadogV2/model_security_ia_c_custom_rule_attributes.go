// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleAttributes The attributes of an IaC custom rule, from its current revision.
type SecurityIaCCustomRuleAttributes struct {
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
	// The creation time of the rule, in milliseconds since the Unix epoch, in UTC.
	CreatedAt int64 `json:"created_at"`
	// The UUID (universally unique identifier) of the user who created the rule.
	CreatedById string `json:"created_by_id"`
	// The CWE (Common Weakness Enumeration) ID of the weakness that the rule detects, in the `CWE-<number>` format.
	// `null` when the rule has no CWE ID.
	CweId datadog.NullableString `json:"cwe_id"`
	// What the rule detects and why it matters, at most 10,000 bytes in UTF-8.
	// Search it with `filter[query]`.
	Description string `json:"description"`
	// `true` when scans run the rule.
	// `false` when the rule is a draft, which scans skip.
	// Filter with `filter[is_published]=true`.
	IsPublished bool `json:"is_published"`
	// The creation time of the current revision, in milliseconds since the Unix epoch, in UTC.
	ModifiedAt int64 `json:"modified_at"`
	// The UUID of the user who stored the current revision.
	ModifiedById string `json:"modified_by_id"`
	// The display name of the rule, between 1 and 60 bytes in UTF-8.
	// Search it with `filter[query]`.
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
	// The cloud or service provider that the rule targets, in lowercase, for example `aws`.
	// `null` when the rule has no provider.
	// Filter with `filter[provider]=aws`.
	Provider datadog.NullableString `json:"provider"`
	// The Rego source of the rule, in plain text.
	RegoQuery string `json:"rego_query"`
	// An example IaC file, in plain text, that contains the misconfiguration that the rule detects.
	// `null` when the rule has no sample file.
	SampleFile datadog.NullableString `json:"sample_file"`
	// The severity of the findings that the rule reports.
	// - `critical`: The highest severity.
	// - `high`: The second highest severity.
	// - `medium`: The middle severity.
	// - `low`: The second lowest severity.
	// - `info`: The lowest severity, for informational findings.
	Severity SecurityIaCCustomRuleSeverity `json:"severity"`
	// The number of the current revision, starting at `1`.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityIaCCustomRuleAttributes instantiates a new SecurityIaCCustomRuleAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityIaCCustomRuleAttributes(category SecurityIaCCustomRuleCategory, createdAt int64, createdById string, cweId datadog.NullableString, description string, isPublished bool, modifiedAt int64, modifiedById string, name string, platform SecurityIaCCustomRuleStoredPlatform, provider datadog.NullableString, regoQuery string, sampleFile datadog.NullableString, severity SecurityIaCCustomRuleSeverity, version int64) *SecurityIaCCustomRuleAttributes {
	this := SecurityIaCCustomRuleAttributes{}
	this.Category = category
	this.CreatedAt = createdAt
	this.CreatedById = createdById
	this.CweId = cweId
	this.Description = description
	this.IsPublished = isPublished
	this.ModifiedAt = modifiedAt
	this.ModifiedById = modifiedById
	this.Name = name
	this.Platform = platform
	this.Provider = provider
	this.RegoQuery = regoQuery
	this.SampleFile = sampleFile
	this.Severity = severity
	this.Version = version
	return &this
}

// NewSecurityIaCCustomRuleAttributesWithDefaults instantiates a new SecurityIaCCustomRuleAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityIaCCustomRuleAttributesWithDefaults() *SecurityIaCCustomRuleAttributes {
	this := SecurityIaCCustomRuleAttributes{}
	return &this
}

// GetCategory returns the Category field value.
func (o *SecurityIaCCustomRuleAttributes) GetCategory() SecurityIaCCustomRuleCategory {
	if o == nil {
		var ret SecurityIaCCustomRuleCategory
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleAttributes) GetCategoryOk() (*SecurityIaCCustomRuleCategory, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetCategory(v SecurityIaCCustomRuleCategory) {
	o.Category = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *SecurityIaCCustomRuleAttributes) GetCreatedAt() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleAttributes) GetCreatedAtOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetCreatedAt(v int64) {
	o.CreatedAt = v
}

// GetCreatedById returns the CreatedById field value.
func (o *SecurityIaCCustomRuleAttributes) GetCreatedById() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CreatedById
}

// GetCreatedByIdOk returns a tuple with the CreatedById field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleAttributes) GetCreatedByIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedById, true
}

// SetCreatedById sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetCreatedById(v string) {
	o.CreatedById = v
}

// GetCweId returns the CweId field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityIaCCustomRuleAttributes) GetCweId() string {
	if o == nil || o.CweId.Get() == nil {
		var ret string
		return ret
	}
	return *o.CweId.Get()
}

// GetCweIdOk returns a tuple with the CweId field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityIaCCustomRuleAttributes) GetCweIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.CweId.Get(), o.CweId.IsSet()
}

// SetCweId sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetCweId(v string) {
	o.CweId.Set(&v)
}

// GetDescription returns the Description field value.
func (o *SecurityIaCCustomRuleAttributes) GetDescription() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Description
}

// GetDescriptionOk returns a tuple with the Description field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Description, true
}

// SetDescription sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetDescription(v string) {
	o.Description = v
}

// GetIsPublished returns the IsPublished field value.
func (o *SecurityIaCCustomRuleAttributes) GetIsPublished() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsPublished
}

// GetIsPublishedOk returns a tuple with the IsPublished field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleAttributes) GetIsPublishedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsPublished, true
}

// SetIsPublished sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetIsPublished(v bool) {
	o.IsPublished = v
}

// GetModifiedAt returns the ModifiedAt field value.
func (o *SecurityIaCCustomRuleAttributes) GetModifiedAt() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleAttributes) GetModifiedAtOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModifiedAt, true
}

// SetModifiedAt sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetModifiedAt(v int64) {
	o.ModifiedAt = v
}

// GetModifiedById returns the ModifiedById field value.
func (o *SecurityIaCCustomRuleAttributes) GetModifiedById() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ModifiedById
}

// GetModifiedByIdOk returns a tuple with the ModifiedById field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleAttributes) GetModifiedByIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModifiedById, true
}

// SetModifiedById sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetModifiedById(v string) {
	o.ModifiedById = v
}

// GetName returns the Name field value.
func (o *SecurityIaCCustomRuleAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetName(v string) {
	o.Name = v
}

// GetPlatform returns the Platform field value.
func (o *SecurityIaCCustomRuleAttributes) GetPlatform() SecurityIaCCustomRuleStoredPlatform {
	if o == nil {
		var ret SecurityIaCCustomRuleStoredPlatform
		return ret
	}
	return o.Platform
}

// GetPlatformOk returns a tuple with the Platform field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleAttributes) GetPlatformOk() (*SecurityIaCCustomRuleStoredPlatform, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Platform, true
}

// SetPlatform sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetPlatform(v SecurityIaCCustomRuleStoredPlatform) {
	o.Platform = v
}

// GetProvider returns the Provider field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityIaCCustomRuleAttributes) GetProvider() string {
	if o == nil || o.Provider.Get() == nil {
		var ret string
		return ret
	}
	return *o.Provider.Get()
}

// GetProviderOk returns a tuple with the Provider field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityIaCCustomRuleAttributes) GetProviderOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Provider.Get(), o.Provider.IsSet()
}

// SetProvider sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetProvider(v string) {
	o.Provider.Set(&v)
}

// GetRegoQuery returns the RegoQuery field value.
func (o *SecurityIaCCustomRuleAttributes) GetRegoQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RegoQuery
}

// GetRegoQueryOk returns a tuple with the RegoQuery field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleAttributes) GetRegoQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RegoQuery, true
}

// SetRegoQuery sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetRegoQuery(v string) {
	o.RegoQuery = v
}

// GetSampleFile returns the SampleFile field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityIaCCustomRuleAttributes) GetSampleFile() string {
	if o == nil || o.SampleFile.Get() == nil {
		var ret string
		return ret
	}
	return *o.SampleFile.Get()
}

// GetSampleFileOk returns a tuple with the SampleFile field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityIaCCustomRuleAttributes) GetSampleFileOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.SampleFile.Get(), o.SampleFile.IsSet()
}

// SetSampleFile sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetSampleFile(v string) {
	o.SampleFile.Set(&v)
}

// GetSeverity returns the Severity field value.
func (o *SecurityIaCCustomRuleAttributes) GetSeverity() SecurityIaCCustomRuleSeverity {
	if o == nil {
		var ret SecurityIaCCustomRuleSeverity
		return ret
	}
	return o.Severity
}

// GetSeverityOk returns a tuple with the Severity field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleAttributes) GetSeverityOk() (*SecurityIaCCustomRuleSeverity, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Severity, true
}

// SetSeverity sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetSeverity(v SecurityIaCCustomRuleSeverity) {
	o.Severity = v
}

// GetVersion returns the Version field value.
func (o *SecurityIaCCustomRuleAttributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleAttributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SecurityIaCCustomRuleAttributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityIaCCustomRuleAttributes) MarshalJSON() ([]byte, error) {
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
	toSerialize["modified_at"] = o.ModifiedAt
	toSerialize["modified_by_id"] = o.ModifiedById
	toSerialize["name"] = o.Name
	toSerialize["platform"] = o.Platform
	toSerialize["provider"] = o.Provider.Get()
	toSerialize["rego_query"] = o.RegoQuery
	toSerialize["sample_file"] = o.SampleFile.Get()
	toSerialize["severity"] = o.Severity
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityIaCCustomRuleAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category     *SecurityIaCCustomRuleCategory       `json:"category"`
		CreatedAt    *int64                               `json:"created_at"`
		CreatedById  *string                              `json:"created_by_id"`
		CweId        datadog.NullableString               `json:"cwe_id"`
		Description  *string                              `json:"description"`
		IsPublished  *bool                                `json:"is_published"`
		ModifiedAt   *int64                               `json:"modified_at"`
		ModifiedById *string                              `json:"modified_by_id"`
		Name         *string                              `json:"name"`
		Platform     *SecurityIaCCustomRuleStoredPlatform `json:"platform"`
		Provider     datadog.NullableString               `json:"provider"`
		RegoQuery    *string                              `json:"rego_query"`
		SampleFile   datadog.NullableString               `json:"sample_file"`
		Severity     *SecurityIaCCustomRuleSeverity       `json:"severity"`
		Version      *int64                               `json:"version"`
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
	if all.ModifiedAt == nil {
		return fmt.Errorf("required field modified_at missing")
	}
	if all.ModifiedById == nil {
		return fmt.Errorf("required field modified_by_id missing")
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
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "created_at", "created_by_id", "cwe_id", "description", "is_published", "modified_at", "modified_by_id", "name", "platform", "provider", "rego_query", "sample_file", "severity", "version"})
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
	o.ModifiedAt = *all.ModifiedAt
	o.ModifiedById = *all.ModifiedById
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
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
