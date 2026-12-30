// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OutcomesResponseIncludedRuleAttributes Details of a rule.
type OutcomesResponseIncludedRuleAttributes struct {
	// The scorecard name to which this rule belongs. Use `scorecard_name` instead.
	// Deprecated
	Category *string `json:"category,omitempty"`
	// Defines if the rule is a custom rule.
	Custom *bool `json:"custom,omitempty"`
	// Explanation of the rule.
	Description *string `json:"description,omitempty"`
	// If enabled, the rule is calculated as part of the score.
	Enabled *bool `json:"enabled,omitempty"`
	// The maturity level of the rule, from 1 to 3, or 0 when not set.
	Level *int32 `json:"level,omitempty"`
	// Name of the rule.
	Name *string `json:"name,omitempty"`
	// Handle of the team that owns the rule.
	Owner *string `json:"owner,omitempty"`
	// The legacy query that filters which entities this rule applies to.
	// Deprecated
	ScopeQuery *string `json:"scope_query,omitempty"`
	// The scorecard name to which this rule must belong.
	ScorecardName *string `json:"scorecard_name,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewOutcomesResponseIncludedRuleAttributes instantiates a new OutcomesResponseIncludedRuleAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOutcomesResponseIncludedRuleAttributes() *OutcomesResponseIncludedRuleAttributes {
	this := OutcomesResponseIncludedRuleAttributes{}
	return &this
}

// NewOutcomesResponseIncludedRuleAttributesWithDefaults instantiates a new OutcomesResponseIncludedRuleAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOutcomesResponseIncludedRuleAttributesWithDefaults() *OutcomesResponseIncludedRuleAttributes {
	this := OutcomesResponseIncludedRuleAttributes{}
	return &this
}

// GetCategory returns the Category field value if set, zero value otherwise.
// Deprecated
func (o *OutcomesResponseIncludedRuleAttributes) GetCategory() string {
	if o == nil || o.Category == nil {
		var ret string
		return ret
	}
	return *o.Category
}

// GetCategoryOk returns a tuple with the Category field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *OutcomesResponseIncludedRuleAttributes) GetCategoryOk() (*string, bool) {
	if o == nil || o.Category == nil {
		return nil, false
	}
	return o.Category, true
}

// HasCategory returns a boolean if a field has been set.
func (o *OutcomesResponseIncludedRuleAttributes) HasCategory() bool {
	return o != nil && o.Category != nil
}

// SetCategory gets a reference to the given string and assigns it to the Category field.
// Deprecated
func (o *OutcomesResponseIncludedRuleAttributes) SetCategory(v string) {
	o.Category = &v
}

// GetCustom returns the Custom field value if set, zero value otherwise.
func (o *OutcomesResponseIncludedRuleAttributes) GetCustom() bool {
	if o == nil || o.Custom == nil {
		var ret bool
		return ret
	}
	return *o.Custom
}

// GetCustomOk returns a tuple with the Custom field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomesResponseIncludedRuleAttributes) GetCustomOk() (*bool, bool) {
	if o == nil || o.Custom == nil {
		return nil, false
	}
	return o.Custom, true
}

// HasCustom returns a boolean if a field has been set.
func (o *OutcomesResponseIncludedRuleAttributes) HasCustom() bool {
	return o != nil && o.Custom != nil
}

// SetCustom gets a reference to the given bool and assigns it to the Custom field.
func (o *OutcomesResponseIncludedRuleAttributes) SetCustom(v bool) {
	o.Custom = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *OutcomesResponseIncludedRuleAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomesResponseIncludedRuleAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *OutcomesResponseIncludedRuleAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *OutcomesResponseIncludedRuleAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *OutcomesResponseIncludedRuleAttributes) GetEnabled() bool {
	if o == nil || o.Enabled == nil {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomesResponseIncludedRuleAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil || o.Enabled == nil {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *OutcomesResponseIncludedRuleAttributes) HasEnabled() bool {
	return o != nil && o.Enabled != nil
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *OutcomesResponseIncludedRuleAttributes) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetLevel returns the Level field value if set, zero value otherwise.
func (o *OutcomesResponseIncludedRuleAttributes) GetLevel() int32 {
	if o == nil || o.Level == nil {
		var ret int32
		return ret
	}
	return *o.Level
}

// GetLevelOk returns a tuple with the Level field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomesResponseIncludedRuleAttributes) GetLevelOk() (*int32, bool) {
	if o == nil || o.Level == nil {
		return nil, false
	}
	return o.Level, true
}

// HasLevel returns a boolean if a field has been set.
func (o *OutcomesResponseIncludedRuleAttributes) HasLevel() bool {
	return o != nil && o.Level != nil
}

// SetLevel gets a reference to the given int32 and assigns it to the Level field.
func (o *OutcomesResponseIncludedRuleAttributes) SetLevel(v int32) {
	o.Level = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *OutcomesResponseIncludedRuleAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomesResponseIncludedRuleAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *OutcomesResponseIncludedRuleAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *OutcomesResponseIncludedRuleAttributes) SetName(v string) {
	o.Name = &v
}

// GetOwner returns the Owner field value if set, zero value otherwise.
func (o *OutcomesResponseIncludedRuleAttributes) GetOwner() string {
	if o == nil || o.Owner == nil {
		var ret string
		return ret
	}
	return *o.Owner
}

// GetOwnerOk returns a tuple with the Owner field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomesResponseIncludedRuleAttributes) GetOwnerOk() (*string, bool) {
	if o == nil || o.Owner == nil {
		return nil, false
	}
	return o.Owner, true
}

// HasOwner returns a boolean if a field has been set.
func (o *OutcomesResponseIncludedRuleAttributes) HasOwner() bool {
	return o != nil && o.Owner != nil
}

// SetOwner gets a reference to the given string and assigns it to the Owner field.
func (o *OutcomesResponseIncludedRuleAttributes) SetOwner(v string) {
	o.Owner = &v
}

// GetScopeQuery returns the ScopeQuery field value if set, zero value otherwise.
// Deprecated
func (o *OutcomesResponseIncludedRuleAttributes) GetScopeQuery() string {
	if o == nil || o.ScopeQuery == nil {
		var ret string
		return ret
	}
	return *o.ScopeQuery
}

// GetScopeQueryOk returns a tuple with the ScopeQuery field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *OutcomesResponseIncludedRuleAttributes) GetScopeQueryOk() (*string, bool) {
	if o == nil || o.ScopeQuery == nil {
		return nil, false
	}
	return o.ScopeQuery, true
}

// HasScopeQuery returns a boolean if a field has been set.
func (o *OutcomesResponseIncludedRuleAttributes) HasScopeQuery() bool {
	return o != nil && o.ScopeQuery != nil
}

// SetScopeQuery gets a reference to the given string and assigns it to the ScopeQuery field.
// Deprecated
func (o *OutcomesResponseIncludedRuleAttributes) SetScopeQuery(v string) {
	o.ScopeQuery = &v
}

// GetScorecardName returns the ScorecardName field value if set, zero value otherwise.
func (o *OutcomesResponseIncludedRuleAttributes) GetScorecardName() string {
	if o == nil || o.ScorecardName == nil {
		var ret string
		return ret
	}
	return *o.ScorecardName
}

// GetScorecardNameOk returns a tuple with the ScorecardName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomesResponseIncludedRuleAttributes) GetScorecardNameOk() (*string, bool) {
	if o == nil || o.ScorecardName == nil {
		return nil, false
	}
	return o.ScorecardName, true
}

// HasScorecardName returns a boolean if a field has been set.
func (o *OutcomesResponseIncludedRuleAttributes) HasScorecardName() bool {
	return o != nil && o.ScorecardName != nil
}

// SetScorecardName gets a reference to the given string and assigns it to the ScorecardName field.
func (o *OutcomesResponseIncludedRuleAttributes) SetScorecardName(v string) {
	o.ScorecardName = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o OutcomesResponseIncludedRuleAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Category != nil {
		toSerialize["category"] = o.Category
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
	if o.Level != nil {
		toSerialize["level"] = o.Level
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Owner != nil {
		toSerialize["owner"] = o.Owner
	}
	if o.ScopeQuery != nil {
		toSerialize["scope_query"] = o.ScopeQuery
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
func (o *OutcomesResponseIncludedRuleAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category      *string `json:"category,omitempty"`
		Custom        *bool   `json:"custom,omitempty"`
		Description   *string `json:"description,omitempty"`
		Enabled       *bool   `json:"enabled,omitempty"`
		Level         *int32  `json:"level,omitempty"`
		Name          *string `json:"name,omitempty"`
		Owner         *string `json:"owner,omitempty"`
		ScopeQuery    *string `json:"scope_query,omitempty"`
		ScorecardName *string `json:"scorecard_name,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "custom", "description", "enabled", "level", "name", "owner", "scope_query", "scorecard_name"})
	} else {
		return err
	}
	o.Category = all.Category
	o.Custom = all.Custom
	o.Description = all.Description
	o.Enabled = all.Enabled
	o.Level = all.Level
	o.Name = all.Name
	o.Owner = all.Owner
	o.ScopeQuery = all.ScopeQuery
	o.ScorecardName = all.ScorecardName

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
