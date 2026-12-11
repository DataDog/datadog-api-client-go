// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ApplicationSecurityWafCustomRuleAttributes A WAF custom rule.
type ApplicationSecurityWafCustomRuleAttributes struct {
	// The action to take when the WAF custom rule blocks a request. Cannot be combined with `output`.
	Action *ApplicationSecurityWafCustomRuleAction `json:"action,omitempty"`
	// Indicates whether the WAF custom rule will block the request. A `business_logic` rule cannot be blocking.
	Blocking bool `json:"blocking"`
	// Conditions for which the WAF Custom Rule will triggers, all conditions needs to match in order for the WAF
	// rule to trigger.
	Conditions []ApplicationSecurityWafCustomRuleCondition `json:"conditions"`
	// Indicates whether the WAF custom rule is enabled.
	Enabled bool `json:"enabled"`
	// The Unix timestamp, in seconds, at which the WAF custom rule expires.
	ExpireAtSeconds *int64 `json:"expire_at_seconds,omitempty"`
	// Metadata associated with the WAF Custom Rule.
	Metadata *ApplicationSecurityWafCustomRuleMetadata `json:"metadata,omitempty"`
	// The name of the WAF custom rule. If another rule has the same name, the rule is renamed to `<name> - N`, with `N` the first number that makes the name unique.
	Name string `json:"name"`
	// What the WAF custom rule produces when it matches, instead of an action. Cannot be combined with `action`.
	Output *ApplicationSecurityWafCustomRuleOutput `json:"output,omitempty"`
	// The path glob for the WAF custom rule.
	PathGlob *string `json:"path_glob,omitempty"`
	// Per-policy settings of the WAF custom rule.
	Policies []ApplicationSecurityWafCustomRulePolicy `json:"policies,omitempty"`
	// The scope of the WAF custom rule.
	Scope []ApplicationSecurityWafCustomRuleScope `json:"scope,omitempty"`
	// Tags associated with the WAF Custom Rule. The concatenation of category and type will form the security
	// activity field associated with the traces.
	Tags ApplicationSecurityWafCustomRuleTags `json:"tags"`
	// The transformers applied to the inputs before the conditions are evaluated. At most 10.
	Transformers []ApplicationSecurityWafCustomRuleTransformer `json:"transformers,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityWafCustomRuleAttributes instantiates a new ApplicationSecurityWafCustomRuleAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityWafCustomRuleAttributes(blocking bool, conditions []ApplicationSecurityWafCustomRuleCondition, enabled bool, name string, tags ApplicationSecurityWafCustomRuleTags) *ApplicationSecurityWafCustomRuleAttributes {
	this := ApplicationSecurityWafCustomRuleAttributes{}
	this.Blocking = blocking
	this.Conditions = conditions
	this.Enabled = enabled
	this.Name = name
	this.Tags = tags
	return &this
}

// NewApplicationSecurityWafCustomRuleAttributesWithDefaults instantiates a new ApplicationSecurityWafCustomRuleAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityWafCustomRuleAttributesWithDefaults() *ApplicationSecurityWafCustomRuleAttributes {
	this := ApplicationSecurityWafCustomRuleAttributes{}
	return &this
}

// GetAction returns the Action field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetAction() ApplicationSecurityWafCustomRuleAction {
	if o == nil || o.Action == nil {
		var ret ApplicationSecurityWafCustomRuleAction
		return ret
	}
	return *o.Action
}

// GetActionOk returns a tuple with the Action field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetActionOk() (*ApplicationSecurityWafCustomRuleAction, bool) {
	if o == nil || o.Action == nil {
		return nil, false
	}
	return o.Action, true
}

// HasAction returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) HasAction() bool {
	return o != nil && o.Action != nil
}

// SetAction gets a reference to the given ApplicationSecurityWafCustomRuleAction and assigns it to the Action field.
func (o *ApplicationSecurityWafCustomRuleAttributes) SetAction(v ApplicationSecurityWafCustomRuleAction) {
	o.Action = &v
}

// GetBlocking returns the Blocking field value.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetBlocking() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Blocking
}

// GetBlockingOk returns a tuple with the Blocking field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetBlockingOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Blocking, true
}

// SetBlocking sets field value.
func (o *ApplicationSecurityWafCustomRuleAttributes) SetBlocking(v bool) {
	o.Blocking = v
}

// GetConditions returns the Conditions field value.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetConditions() []ApplicationSecurityWafCustomRuleCondition {
	if o == nil {
		var ret []ApplicationSecurityWafCustomRuleCondition
		return ret
	}
	return o.Conditions
}

// GetConditionsOk returns a tuple with the Conditions field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetConditionsOk() (*[]ApplicationSecurityWafCustomRuleCondition, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Conditions, true
}

// SetConditions sets field value.
func (o *ApplicationSecurityWafCustomRuleAttributes) SetConditions(v []ApplicationSecurityWafCustomRuleCondition) {
	o.Conditions = v
}

// GetEnabled returns the Enabled field value.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *ApplicationSecurityWafCustomRuleAttributes) SetEnabled(v bool) {
	o.Enabled = v
}

// GetExpireAtSeconds returns the ExpireAtSeconds field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetExpireAtSeconds() int64 {
	if o == nil || o.ExpireAtSeconds == nil {
		var ret int64
		return ret
	}
	return *o.ExpireAtSeconds
}

// GetExpireAtSecondsOk returns a tuple with the ExpireAtSeconds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetExpireAtSecondsOk() (*int64, bool) {
	if o == nil || o.ExpireAtSeconds == nil {
		return nil, false
	}
	return o.ExpireAtSeconds, true
}

// HasExpireAtSeconds returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) HasExpireAtSeconds() bool {
	return o != nil && o.ExpireAtSeconds != nil
}

// SetExpireAtSeconds gets a reference to the given int64 and assigns it to the ExpireAtSeconds field.
func (o *ApplicationSecurityWafCustomRuleAttributes) SetExpireAtSeconds(v int64) {
	o.ExpireAtSeconds = &v
}

// GetMetadata returns the Metadata field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetMetadata() ApplicationSecurityWafCustomRuleMetadata {
	if o == nil || o.Metadata == nil {
		var ret ApplicationSecurityWafCustomRuleMetadata
		return ret
	}
	return *o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetMetadataOk() (*ApplicationSecurityWafCustomRuleMetadata, bool) {
	if o == nil || o.Metadata == nil {
		return nil, false
	}
	return o.Metadata, true
}

// HasMetadata returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) HasMetadata() bool {
	return o != nil && o.Metadata != nil
}

// SetMetadata gets a reference to the given ApplicationSecurityWafCustomRuleMetadata and assigns it to the Metadata field.
func (o *ApplicationSecurityWafCustomRuleAttributes) SetMetadata(v ApplicationSecurityWafCustomRuleMetadata) {
	o.Metadata = &v
}

// GetName returns the Name field value.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *ApplicationSecurityWafCustomRuleAttributes) SetName(v string) {
	o.Name = v
}

// GetOutput returns the Output field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetOutput() ApplicationSecurityWafCustomRuleOutput {
	if o == nil || o.Output == nil {
		var ret ApplicationSecurityWafCustomRuleOutput
		return ret
	}
	return *o.Output
}

// GetOutputOk returns a tuple with the Output field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetOutputOk() (*ApplicationSecurityWafCustomRuleOutput, bool) {
	if o == nil || o.Output == nil {
		return nil, false
	}
	return o.Output, true
}

// HasOutput returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) HasOutput() bool {
	return o != nil && o.Output != nil
}

// SetOutput gets a reference to the given ApplicationSecurityWafCustomRuleOutput and assigns it to the Output field.
func (o *ApplicationSecurityWafCustomRuleAttributes) SetOutput(v ApplicationSecurityWafCustomRuleOutput) {
	o.Output = &v
}

// GetPathGlob returns the PathGlob field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetPathGlob() string {
	if o == nil || o.PathGlob == nil {
		var ret string
		return ret
	}
	return *o.PathGlob
}

// GetPathGlobOk returns a tuple with the PathGlob field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetPathGlobOk() (*string, bool) {
	if o == nil || o.PathGlob == nil {
		return nil, false
	}
	return o.PathGlob, true
}

// HasPathGlob returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) HasPathGlob() bool {
	return o != nil && o.PathGlob != nil
}

// SetPathGlob gets a reference to the given string and assigns it to the PathGlob field.
func (o *ApplicationSecurityWafCustomRuleAttributes) SetPathGlob(v string) {
	o.PathGlob = &v
}

// GetPolicies returns the Policies field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetPolicies() []ApplicationSecurityWafCustomRulePolicy {
	if o == nil || o.Policies == nil {
		var ret []ApplicationSecurityWafCustomRulePolicy
		return ret
	}
	return o.Policies
}

// GetPoliciesOk returns a tuple with the Policies field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetPoliciesOk() (*[]ApplicationSecurityWafCustomRulePolicy, bool) {
	if o == nil || o.Policies == nil {
		return nil, false
	}
	return &o.Policies, true
}

// HasPolicies returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) HasPolicies() bool {
	return o != nil && o.Policies != nil
}

// SetPolicies gets a reference to the given []ApplicationSecurityWafCustomRulePolicy and assigns it to the Policies field.
func (o *ApplicationSecurityWafCustomRuleAttributes) SetPolicies(v []ApplicationSecurityWafCustomRulePolicy) {
	o.Policies = v
}

// GetScope returns the Scope field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetScope() []ApplicationSecurityWafCustomRuleScope {
	if o == nil || o.Scope == nil {
		var ret []ApplicationSecurityWafCustomRuleScope
		return ret
	}
	return o.Scope
}

// GetScopeOk returns a tuple with the Scope field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetScopeOk() (*[]ApplicationSecurityWafCustomRuleScope, bool) {
	if o == nil || o.Scope == nil {
		return nil, false
	}
	return &o.Scope, true
}

// HasScope returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) HasScope() bool {
	return o != nil && o.Scope != nil
}

// SetScope gets a reference to the given []ApplicationSecurityWafCustomRuleScope and assigns it to the Scope field.
func (o *ApplicationSecurityWafCustomRuleAttributes) SetScope(v []ApplicationSecurityWafCustomRuleScope) {
	o.Scope = v
}

// GetTags returns the Tags field value.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetTags() ApplicationSecurityWafCustomRuleTags {
	if o == nil {
		var ret ApplicationSecurityWafCustomRuleTags
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetTagsOk() (*ApplicationSecurityWafCustomRuleTags, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Tags, true
}

// SetTags sets field value.
func (o *ApplicationSecurityWafCustomRuleAttributes) SetTags(v ApplicationSecurityWafCustomRuleTags) {
	o.Tags = v
}

// GetTransformers returns the Transformers field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetTransformers() []ApplicationSecurityWafCustomRuleTransformer {
	if o == nil || o.Transformers == nil {
		var ret []ApplicationSecurityWafCustomRuleTransformer
		return ret
	}
	return o.Transformers
}

// GetTransformersOk returns a tuple with the Transformers field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) GetTransformersOk() (*[]ApplicationSecurityWafCustomRuleTransformer, bool) {
	if o == nil || o.Transformers == nil {
		return nil, false
	}
	return &o.Transformers, true
}

// HasTransformers returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleAttributes) HasTransformers() bool {
	return o != nil && o.Transformers != nil
}

// SetTransformers gets a reference to the given []ApplicationSecurityWafCustomRuleTransformer and assigns it to the Transformers field.
func (o *ApplicationSecurityWafCustomRuleAttributes) SetTransformers(v []ApplicationSecurityWafCustomRuleTransformer) {
	o.Transformers = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityWafCustomRuleAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Action != nil {
		toSerialize["action"] = o.Action
	}
	toSerialize["blocking"] = o.Blocking
	toSerialize["conditions"] = o.Conditions
	toSerialize["enabled"] = o.Enabled
	if o.ExpireAtSeconds != nil {
		toSerialize["expire_at_seconds"] = o.ExpireAtSeconds
	}
	if o.Metadata != nil {
		toSerialize["metadata"] = o.Metadata
	}
	toSerialize["name"] = o.Name
	if o.Output != nil {
		toSerialize["output"] = o.Output
	}
	if o.PathGlob != nil {
		toSerialize["path_glob"] = o.PathGlob
	}
	if o.Policies != nil {
		toSerialize["policies"] = o.Policies
	}
	if o.Scope != nil {
		toSerialize["scope"] = o.Scope
	}
	toSerialize["tags"] = o.Tags
	if o.Transformers != nil {
		toSerialize["transformers"] = o.Transformers
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ApplicationSecurityWafCustomRuleAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Action          *ApplicationSecurityWafCustomRuleAction       `json:"action,omitempty"`
		Blocking        *bool                                         `json:"blocking"`
		Conditions      *[]ApplicationSecurityWafCustomRuleCondition  `json:"conditions"`
		Enabled         *bool                                         `json:"enabled"`
		ExpireAtSeconds *int64                                        `json:"expire_at_seconds,omitempty"`
		Metadata        *ApplicationSecurityWafCustomRuleMetadata     `json:"metadata,omitempty"`
		Name            *string                                       `json:"name"`
		Output          *ApplicationSecurityWafCustomRuleOutput       `json:"output,omitempty"`
		PathGlob        *string                                       `json:"path_glob,omitempty"`
		Policies        []ApplicationSecurityWafCustomRulePolicy      `json:"policies,omitempty"`
		Scope           []ApplicationSecurityWafCustomRuleScope       `json:"scope,omitempty"`
		Tags            *ApplicationSecurityWafCustomRuleTags         `json:"tags"`
		Transformers    []ApplicationSecurityWafCustomRuleTransformer `json:"transformers,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Blocking == nil {
		return fmt.Errorf("required field blocking missing")
	}
	if all.Conditions == nil {
		return fmt.Errorf("required field conditions missing")
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Tags == nil {
		return fmt.Errorf("required field tags missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"action", "blocking", "conditions", "enabled", "expire_at_seconds", "metadata", "name", "output", "path_glob", "policies", "scope", "tags", "transformers"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Action != nil && all.Action.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Action = all.Action
	o.Blocking = *all.Blocking
	o.Conditions = *all.Conditions
	o.Enabled = *all.Enabled
	o.ExpireAtSeconds = all.ExpireAtSeconds
	if all.Metadata != nil && all.Metadata.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Metadata = all.Metadata
	o.Name = *all.Name
	if all.Output != nil && all.Output.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Output = all.Output
	o.PathGlob = all.PathGlob
	o.Policies = all.Policies
	o.Scope = all.Scope
	if all.Tags.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Tags = *all.Tags
	o.Transformers = all.Transformers

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
