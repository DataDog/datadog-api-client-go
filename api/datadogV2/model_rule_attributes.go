// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleAttributes Details of a rule.
type RuleAttributes struct {
	// The scorecard name to which this rule must belong. Use `scorecard_name` instead.
	// Deprecated
	Category *string `json:"category,omitempty"`
	// Commit of the Git repository the rule was last ingested from. Set for rules managed in Git.
	CommitSha *string `json:"commit_sha,omitempty"`
	// Creation time of the rule outcome.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// Defines if the rule is a custom rule.
	Custom *bool `json:"custom,omitempty"`
	// Explanation of the rule.
	Description *string `json:"description,omitempty"`
	// If enabled, the rule is calculated as part of the score.
	Enabled *bool `json:"enabled,omitempty"`
	// How a rule defined in a Git repository was ingested. Omitted for rules managed through the API or the UI.
	IngestionSource *string `json:"ingestion_source,omitempty"`
	// The maturity level of the rule (1, 2, or 3).
	Level *int32 `json:"level,omitempty"`
	// Time of the last rule outcome modification.
	ModifiedAt *time.Time `json:"modified_at,omitempty"`
	// Name of the rule.
	Name *string `json:"name,omitempty"`
	// Handle of the team that owns the rule. Datadog does not check that the team exists.
	Owner *string `json:"owner,omitempty"`
	// The DDSQL query that evaluates a `ddsql` rule. See `policy_definition` in the create request for the query contract.
	PolicyDefinition *string `json:"policy_definition,omitempty"`
	// How the rule is evaluated: `ddsql` for a rule evaluated by the DDSQL query in `policy_definition`, or `manual` for a rule whose outcomes come from a linked workflow or from the outcomes API.
	// Omitted for a manual rule created without a policy type. Built-in rules can return other values, such as `com.datadoghq.*` types.
	PolicyType *string `json:"policy_type,omitempty"`
	// The legacy query that filters which entities this rule applies to.
	// Read the `policy_scope` resource instead, returned in `included` on create and update, and with `include=policy_scope` on list.
	// Deprecated
	ScopeQuery *string `json:"scope_query,omitempty"`
	// The scorecard name to which this rule must belong.
	ScorecardName *string `json:"scorecard_name,omitempty"`
	// Path of the file that defines the rule in its Git repository. Set for rules managed in Git.
	SourceFilePath *string `json:"source_file_path,omitempty"`
	// ID of the Git repository that defines the rule. Set for rules managed in Git, whose policy and scope cannot be changed through the API.
	SourceRepoId *string `json:"source_repo_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRuleAttributes instantiates a new RuleAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRuleAttributes() *RuleAttributes {
	this := RuleAttributes{}
	return &this
}

// NewRuleAttributesWithDefaults instantiates a new RuleAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRuleAttributesWithDefaults() *RuleAttributes {
	this := RuleAttributes{}
	return &this
}

// GetCategory returns the Category field value if set, zero value otherwise.
// Deprecated
func (o *RuleAttributes) GetCategory() string {
	if o == nil || o.Category == nil {
		var ret string
		return ret
	}
	return *o.Category
}

// GetCategoryOk returns a tuple with the Category field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *RuleAttributes) GetCategoryOk() (*string, bool) {
	if o == nil || o.Category == nil {
		return nil, false
	}
	return o.Category, true
}

// HasCategory returns a boolean if a field has been set.
func (o *RuleAttributes) HasCategory() bool {
	return o != nil && o.Category != nil
}

// SetCategory gets a reference to the given string and assigns it to the Category field.
// Deprecated
func (o *RuleAttributes) SetCategory(v string) {
	o.Category = &v
}

// GetCommitSha returns the CommitSha field value if set, zero value otherwise.
func (o *RuleAttributes) GetCommitSha() string {
	if o == nil || o.CommitSha == nil {
		var ret string
		return ret
	}
	return *o.CommitSha
}

// GetCommitShaOk returns a tuple with the CommitSha field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetCommitShaOk() (*string, bool) {
	if o == nil || o.CommitSha == nil {
		return nil, false
	}
	return o.CommitSha, true
}

// HasCommitSha returns a boolean if a field has been set.
func (o *RuleAttributes) HasCommitSha() bool {
	return o != nil && o.CommitSha != nil
}

// SetCommitSha gets a reference to the given string and assigns it to the CommitSha field.
func (o *RuleAttributes) SetCommitSha(v string) {
	o.CommitSha = &v
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *RuleAttributes) GetCreatedAt() time.Time {
	if o == nil || o.CreatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || o.CreatedAt == nil {
		return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *RuleAttributes) HasCreatedAt() bool {
	return o != nil && o.CreatedAt != nil
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *RuleAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
}

// GetCustom returns the Custom field value if set, zero value otherwise.
func (o *RuleAttributes) GetCustom() bool {
	if o == nil || o.Custom == nil {
		var ret bool
		return ret
	}
	return *o.Custom
}

// GetCustomOk returns a tuple with the Custom field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetCustomOk() (*bool, bool) {
	if o == nil || o.Custom == nil {
		return nil, false
	}
	return o.Custom, true
}

// HasCustom returns a boolean if a field has been set.
func (o *RuleAttributes) HasCustom() bool {
	return o != nil && o.Custom != nil
}

// SetCustom gets a reference to the given bool and assigns it to the Custom field.
func (o *RuleAttributes) SetCustom(v bool) {
	o.Custom = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *RuleAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *RuleAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *RuleAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *RuleAttributes) GetEnabled() bool {
	if o == nil || o.Enabled == nil {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil || o.Enabled == nil {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *RuleAttributes) HasEnabled() bool {
	return o != nil && o.Enabled != nil
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *RuleAttributes) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetIngestionSource returns the IngestionSource field value if set, zero value otherwise.
func (o *RuleAttributes) GetIngestionSource() string {
	if o == nil || o.IngestionSource == nil {
		var ret string
		return ret
	}
	return *o.IngestionSource
}

// GetIngestionSourceOk returns a tuple with the IngestionSource field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetIngestionSourceOk() (*string, bool) {
	if o == nil || o.IngestionSource == nil {
		return nil, false
	}
	return o.IngestionSource, true
}

// HasIngestionSource returns a boolean if a field has been set.
func (o *RuleAttributes) HasIngestionSource() bool {
	return o != nil && o.IngestionSource != nil
}

// SetIngestionSource gets a reference to the given string and assigns it to the IngestionSource field.
func (o *RuleAttributes) SetIngestionSource(v string) {
	o.IngestionSource = &v
}

// GetLevel returns the Level field value if set, zero value otherwise.
func (o *RuleAttributes) GetLevel() int32 {
	if o == nil || o.Level == nil {
		var ret int32
		return ret
	}
	return *o.Level
}

// GetLevelOk returns a tuple with the Level field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetLevelOk() (*int32, bool) {
	if o == nil || o.Level == nil {
		return nil, false
	}
	return o.Level, true
}

// HasLevel returns a boolean if a field has been set.
func (o *RuleAttributes) HasLevel() bool {
	return o != nil && o.Level != nil
}

// SetLevel gets a reference to the given int32 and assigns it to the Level field.
func (o *RuleAttributes) SetLevel(v int32) {
	o.Level = &v
}

// GetModifiedAt returns the ModifiedAt field value if set, zero value otherwise.
func (o *RuleAttributes) GetModifiedAt() time.Time {
	if o == nil || o.ModifiedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil || o.ModifiedAt == nil {
		return nil, false
	}
	return o.ModifiedAt, true
}

// HasModifiedAt returns a boolean if a field has been set.
func (o *RuleAttributes) HasModifiedAt() bool {
	return o != nil && o.ModifiedAt != nil
}

// SetModifiedAt gets a reference to the given time.Time and assigns it to the ModifiedAt field.
func (o *RuleAttributes) SetModifiedAt(v time.Time) {
	o.ModifiedAt = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *RuleAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *RuleAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *RuleAttributes) SetName(v string) {
	o.Name = &v
}

// GetOwner returns the Owner field value if set, zero value otherwise.
func (o *RuleAttributes) GetOwner() string {
	if o == nil || o.Owner == nil {
		var ret string
		return ret
	}
	return *o.Owner
}

// GetOwnerOk returns a tuple with the Owner field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetOwnerOk() (*string, bool) {
	if o == nil || o.Owner == nil {
		return nil, false
	}
	return o.Owner, true
}

// HasOwner returns a boolean if a field has been set.
func (o *RuleAttributes) HasOwner() bool {
	return o != nil && o.Owner != nil
}

// SetOwner gets a reference to the given string and assigns it to the Owner field.
func (o *RuleAttributes) SetOwner(v string) {
	o.Owner = &v
}

// GetPolicyDefinition returns the PolicyDefinition field value if set, zero value otherwise.
func (o *RuleAttributes) GetPolicyDefinition() string {
	if o == nil || o.PolicyDefinition == nil {
		var ret string
		return ret
	}
	return *o.PolicyDefinition
}

// GetPolicyDefinitionOk returns a tuple with the PolicyDefinition field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetPolicyDefinitionOk() (*string, bool) {
	if o == nil || o.PolicyDefinition == nil {
		return nil, false
	}
	return o.PolicyDefinition, true
}

// HasPolicyDefinition returns a boolean if a field has been set.
func (o *RuleAttributes) HasPolicyDefinition() bool {
	return o != nil && o.PolicyDefinition != nil
}

// SetPolicyDefinition gets a reference to the given string and assigns it to the PolicyDefinition field.
func (o *RuleAttributes) SetPolicyDefinition(v string) {
	o.PolicyDefinition = &v
}

// GetPolicyType returns the PolicyType field value if set, zero value otherwise.
func (o *RuleAttributes) GetPolicyType() string {
	if o == nil || o.PolicyType == nil {
		var ret string
		return ret
	}
	return *o.PolicyType
}

// GetPolicyTypeOk returns a tuple with the PolicyType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetPolicyTypeOk() (*string, bool) {
	if o == nil || o.PolicyType == nil {
		return nil, false
	}
	return o.PolicyType, true
}

// HasPolicyType returns a boolean if a field has been set.
func (o *RuleAttributes) HasPolicyType() bool {
	return o != nil && o.PolicyType != nil
}

// SetPolicyType gets a reference to the given string and assigns it to the PolicyType field.
func (o *RuleAttributes) SetPolicyType(v string) {
	o.PolicyType = &v
}

// GetScopeQuery returns the ScopeQuery field value if set, zero value otherwise.
// Deprecated
func (o *RuleAttributes) GetScopeQuery() string {
	if o == nil || o.ScopeQuery == nil {
		var ret string
		return ret
	}
	return *o.ScopeQuery
}

// GetScopeQueryOk returns a tuple with the ScopeQuery field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *RuleAttributes) GetScopeQueryOk() (*string, bool) {
	if o == nil || o.ScopeQuery == nil {
		return nil, false
	}
	return o.ScopeQuery, true
}

// HasScopeQuery returns a boolean if a field has been set.
func (o *RuleAttributes) HasScopeQuery() bool {
	return o != nil && o.ScopeQuery != nil
}

// SetScopeQuery gets a reference to the given string and assigns it to the ScopeQuery field.
// Deprecated
func (o *RuleAttributes) SetScopeQuery(v string) {
	o.ScopeQuery = &v
}

// GetScorecardName returns the ScorecardName field value if set, zero value otherwise.
func (o *RuleAttributes) GetScorecardName() string {
	if o == nil || o.ScorecardName == nil {
		var ret string
		return ret
	}
	return *o.ScorecardName
}

// GetScorecardNameOk returns a tuple with the ScorecardName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetScorecardNameOk() (*string, bool) {
	if o == nil || o.ScorecardName == nil {
		return nil, false
	}
	return o.ScorecardName, true
}

// HasScorecardName returns a boolean if a field has been set.
func (o *RuleAttributes) HasScorecardName() bool {
	return o != nil && o.ScorecardName != nil
}

// SetScorecardName gets a reference to the given string and assigns it to the ScorecardName field.
func (o *RuleAttributes) SetScorecardName(v string) {
	o.ScorecardName = &v
}

// GetSourceFilePath returns the SourceFilePath field value if set, zero value otherwise.
func (o *RuleAttributes) GetSourceFilePath() string {
	if o == nil || o.SourceFilePath == nil {
		var ret string
		return ret
	}
	return *o.SourceFilePath
}

// GetSourceFilePathOk returns a tuple with the SourceFilePath field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetSourceFilePathOk() (*string, bool) {
	if o == nil || o.SourceFilePath == nil {
		return nil, false
	}
	return o.SourceFilePath, true
}

// HasSourceFilePath returns a boolean if a field has been set.
func (o *RuleAttributes) HasSourceFilePath() bool {
	return o != nil && o.SourceFilePath != nil
}

// SetSourceFilePath gets a reference to the given string and assigns it to the SourceFilePath field.
func (o *RuleAttributes) SetSourceFilePath(v string) {
	o.SourceFilePath = &v
}

// GetSourceRepoId returns the SourceRepoId field value if set, zero value otherwise.
func (o *RuleAttributes) GetSourceRepoId() string {
	if o == nil || o.SourceRepoId == nil {
		var ret string
		return ret
	}
	return *o.SourceRepoId
}

// GetSourceRepoIdOk returns a tuple with the SourceRepoId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributes) GetSourceRepoIdOk() (*string, bool) {
	if o == nil || o.SourceRepoId == nil {
		return nil, false
	}
	return o.SourceRepoId, true
}

// HasSourceRepoId returns a boolean if a field has been set.
func (o *RuleAttributes) HasSourceRepoId() bool {
	return o != nil && o.SourceRepoId != nil
}

// SetSourceRepoId gets a reference to the given string and assigns it to the SourceRepoId field.
func (o *RuleAttributes) SetSourceRepoId(v string) {
	o.SourceRepoId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RuleAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Category != nil {
		toSerialize["category"] = o.Category
	}
	if o.CommitSha != nil {
		toSerialize["commit_sha"] = o.CommitSha
	}
	if o.CreatedAt != nil {
		if o.CreatedAt.Nanosecond() == 0 {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.Custom != nil {
		toSerialize["custom"] = o.Custom
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.Enabled != nil {
		toSerialize["enabled"] = o.Enabled
	}
	if o.IngestionSource != nil {
		toSerialize["ingestion_source"] = o.IngestionSource
	}
	if o.Level != nil {
		toSerialize["level"] = o.Level
	}
	if o.ModifiedAt != nil {
		if o.ModifiedAt.Nanosecond() == 0 {
			toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Owner != nil {
		toSerialize["owner"] = o.Owner
	}
	if o.PolicyDefinition != nil {
		toSerialize["policy_definition"] = o.PolicyDefinition
	}
	if o.PolicyType != nil {
		toSerialize["policy_type"] = o.PolicyType
	}
	if o.ScopeQuery != nil {
		toSerialize["scope_query"] = o.ScopeQuery
	}
	if o.ScorecardName != nil {
		toSerialize["scorecard_name"] = o.ScorecardName
	}
	if o.SourceFilePath != nil {
		toSerialize["source_file_path"] = o.SourceFilePath
	}
	if o.SourceRepoId != nil {
		toSerialize["source_repo_id"] = o.SourceRepoId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RuleAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category         *string    `json:"category,omitempty"`
		CommitSha        *string    `json:"commit_sha,omitempty"`
		CreatedAt        *time.Time `json:"created_at,omitempty"`
		Custom           *bool      `json:"custom,omitempty"`
		Description      *string    `json:"description,omitempty"`
		Enabled          *bool      `json:"enabled,omitempty"`
		IngestionSource  *string    `json:"ingestion_source,omitempty"`
		Level            *int32     `json:"level,omitempty"`
		ModifiedAt       *time.Time `json:"modified_at,omitempty"`
		Name             *string    `json:"name,omitempty"`
		Owner            *string    `json:"owner,omitempty"`
		PolicyDefinition *string    `json:"policy_definition,omitempty"`
		PolicyType       *string    `json:"policy_type,omitempty"`
		ScopeQuery       *string    `json:"scope_query,omitempty"`
		ScorecardName    *string    `json:"scorecard_name,omitempty"`
		SourceFilePath   *string    `json:"source_file_path,omitempty"`
		SourceRepoId     *string    `json:"source_repo_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "commit_sha", "created_at", "custom", "description", "enabled", "ingestion_source", "level", "modified_at", "name", "owner", "policy_definition", "policy_type", "scope_query", "scorecard_name", "source_file_path", "source_repo_id"})
	} else {
		return err
	}
	o.Category = all.Category
	o.CommitSha = all.CommitSha
	o.CreatedAt = all.CreatedAt
	o.Custom = all.Custom
	o.Description = all.Description
	o.Enabled = all.Enabled
	o.IngestionSource = all.IngestionSource
	o.Level = all.Level
	o.ModifiedAt = all.ModifiedAt
	o.Name = all.Name
	o.Owner = all.Owner
	o.PolicyDefinition = all.PolicyDefinition
	o.PolicyType = all.PolicyType
	o.ScopeQuery = all.ScopeQuery
	o.ScorecardName = all.ScorecardName
	o.SourceFilePath = all.SourceFilePath
	o.SourceRepoId = all.SourceRepoId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
