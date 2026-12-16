// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AiGatewayModelGroupUpdateAttributes Attributes used to update an AI Gateway model group.
type AiGatewayModelGroupUpdateAttributes struct {
	// Whether fast mode is allowed for models and routing rules in the group.
	AllowFastMode *bool `json:"allow_fast_mode,omitempty"`
	// Required when updating the default model group. Must match its current revision; a stale revision returns HTTP 409. Omit for named policies.
	ExpectedRevision *int64 `json:"expected_revision,omitempty"`
	// Time when the model group stops granting access. Stored in UTC at whole-second precision. Null removes the
	// expiry. A time in the past expires the model group immediately. Omit to leave the expiry unchanged. The
	// default model group cannot expire, so only null is accepted for it.
	ExpiresAt datadog.NullableTime `json:"expires_at,omitempty"`
	// Maximum reasoning level permitted by a model group.
	MaxReasoningLevel NullableAiGatewayNullableMaxReasoningLevel `json:"max_reasoning_level,omitempty"`
	// Individually selected model catalog IDs. Replaces visible selections and preserves saved hidden selections. Omit to preserve the complete selection; an empty array clears only visible selections. Null is invalid. Individual selections do not include future models. New selections require provider View.
	ModelIds []int64 `json:"model_ids,omitempty"`
	// Human-readable resource name.
	Name *string `json:"name,omitempty"`
	// Explicit provider selections, including current and future models. Replaces visible selections and preserves saved hidden selections. Omit to preserve the complete selection; an empty array clears only visible selections. Null is invalid. New selections require provider View.
	ProviderIds []int64 `json:"provider_ids,omitempty"`
	// Organization-unique routing rule slugs. Replaces visible route selections and preserves saved hidden selections. Omit to preserve all route selections; an empty array clears only visible selections. Null is invalid. New selections require route View.
	RoutingRuleSlugs []string `json:"routing_rule_slugs,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAiGatewayModelGroupUpdateAttributes instantiates a new AiGatewayModelGroupUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAiGatewayModelGroupUpdateAttributes() *AiGatewayModelGroupUpdateAttributes {
	this := AiGatewayModelGroupUpdateAttributes{}
	return &this
}

// NewAiGatewayModelGroupUpdateAttributesWithDefaults instantiates a new AiGatewayModelGroupUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAiGatewayModelGroupUpdateAttributesWithDefaults() *AiGatewayModelGroupUpdateAttributes {
	this := AiGatewayModelGroupUpdateAttributes{}
	return &this
}

// GetAllowFastMode returns the AllowFastMode field value if set, zero value otherwise.
func (o *AiGatewayModelGroupUpdateAttributes) GetAllowFastMode() bool {
	if o == nil || o.AllowFastMode == nil {
		var ret bool
		return ret
	}
	return *o.AllowFastMode
}

// GetAllowFastModeOk returns a tuple with the AllowFastMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupUpdateAttributes) GetAllowFastModeOk() (*bool, bool) {
	if o == nil || o.AllowFastMode == nil {
		return nil, false
	}
	return o.AllowFastMode, true
}

// HasAllowFastMode returns a boolean if a field has been set.
func (o *AiGatewayModelGroupUpdateAttributes) HasAllowFastMode() bool {
	return o != nil && o.AllowFastMode != nil
}

// SetAllowFastMode gets a reference to the given bool and assigns it to the AllowFastMode field.
func (o *AiGatewayModelGroupUpdateAttributes) SetAllowFastMode(v bool) {
	o.AllowFastMode = &v
}

// GetExpectedRevision returns the ExpectedRevision field value if set, zero value otherwise.
func (o *AiGatewayModelGroupUpdateAttributes) GetExpectedRevision() int64 {
	if o == nil || o.ExpectedRevision == nil {
		var ret int64
		return ret
	}
	return *o.ExpectedRevision
}

// GetExpectedRevisionOk returns a tuple with the ExpectedRevision field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupUpdateAttributes) GetExpectedRevisionOk() (*int64, bool) {
	if o == nil || o.ExpectedRevision == nil {
		return nil, false
	}
	return o.ExpectedRevision, true
}

// HasExpectedRevision returns a boolean if a field has been set.
func (o *AiGatewayModelGroupUpdateAttributes) HasExpectedRevision() bool {
	return o != nil && o.ExpectedRevision != nil
}

// SetExpectedRevision gets a reference to the given int64 and assigns it to the ExpectedRevision field.
func (o *AiGatewayModelGroupUpdateAttributes) SetExpectedRevision(v int64) {
	o.ExpectedRevision = &v
}

// GetExpiresAt returns the ExpiresAt field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AiGatewayModelGroupUpdateAttributes) GetExpiresAt() time.Time {
	if o == nil || o.ExpiresAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ExpiresAt.Get()
}

// GetExpiresAtOk returns a tuple with the ExpiresAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AiGatewayModelGroupUpdateAttributes) GetExpiresAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ExpiresAt.Get(), o.ExpiresAt.IsSet()
}

// HasExpiresAt returns a boolean if a field has been set.
func (o *AiGatewayModelGroupUpdateAttributes) HasExpiresAt() bool {
	return o != nil && o.ExpiresAt.IsSet()
}

// SetExpiresAt gets a reference to the given datadog.NullableTime and assigns it to the ExpiresAt field.
func (o *AiGatewayModelGroupUpdateAttributes) SetExpiresAt(v time.Time) {
	o.ExpiresAt.Set(&v)
}

// SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil.
func (o *AiGatewayModelGroupUpdateAttributes) SetExpiresAtNil() {
	o.ExpiresAt.Set(nil)
}

// UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil.
func (o *AiGatewayModelGroupUpdateAttributes) UnsetExpiresAt() {
	o.ExpiresAt.Unset()
}

// GetMaxReasoningLevel returns the MaxReasoningLevel field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AiGatewayModelGroupUpdateAttributes) GetMaxReasoningLevel() AiGatewayNullableMaxReasoningLevel {
	if o == nil || o.MaxReasoningLevel.Get() == nil {
		var ret AiGatewayNullableMaxReasoningLevel
		return ret
	}
	return *o.MaxReasoningLevel.Get()
}

// GetMaxReasoningLevelOk returns a tuple with the MaxReasoningLevel field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AiGatewayModelGroupUpdateAttributes) GetMaxReasoningLevelOk() (*AiGatewayNullableMaxReasoningLevel, bool) {
	if o == nil {
		return nil, false
	}
	return o.MaxReasoningLevel.Get(), o.MaxReasoningLevel.IsSet()
}

// HasMaxReasoningLevel returns a boolean if a field has been set.
func (o *AiGatewayModelGroupUpdateAttributes) HasMaxReasoningLevel() bool {
	return o != nil && o.MaxReasoningLevel.IsSet()
}

// SetMaxReasoningLevel gets a reference to the given NullableAiGatewayNullableMaxReasoningLevel and assigns it to the MaxReasoningLevel field.
func (o *AiGatewayModelGroupUpdateAttributes) SetMaxReasoningLevel(v AiGatewayNullableMaxReasoningLevel) {
	o.MaxReasoningLevel.Set(&v)
}

// SetMaxReasoningLevelNil sets the value for MaxReasoningLevel to be an explicit nil.
func (o *AiGatewayModelGroupUpdateAttributes) SetMaxReasoningLevelNil() {
	o.MaxReasoningLevel.Set(nil)
}

// UnsetMaxReasoningLevel ensures that no value is present for MaxReasoningLevel, not even an explicit nil.
func (o *AiGatewayModelGroupUpdateAttributes) UnsetMaxReasoningLevel() {
	o.MaxReasoningLevel.Unset()
}

// GetModelIds returns the ModelIds field value if set, zero value otherwise.
func (o *AiGatewayModelGroupUpdateAttributes) GetModelIds() []int64 {
	if o == nil || o.ModelIds == nil {
		var ret []int64
		return ret
	}
	return o.ModelIds
}

// GetModelIdsOk returns a tuple with the ModelIds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupUpdateAttributes) GetModelIdsOk() (*[]int64, bool) {
	if o == nil || o.ModelIds == nil {
		return nil, false
	}
	return &o.ModelIds, true
}

// HasModelIds returns a boolean if a field has been set.
func (o *AiGatewayModelGroupUpdateAttributes) HasModelIds() bool {
	return o != nil && o.ModelIds != nil
}

// SetModelIds gets a reference to the given []int64 and assigns it to the ModelIds field.
func (o *AiGatewayModelGroupUpdateAttributes) SetModelIds(v []int64) {
	o.ModelIds = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *AiGatewayModelGroupUpdateAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupUpdateAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *AiGatewayModelGroupUpdateAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *AiGatewayModelGroupUpdateAttributes) SetName(v string) {
	o.Name = &v
}

// GetProviderIds returns the ProviderIds field value if set, zero value otherwise.
func (o *AiGatewayModelGroupUpdateAttributes) GetProviderIds() []int64 {
	if o == nil || o.ProviderIds == nil {
		var ret []int64
		return ret
	}
	return o.ProviderIds
}

// GetProviderIdsOk returns a tuple with the ProviderIds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupUpdateAttributes) GetProviderIdsOk() (*[]int64, bool) {
	if o == nil || o.ProviderIds == nil {
		return nil, false
	}
	return &o.ProviderIds, true
}

// HasProviderIds returns a boolean if a field has been set.
func (o *AiGatewayModelGroupUpdateAttributes) HasProviderIds() bool {
	return o != nil && o.ProviderIds != nil
}

// SetProviderIds gets a reference to the given []int64 and assigns it to the ProviderIds field.
func (o *AiGatewayModelGroupUpdateAttributes) SetProviderIds(v []int64) {
	o.ProviderIds = v
}

// GetRoutingRuleSlugs returns the RoutingRuleSlugs field value if set, zero value otherwise.
func (o *AiGatewayModelGroupUpdateAttributes) GetRoutingRuleSlugs() []string {
	if o == nil || o.RoutingRuleSlugs == nil {
		var ret []string
		return ret
	}
	return o.RoutingRuleSlugs
}

// GetRoutingRuleSlugsOk returns a tuple with the RoutingRuleSlugs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupUpdateAttributes) GetRoutingRuleSlugsOk() (*[]string, bool) {
	if o == nil || o.RoutingRuleSlugs == nil {
		return nil, false
	}
	return &o.RoutingRuleSlugs, true
}

// HasRoutingRuleSlugs returns a boolean if a field has been set.
func (o *AiGatewayModelGroupUpdateAttributes) HasRoutingRuleSlugs() bool {
	return o != nil && o.RoutingRuleSlugs != nil
}

// SetRoutingRuleSlugs gets a reference to the given []string and assigns it to the RoutingRuleSlugs field.
func (o *AiGatewayModelGroupUpdateAttributes) SetRoutingRuleSlugs(v []string) {
	o.RoutingRuleSlugs = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AiGatewayModelGroupUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AllowFastMode != nil {
		toSerialize["allow_fast_mode"] = o.AllowFastMode
	}
	if o.ExpectedRevision != nil {
		toSerialize["expected_revision"] = o.ExpectedRevision
	}
	if o.ExpiresAt.IsSet() {
		toSerialize["expires_at"] = o.ExpiresAt.Get()
	}
	if o.MaxReasoningLevel.IsSet() {
		toSerialize["max_reasoning_level"] = o.MaxReasoningLevel.Get()
	}
	if o.ModelIds != nil {
		toSerialize["model_ids"] = o.ModelIds
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.ProviderIds != nil {
		toSerialize["provider_ids"] = o.ProviderIds
	}
	if o.RoutingRuleSlugs != nil {
		toSerialize["routing_rule_slugs"] = o.RoutingRuleSlugs
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AiGatewayModelGroupUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AllowFastMode     *bool                                      `json:"allow_fast_mode,omitempty"`
		ExpectedRevision  *int64                                     `json:"expected_revision,omitempty"`
		ExpiresAt         datadog.NullableTime                       `json:"expires_at,omitempty"`
		MaxReasoningLevel NullableAiGatewayNullableMaxReasoningLevel `json:"max_reasoning_level,omitempty"`
		ModelIds          []int64                                    `json:"model_ids,omitempty"`
		Name              *string                                    `json:"name,omitempty"`
		ProviderIds       []int64                                    `json:"provider_ids,omitempty"`
		RoutingRuleSlugs  []string                                   `json:"routing_rule_slugs,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"allow_fast_mode", "expected_revision", "expires_at", "max_reasoning_level", "model_ids", "name", "provider_ids", "routing_rule_slugs"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AllowFastMode = all.AllowFastMode
	o.ExpectedRevision = all.ExpectedRevision
	o.ExpiresAt = all.ExpiresAt
	if all.MaxReasoningLevel.Get() != nil && !all.MaxReasoningLevel.Get().IsValid() {
		hasInvalidField = true
	} else {
		o.MaxReasoningLevel = all.MaxReasoningLevel
	}
	o.ModelIds = all.ModelIds
	o.Name = all.Name
	o.ProviderIds = all.ProviderIds
	o.RoutingRuleSlugs = all.RoutingRuleSlugs

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
