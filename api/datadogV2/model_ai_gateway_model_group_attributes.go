// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AiGatewayModelGroupAttributes Complete AI Gateway model group configuration.
type AiGatewayModelGroupAttributes struct {
	// Whether fast mode is allowed for models and routing rules in the group.
	AllowFastMode bool `json:"allow_fast_mode"`
	// Time when the resource was created.
	CreatedAt time.Time `json:"created_at"`
	// Whether `expires_at` has passed. An expired model group grants no access until its expiry is moved or
	// removed; its members fall back to their other model groups or the default model group.
	Expired *bool `json:"expired,omitempty"`
	// Time when the model group stops granting access, for a time-limited trial. Null means the model group never
	// expires. Always null for the default model group.
	ExpiresAt datadog.NullableTime `json:"expires_at,omitempty"`
	// Maximum reasoning level permitted by a model group.
	MaxReasoningLevel NullableAiGatewayNullableMaxReasoningLevel `json:"max_reasoning_level"`
	// Saved model catalog IDs whose providers the caller can view. Hidden identities are omitted. The
	// `models_restricted` field indicates hidden membership.
	ModelIds []int64 `json:"model_ids"`
	// Metadata for saved model selections whose providers the caller can view. Hidden model identities and metadata are omitted.
	Models []AiGatewayModelGroupModel `json:"models"`
	// Whether some saved models are hidden from the caller. Hidden identities, names, and counts are omitted. Editing visible selections preserves hidden memberships.
	ModelsRestricted *bool `json:"models_restricted,omitempty"`
	// Human-readable resource name.
	Name string `json:"name"`
	// Explicitly selected provider IDs the caller can view. Hidden identities are omitted. The
	// `providers_restricted` field indicates hidden membership.
	ProviderIds []int64 `json:"provider_ids"`
	// Viewable explicitly selected providers, separate from individually selected models. Hidden provider identities and metadata are omitted.
	Providers []AiGatewayModelGroupProvider `json:"providers"`
	// Whether some saved providers are hidden from the caller. Hidden identities, names, and counts are omitted. Editing visible selections preserves hidden memberships.
	ProvidersRestricted *bool `json:"providers_restricted,omitempty"`
	// Revision of the organization-wide policy. Present for the default model group and absent for named policies.
	Revision *int64 `json:"revision,omitempty"`
	//
	RoutingRules []AiGatewayModelGroupRoutingRule `json:"routing_rules"`
	// Whether some saved routes are hidden from the caller. Omit routing_rule_slugs to preserve all memberships; replacing the visible selection also preserves saved hidden memberships.
	RoutingRulesRestricted *bool `json:"routing_rules_restricted,omitempty"`
	// Time when the resource was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAiGatewayModelGroupAttributes instantiates a new AiGatewayModelGroupAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAiGatewayModelGroupAttributes(allowFastMode bool, createdAt time.Time, maxReasoningLevel NullableAiGatewayNullableMaxReasoningLevel, modelIds []int64, models []AiGatewayModelGroupModel, name string, providerIds []int64, providers []AiGatewayModelGroupProvider, routingRules []AiGatewayModelGroupRoutingRule, updatedAt time.Time) *AiGatewayModelGroupAttributes {
	this := AiGatewayModelGroupAttributes{}
	this.AllowFastMode = allowFastMode
	this.CreatedAt = createdAt
	this.MaxReasoningLevel = maxReasoningLevel
	this.ModelIds = modelIds
	this.Models = models
	this.Name = name
	this.ProviderIds = providerIds
	this.Providers = providers
	this.RoutingRules = routingRules
	this.UpdatedAt = updatedAt
	return &this
}

// NewAiGatewayModelGroupAttributesWithDefaults instantiates a new AiGatewayModelGroupAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAiGatewayModelGroupAttributesWithDefaults() *AiGatewayModelGroupAttributes {
	this := AiGatewayModelGroupAttributes{}
	return &this
}

// GetAllowFastMode returns the AllowFastMode field value.
func (o *AiGatewayModelGroupAttributes) GetAllowFastMode() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.AllowFastMode
}

// GetAllowFastModeOk returns a tuple with the AllowFastMode field value
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetAllowFastModeOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AllowFastMode, true
}

// SetAllowFastMode sets field value.
func (o *AiGatewayModelGroupAttributes) SetAllowFastMode(v bool) {
	o.AllowFastMode = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *AiGatewayModelGroupAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *AiGatewayModelGroupAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetExpired returns the Expired field value if set, zero value otherwise.
func (o *AiGatewayModelGroupAttributes) GetExpired() bool {
	if o == nil || o.Expired == nil {
		var ret bool
		return ret
	}
	return *o.Expired
}

// GetExpiredOk returns a tuple with the Expired field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetExpiredOk() (*bool, bool) {
	if o == nil || o.Expired == nil {
		return nil, false
	}
	return o.Expired, true
}

// HasExpired returns a boolean if a field has been set.
func (o *AiGatewayModelGroupAttributes) HasExpired() bool {
	return o != nil && o.Expired != nil
}

// SetExpired gets a reference to the given bool and assigns it to the Expired field.
func (o *AiGatewayModelGroupAttributes) SetExpired(v bool) {
	o.Expired = &v
}

// GetExpiresAt returns the ExpiresAt field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AiGatewayModelGroupAttributes) GetExpiresAt() time.Time {
	if o == nil || o.ExpiresAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ExpiresAt.Get()
}

// GetExpiresAtOk returns a tuple with the ExpiresAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AiGatewayModelGroupAttributes) GetExpiresAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ExpiresAt.Get(), o.ExpiresAt.IsSet()
}

// HasExpiresAt returns a boolean if a field has been set.
func (o *AiGatewayModelGroupAttributes) HasExpiresAt() bool {
	return o != nil && o.ExpiresAt.IsSet()
}

// SetExpiresAt gets a reference to the given datadog.NullableTime and assigns it to the ExpiresAt field.
func (o *AiGatewayModelGroupAttributes) SetExpiresAt(v time.Time) {
	o.ExpiresAt.Set(&v)
}

// SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil.
func (o *AiGatewayModelGroupAttributes) SetExpiresAtNil() {
	o.ExpiresAt.Set(nil)
}

// UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil.
func (o *AiGatewayModelGroupAttributes) UnsetExpiresAt() {
	o.ExpiresAt.Unset()
}

// GetMaxReasoningLevel returns the MaxReasoningLevel field value.
// If the value is explicit nil, the zero value for AiGatewayNullableMaxReasoningLevel will be returned.
func (o *AiGatewayModelGroupAttributes) GetMaxReasoningLevel() AiGatewayNullableMaxReasoningLevel {
	if o == nil || o.MaxReasoningLevel.Get() == nil {
		var ret AiGatewayNullableMaxReasoningLevel
		return ret
	}
	return *o.MaxReasoningLevel.Get()
}

// GetMaxReasoningLevelOk returns a tuple with the MaxReasoningLevel field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AiGatewayModelGroupAttributes) GetMaxReasoningLevelOk() (*AiGatewayNullableMaxReasoningLevel, bool) {
	if o == nil {
		return nil, false
	}
	return o.MaxReasoningLevel.Get(), o.MaxReasoningLevel.IsSet()
}

// SetMaxReasoningLevel sets field value.
func (o *AiGatewayModelGroupAttributes) SetMaxReasoningLevel(v AiGatewayNullableMaxReasoningLevel) {
	o.MaxReasoningLevel.Set(&v)
}

// GetModelIds returns the ModelIds field value.
func (o *AiGatewayModelGroupAttributes) GetModelIds() []int64 {
	if o == nil {
		var ret []int64
		return ret
	}
	return o.ModelIds
}

// GetModelIdsOk returns a tuple with the ModelIds field value
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetModelIdsOk() (*[]int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModelIds, true
}

// SetModelIds sets field value.
func (o *AiGatewayModelGroupAttributes) SetModelIds(v []int64) {
	o.ModelIds = v
}

// GetModels returns the Models field value.
func (o *AiGatewayModelGroupAttributes) GetModels() []AiGatewayModelGroupModel {
	if o == nil {
		var ret []AiGatewayModelGroupModel
		return ret
	}
	return o.Models
}

// GetModelsOk returns a tuple with the Models field value
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetModelsOk() (*[]AiGatewayModelGroupModel, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Models, true
}

// SetModels sets field value.
func (o *AiGatewayModelGroupAttributes) SetModels(v []AiGatewayModelGroupModel) {
	o.Models = v
}

// GetModelsRestricted returns the ModelsRestricted field value if set, zero value otherwise.
func (o *AiGatewayModelGroupAttributes) GetModelsRestricted() bool {
	if o == nil || o.ModelsRestricted == nil {
		var ret bool
		return ret
	}
	return *o.ModelsRestricted
}

// GetModelsRestrictedOk returns a tuple with the ModelsRestricted field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetModelsRestrictedOk() (*bool, bool) {
	if o == nil || o.ModelsRestricted == nil {
		return nil, false
	}
	return o.ModelsRestricted, true
}

// HasModelsRestricted returns a boolean if a field has been set.
func (o *AiGatewayModelGroupAttributes) HasModelsRestricted() bool {
	return o != nil && o.ModelsRestricted != nil
}

// SetModelsRestricted gets a reference to the given bool and assigns it to the ModelsRestricted field.
func (o *AiGatewayModelGroupAttributes) SetModelsRestricted(v bool) {
	o.ModelsRestricted = &v
}

// GetName returns the Name field value.
func (o *AiGatewayModelGroupAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *AiGatewayModelGroupAttributes) SetName(v string) {
	o.Name = v
}

// GetProviderIds returns the ProviderIds field value.
func (o *AiGatewayModelGroupAttributes) GetProviderIds() []int64 {
	if o == nil {
		var ret []int64
		return ret
	}
	return o.ProviderIds
}

// GetProviderIdsOk returns a tuple with the ProviderIds field value
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetProviderIdsOk() (*[]int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProviderIds, true
}

// SetProviderIds sets field value.
func (o *AiGatewayModelGroupAttributes) SetProviderIds(v []int64) {
	o.ProviderIds = v
}

// GetProviders returns the Providers field value.
func (o *AiGatewayModelGroupAttributes) GetProviders() []AiGatewayModelGroupProvider {
	if o == nil {
		var ret []AiGatewayModelGroupProvider
		return ret
	}
	return o.Providers
}

// GetProvidersOk returns a tuple with the Providers field value
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetProvidersOk() (*[]AiGatewayModelGroupProvider, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Providers, true
}

// SetProviders sets field value.
func (o *AiGatewayModelGroupAttributes) SetProviders(v []AiGatewayModelGroupProvider) {
	o.Providers = v
}

// GetProvidersRestricted returns the ProvidersRestricted field value if set, zero value otherwise.
func (o *AiGatewayModelGroupAttributes) GetProvidersRestricted() bool {
	if o == nil || o.ProvidersRestricted == nil {
		var ret bool
		return ret
	}
	return *o.ProvidersRestricted
}

// GetProvidersRestrictedOk returns a tuple with the ProvidersRestricted field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetProvidersRestrictedOk() (*bool, bool) {
	if o == nil || o.ProvidersRestricted == nil {
		return nil, false
	}
	return o.ProvidersRestricted, true
}

// HasProvidersRestricted returns a boolean if a field has been set.
func (o *AiGatewayModelGroupAttributes) HasProvidersRestricted() bool {
	return o != nil && o.ProvidersRestricted != nil
}

// SetProvidersRestricted gets a reference to the given bool and assigns it to the ProvidersRestricted field.
func (o *AiGatewayModelGroupAttributes) SetProvidersRestricted(v bool) {
	o.ProvidersRestricted = &v
}

// GetRevision returns the Revision field value if set, zero value otherwise.
func (o *AiGatewayModelGroupAttributes) GetRevision() int64 {
	if o == nil || o.Revision == nil {
		var ret int64
		return ret
	}
	return *o.Revision
}

// GetRevisionOk returns a tuple with the Revision field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetRevisionOk() (*int64, bool) {
	if o == nil || o.Revision == nil {
		return nil, false
	}
	return o.Revision, true
}

// HasRevision returns a boolean if a field has been set.
func (o *AiGatewayModelGroupAttributes) HasRevision() bool {
	return o != nil && o.Revision != nil
}

// SetRevision gets a reference to the given int64 and assigns it to the Revision field.
func (o *AiGatewayModelGroupAttributes) SetRevision(v int64) {
	o.Revision = &v
}

// GetRoutingRules returns the RoutingRules field value.
func (o *AiGatewayModelGroupAttributes) GetRoutingRules() []AiGatewayModelGroupRoutingRule {
	if o == nil {
		var ret []AiGatewayModelGroupRoutingRule
		return ret
	}
	return o.RoutingRules
}

// GetRoutingRulesOk returns a tuple with the RoutingRules field value
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetRoutingRulesOk() (*[]AiGatewayModelGroupRoutingRule, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RoutingRules, true
}

// SetRoutingRules sets field value.
func (o *AiGatewayModelGroupAttributes) SetRoutingRules(v []AiGatewayModelGroupRoutingRule) {
	o.RoutingRules = v
}

// GetRoutingRulesRestricted returns the RoutingRulesRestricted field value if set, zero value otherwise.
func (o *AiGatewayModelGroupAttributes) GetRoutingRulesRestricted() bool {
	if o == nil || o.RoutingRulesRestricted == nil {
		var ret bool
		return ret
	}
	return *o.RoutingRulesRestricted
}

// GetRoutingRulesRestrictedOk returns a tuple with the RoutingRulesRestricted field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetRoutingRulesRestrictedOk() (*bool, bool) {
	if o == nil || o.RoutingRulesRestricted == nil {
		return nil, false
	}
	return o.RoutingRulesRestricted, true
}

// HasRoutingRulesRestricted returns a boolean if a field has been set.
func (o *AiGatewayModelGroupAttributes) HasRoutingRulesRestricted() bool {
	return o != nil && o.RoutingRulesRestricted != nil
}

// SetRoutingRulesRestricted gets a reference to the given bool and assigns it to the RoutingRulesRestricted field.
func (o *AiGatewayModelGroupAttributes) SetRoutingRulesRestricted(v bool) {
	o.RoutingRulesRestricted = &v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *AiGatewayModelGroupAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *AiGatewayModelGroupAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *AiGatewayModelGroupAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AiGatewayModelGroupAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["allow_fast_mode"] = o.AllowFastMode
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.Expired != nil {
		toSerialize["expired"] = o.Expired
	}
	if o.ExpiresAt.IsSet() {
		toSerialize["expires_at"] = o.ExpiresAt.Get()
	}
	toSerialize["max_reasoning_level"] = o.MaxReasoningLevel.Get()
	toSerialize["model_ids"] = o.ModelIds
	toSerialize["models"] = o.Models
	if o.ModelsRestricted != nil {
		toSerialize["models_restricted"] = o.ModelsRestricted
	}
	toSerialize["name"] = o.Name
	toSerialize["provider_ids"] = o.ProviderIds
	toSerialize["providers"] = o.Providers
	if o.ProvidersRestricted != nil {
		toSerialize["providers_restricted"] = o.ProvidersRestricted
	}
	if o.Revision != nil {
		toSerialize["revision"] = o.Revision
	}
	toSerialize["routing_rules"] = o.RoutingRules
	if o.RoutingRulesRestricted != nil {
		toSerialize["routing_rules_restricted"] = o.RoutingRulesRestricted
	}
	if o.UpdatedAt.Nanosecond() == 0 {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AiGatewayModelGroupAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AllowFastMode          *bool                                      `json:"allow_fast_mode"`
		CreatedAt              *time.Time                                 `json:"created_at"`
		Expired                *bool                                      `json:"expired,omitempty"`
		ExpiresAt              datadog.NullableTime                       `json:"expires_at,omitempty"`
		MaxReasoningLevel      NullableAiGatewayNullableMaxReasoningLevel `json:"max_reasoning_level"`
		ModelIds               *[]int64                                   `json:"model_ids"`
		Models                 *[]AiGatewayModelGroupModel                `json:"models"`
		ModelsRestricted       *bool                                      `json:"models_restricted,omitempty"`
		Name                   *string                                    `json:"name"`
		ProviderIds            *[]int64                                   `json:"provider_ids"`
		Providers              *[]AiGatewayModelGroupProvider             `json:"providers"`
		ProvidersRestricted    *bool                                      `json:"providers_restricted,omitempty"`
		Revision               *int64                                     `json:"revision,omitempty"`
		RoutingRules           *[]AiGatewayModelGroupRoutingRule          `json:"routing_rules"`
		RoutingRulesRestricted *bool                                      `json:"routing_rules_restricted,omitempty"`
		UpdatedAt              *time.Time                                 `json:"updated_at"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.AllowFastMode == nil {
		return fmt.Errorf("required field allow_fast_mode missing")
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if !all.MaxReasoningLevel.IsSet() {
		return fmt.Errorf("required field max_reasoning_level missing")
	}
	if all.ModelIds == nil {
		return fmt.Errorf("required field model_ids missing")
	}
	if all.Models == nil {
		return fmt.Errorf("required field models missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.ProviderIds == nil {
		return fmt.Errorf("required field provider_ids missing")
	}
	if all.Providers == nil {
		return fmt.Errorf("required field providers missing")
	}
	if all.RoutingRules == nil {
		return fmt.Errorf("required field routing_rules missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updated_at missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"allow_fast_mode", "created_at", "expired", "expires_at", "max_reasoning_level", "model_ids", "models", "models_restricted", "name", "provider_ids", "providers", "providers_restricted", "revision", "routing_rules", "routing_rules_restricted", "updated_at"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AllowFastMode = *all.AllowFastMode
	o.CreatedAt = *all.CreatedAt
	o.Expired = all.Expired
	o.ExpiresAt = all.ExpiresAt
	if all.MaxReasoningLevel.Get() != nil && !all.MaxReasoningLevel.Get().IsValid() {
		hasInvalidField = true
	} else {
		o.MaxReasoningLevel = all.MaxReasoningLevel
	}
	o.ModelIds = *all.ModelIds
	o.Models = *all.Models
	o.ModelsRestricted = all.ModelsRestricted
	o.Name = *all.Name
	o.ProviderIds = *all.ProviderIds
	o.Providers = *all.Providers
	o.ProvidersRestricted = all.ProvidersRestricted
	o.Revision = all.Revision
	o.RoutingRules = *all.RoutingRules
	o.RoutingRulesRestricted = all.RoutingRulesRestricted
	o.UpdatedAt = *all.UpdatedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
