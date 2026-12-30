// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleAttributesRequest Attributes for creating or updating a rule. Server-managed fields (created_at, modified_at, custom) are excluded.
// Set the scorecard with one of `scorecard_id` or `scorecard_name`. When both are sent, `scorecard_id` is used.
// For a rule defined in a Git repository (`source_repo_id` or `source_file_path` is set), an update ignores the policy and scope fields and changes only the other attributes.
type RuleAttributesRequest struct {
	// The scorecard name to which this rule must belong. Use `scorecard_name` instead.
	// Deprecated
	Category *string `json:"category,omitempty"`
	// Explanation of the rule.
	Description *string `json:"description,omitempty"`
	// If enabled, the rule is calculated as part of the score.
	Enabled *bool `json:"enabled,omitempty"`
	// The maturity level of the rule (1, 2, or 3).
	Level *int32 `json:"level,omitempty"`
	// Name of the rule. Must be unique in the organization; a duplicate name returns 400.
	Name *string `json:"name,omitempty"`
	// Handle of the team that owns the rule. Datadog does not check that the team exists.
	Owner *string `json:"owner,omitempty"`
	// The DDSQL query that evaluates the rule, required when `policy_type` is `ddsql`.
	// The query must be a single `SELECT` statement that returns these string columns. Other columns are ignored.
	// - `entity_kind`: the kind of the entity, for example `service`.
	// - `entity_key`: the name of the entity, for example `my-service`. Together with `entity_kind`, it must form a valid entity reference.
	// - `state`: `pass`, `fail`, or `skip`. The column must be able to produce both `pass` and `fail`, for example with `CASE WHEN ... THEN 'pass' ELSE 'fail' END AS state`.
	//
	// An entity can appear in several rows only with the same state, and the query can return at most 100,000 entities. The query cannot use common table expressions (`WITH`) or set operations (`UNION`, `INTERSECT`, `EXCEPT`).
	// It can read these tables: `dd.services`, `dd.queues`, `dd.datastores`, `dd.systems`, `dd.teams`, `dd.monitors`, `dd.monitor_groups`, `dd.service_level_objectives`, `dd.service_deployments`, `dd.logs`, `dd.oncall_units`, and `dd.services_to_oncall_units`. Some organizations can also read infrastructure tables.
	// The entities the rule applies to are the ones the query returns: put the entity filter in the query's `WHERE` clause rather than in `policy_scope`.
	//
	// Datadog runs the query when the rule is saved. A query that reads data the user cannot access returns 403. An invalid query returns 400, and the error in the raw response body has one of these values in its `code` field: `timeout`, `invalid_syntax`, `result_too_large`, `cte_not_allowed`, `set_operation_not_allowed`, `unsupported_table`, `invalid_state_definition`, `missing_columns`, `invalid_state`, or `invalid_entity`.
	//
	// Examples:
	// - Services with a deployment recorded in `dd.service_deployments` pass: `SELECT 'service' AS entity_kind, service.name AS entity_key, CASE WHEN service.name IN (SELECT service_name FROM dd.service_deployments) THEN 'pass' ELSE 'fail' END AS state FROM dd.services AS service WHERE service.is_archived = FALSE`
	// - Services with at least one contact pass: `SELECT 'service' AS entity_kind, s.name AS entity_key, CASE WHEN BOOL_OR(contact IS NOT NULL) THEN 'pass' ELSE 'fail' END AS state FROM dd.services AS s LEFT JOIN json_array_elements(s.contacts) AS contact ON true WHERE s.is_archived = FALSE GROUP BY s.name`
	PolicyDefinition *string `json:"policy_definition,omitempty"`
	// The entities a rule or campaign applies to, as one entity query per kind. Replaces `scope_query` on rules and `entity_scope` on campaigns; do not send both.
	PolicyScope *ScorecardPolicyScope `json:"policy_scope,omitempty"`
	// How the rule is evaluated. `ddsql` evaluates the DDSQL query in `policy_definition`. `manual` takes its outcomes from a linked workflow or from the outcomes API, and must be sent without `policy_definition`.
	// `policy_type` and `policy_definition` go together: send both for a `ddsql` rule, and an invalid query returns 400.
	// On create, only `ddsql` is accepted. To create a manual rule, omit `policy_type` and `policy_definition`.
	// On update, omitting both keeps the stored policy, and `manual` removes the DDSQL query.
	PolicyType *RulePolicyType `json:"policy_type,omitempty"`
	// The legacy query that filters which entities this rule applies to. Use `policy_scope` instead. Do not send both.
	// Deprecated
	ScopeQuery *string `json:"scope_query,omitempty"`
	// ID of an existing scorecard the rule belongs to. An unknown ID returns 400.
	ScorecardId *string `json:"scorecard_id,omitempty"`
	// Name of the scorecard the rule belongs to. The scorecard is created if no scorecard has this name. A scorecard is deleted when its last rule is deleted.
	ScorecardName *string `json:"scorecard_name,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRuleAttributesRequest instantiates a new RuleAttributesRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRuleAttributesRequest() *RuleAttributesRequest {
	this := RuleAttributesRequest{}
	var enabled bool = true
	this.Enabled = &enabled
	return &this
}

// NewRuleAttributesRequestWithDefaults instantiates a new RuleAttributesRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRuleAttributesRequestWithDefaults() *RuleAttributesRequest {
	this := RuleAttributesRequest{}
	var enabled bool = true
	this.Enabled = &enabled
	return &this
}

// GetCategory returns the Category field value if set, zero value otherwise.
// Deprecated
func (o *RuleAttributesRequest) GetCategory() string {
	if o == nil || o.Category == nil {
		var ret string
		return ret
	}
	return *o.Category
}

// GetCategoryOk returns a tuple with the Category field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *RuleAttributesRequest) GetCategoryOk() (*string, bool) {
	if o == nil || o.Category == nil {
		return nil, false
	}
	return o.Category, true
}

// HasCategory returns a boolean if a field has been set.
func (o *RuleAttributesRequest) HasCategory() bool {
	return o != nil && o.Category != nil
}

// SetCategory gets a reference to the given string and assigns it to the Category field.
// Deprecated
func (o *RuleAttributesRequest) SetCategory(v string) {
	o.Category = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *RuleAttributesRequest) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributesRequest) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *RuleAttributesRequest) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *RuleAttributesRequest) SetDescription(v string) {
	o.Description = &v
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *RuleAttributesRequest) GetEnabled() bool {
	if o == nil || o.Enabled == nil {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributesRequest) GetEnabledOk() (*bool, bool) {
	if o == nil || o.Enabled == nil {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *RuleAttributesRequest) HasEnabled() bool {
	return o != nil && o.Enabled != nil
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *RuleAttributesRequest) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetLevel returns the Level field value if set, zero value otherwise.
func (o *RuleAttributesRequest) GetLevel() int32 {
	if o == nil || o.Level == nil {
		var ret int32
		return ret
	}
	return *o.Level
}

// GetLevelOk returns a tuple with the Level field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributesRequest) GetLevelOk() (*int32, bool) {
	if o == nil || o.Level == nil {
		return nil, false
	}
	return o.Level, true
}

// HasLevel returns a boolean if a field has been set.
func (o *RuleAttributesRequest) HasLevel() bool {
	return o != nil && o.Level != nil
}

// SetLevel gets a reference to the given int32 and assigns it to the Level field.
func (o *RuleAttributesRequest) SetLevel(v int32) {
	o.Level = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *RuleAttributesRequest) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributesRequest) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *RuleAttributesRequest) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *RuleAttributesRequest) SetName(v string) {
	o.Name = &v
}

// GetOwner returns the Owner field value if set, zero value otherwise.
func (o *RuleAttributesRequest) GetOwner() string {
	if o == nil || o.Owner == nil {
		var ret string
		return ret
	}
	return *o.Owner
}

// GetOwnerOk returns a tuple with the Owner field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributesRequest) GetOwnerOk() (*string, bool) {
	if o == nil || o.Owner == nil {
		return nil, false
	}
	return o.Owner, true
}

// HasOwner returns a boolean if a field has been set.
func (o *RuleAttributesRequest) HasOwner() bool {
	return o != nil && o.Owner != nil
}

// SetOwner gets a reference to the given string and assigns it to the Owner field.
func (o *RuleAttributesRequest) SetOwner(v string) {
	o.Owner = &v
}

// GetPolicyDefinition returns the PolicyDefinition field value if set, zero value otherwise.
func (o *RuleAttributesRequest) GetPolicyDefinition() string {
	if o == nil || o.PolicyDefinition == nil {
		var ret string
		return ret
	}
	return *o.PolicyDefinition
}

// GetPolicyDefinitionOk returns a tuple with the PolicyDefinition field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributesRequest) GetPolicyDefinitionOk() (*string, bool) {
	if o == nil || o.PolicyDefinition == nil {
		return nil, false
	}
	return o.PolicyDefinition, true
}

// HasPolicyDefinition returns a boolean if a field has been set.
func (o *RuleAttributesRequest) HasPolicyDefinition() bool {
	return o != nil && o.PolicyDefinition != nil
}

// SetPolicyDefinition gets a reference to the given string and assigns it to the PolicyDefinition field.
func (o *RuleAttributesRequest) SetPolicyDefinition(v string) {
	o.PolicyDefinition = &v
}

// GetPolicyScope returns the PolicyScope field value if set, zero value otherwise.
func (o *RuleAttributesRequest) GetPolicyScope() ScorecardPolicyScope {
	if o == nil || o.PolicyScope == nil {
		var ret ScorecardPolicyScope
		return ret
	}
	return *o.PolicyScope
}

// GetPolicyScopeOk returns a tuple with the PolicyScope field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributesRequest) GetPolicyScopeOk() (*ScorecardPolicyScope, bool) {
	if o == nil || o.PolicyScope == nil {
		return nil, false
	}
	return o.PolicyScope, true
}

// HasPolicyScope returns a boolean if a field has been set.
func (o *RuleAttributesRequest) HasPolicyScope() bool {
	return o != nil && o.PolicyScope != nil
}

// SetPolicyScope gets a reference to the given ScorecardPolicyScope and assigns it to the PolicyScope field.
func (o *RuleAttributesRequest) SetPolicyScope(v ScorecardPolicyScope) {
	o.PolicyScope = &v
}

// GetPolicyType returns the PolicyType field value if set, zero value otherwise.
func (o *RuleAttributesRequest) GetPolicyType() RulePolicyType {
	if o == nil || o.PolicyType == nil {
		var ret RulePolicyType
		return ret
	}
	return *o.PolicyType
}

// GetPolicyTypeOk returns a tuple with the PolicyType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributesRequest) GetPolicyTypeOk() (*RulePolicyType, bool) {
	if o == nil || o.PolicyType == nil {
		return nil, false
	}
	return o.PolicyType, true
}

// HasPolicyType returns a boolean if a field has been set.
func (o *RuleAttributesRequest) HasPolicyType() bool {
	return o != nil && o.PolicyType != nil
}

// SetPolicyType gets a reference to the given RulePolicyType and assigns it to the PolicyType field.
func (o *RuleAttributesRequest) SetPolicyType(v RulePolicyType) {
	o.PolicyType = &v
}

// GetScopeQuery returns the ScopeQuery field value if set, zero value otherwise.
// Deprecated
func (o *RuleAttributesRequest) GetScopeQuery() string {
	if o == nil || o.ScopeQuery == nil {
		var ret string
		return ret
	}
	return *o.ScopeQuery
}

// GetScopeQueryOk returns a tuple with the ScopeQuery field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *RuleAttributesRequest) GetScopeQueryOk() (*string, bool) {
	if o == nil || o.ScopeQuery == nil {
		return nil, false
	}
	return o.ScopeQuery, true
}

// HasScopeQuery returns a boolean if a field has been set.
func (o *RuleAttributesRequest) HasScopeQuery() bool {
	return o != nil && o.ScopeQuery != nil
}

// SetScopeQuery gets a reference to the given string and assigns it to the ScopeQuery field.
// Deprecated
func (o *RuleAttributesRequest) SetScopeQuery(v string) {
	o.ScopeQuery = &v
}

// GetScorecardId returns the ScorecardId field value if set, zero value otherwise.
func (o *RuleAttributesRequest) GetScorecardId() string {
	if o == nil || o.ScorecardId == nil {
		var ret string
		return ret
	}
	return *o.ScorecardId
}

// GetScorecardIdOk returns a tuple with the ScorecardId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributesRequest) GetScorecardIdOk() (*string, bool) {
	if o == nil || o.ScorecardId == nil {
		return nil, false
	}
	return o.ScorecardId, true
}

// HasScorecardId returns a boolean if a field has been set.
func (o *RuleAttributesRequest) HasScorecardId() bool {
	return o != nil && o.ScorecardId != nil
}

// SetScorecardId gets a reference to the given string and assigns it to the ScorecardId field.
func (o *RuleAttributesRequest) SetScorecardId(v string) {
	o.ScorecardId = &v
}

// GetScorecardName returns the ScorecardName field value if set, zero value otherwise.
func (o *RuleAttributesRequest) GetScorecardName() string {
	if o == nil || o.ScorecardName == nil {
		var ret string
		return ret
	}
	return *o.ScorecardName
}

// GetScorecardNameOk returns a tuple with the ScorecardName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleAttributesRequest) GetScorecardNameOk() (*string, bool) {
	if o == nil || o.ScorecardName == nil {
		return nil, false
	}
	return o.ScorecardName, true
}

// HasScorecardName returns a boolean if a field has been set.
func (o *RuleAttributesRequest) HasScorecardName() bool {
	return o != nil && o.ScorecardName != nil
}

// SetScorecardName gets a reference to the given string and assigns it to the ScorecardName field.
func (o *RuleAttributesRequest) SetScorecardName(v string) {
	o.ScorecardName = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RuleAttributesRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Category != nil {
		toSerialize["category"] = o.Category
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.Enabled != nil {
		toSerialize["enabled"] = o.Enabled
	}
	if o.Level != nil {
		toSerialize["level"] = o.Level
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
	if o.PolicyScope != nil {
		toSerialize["policy_scope"] = o.PolicyScope
	}
	if o.PolicyType != nil {
		toSerialize["policy_type"] = o.PolicyType
	}
	if o.ScopeQuery != nil {
		toSerialize["scope_query"] = o.ScopeQuery
	}
	if o.ScorecardId != nil {
		toSerialize["scorecard_id"] = o.ScorecardId
	}
	if o.ScorecardName != nil {
		toSerialize["scorecard_name"] = o.ScorecardName
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RuleAttributesRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category         *string               `json:"category,omitempty"`
		Description      *string               `json:"description,omitempty"`
		Enabled          *bool                 `json:"enabled,omitempty"`
		Level            *int32                `json:"level,omitempty"`
		Name             *string               `json:"name,omitempty"`
		Owner            *string               `json:"owner,omitempty"`
		PolicyDefinition *string               `json:"policy_definition,omitempty"`
		PolicyScope      *ScorecardPolicyScope `json:"policy_scope,omitempty"`
		PolicyType       *RulePolicyType       `json:"policy_type,omitempty"`
		ScopeQuery       *string               `json:"scope_query,omitempty"`
		ScorecardId      *string               `json:"scorecard_id,omitempty"`
		ScorecardName    *string               `json:"scorecard_name,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "description", "enabled", "level", "name", "owner", "policy_definition", "policy_scope", "policy_type", "scope_query", "scorecard_id", "scorecard_name"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Category = all.Category
	o.Description = all.Description
	o.Enabled = all.Enabled
	o.Level = all.Level
	o.Name = all.Name
	o.Owner = all.Owner
	o.PolicyDefinition = all.PolicyDefinition
	if all.PolicyScope != nil && all.PolicyScope.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.PolicyScope = all.PolicyScope
	if all.PolicyType != nil && !all.PolicyType.IsValid() {
		hasInvalidField = true
	} else {
		o.PolicyType = all.PolicyType
	}
	o.ScopeQuery = all.ScopeQuery
	o.ScorecardId = all.ScorecardId
	o.ScorecardName = all.ScorecardName

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
