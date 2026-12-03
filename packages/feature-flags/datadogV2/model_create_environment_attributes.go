// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// CreateEnvironmentAttributes Attributes for creating a new environment.
type CreateEnvironmentAttributes struct {
	// Indicates whether this is a production environment.
	IsProduction *bool `json:"is_production,omitempty"`
	// The name of the environment. Required on every request and unique within the organization. Must contain 1 to 200 ASCII characters, start with a letter or digit, and contain only letters, digits, spaces, underscores, hyphens, and periods.
	Name string `json:"name"`
	// Controls whether feature flag evaluation events may include original targeting identifiers and full evaluation context. When true, SDKs may include this data. When false, SDKs hash targeting identifiers and omit evaluation context. If omitted, defaults to false.
	ObserveFullEvaluationData *bool `json:"observe_full_evaluation_data,omitempty"`
	// Required list of at least one exact DD_ENV value associated with this environment. Values cannot be used by another environment in the same organization. Wildcards and search expressions are not supported.
	Queries []string `json:"queries"`
	// Indicates whether feature flag changes require approval in this environment.
	RequireFeatureFlagApproval *bool `json:"require_feature_flag_approval,omitempty"`
	// The ID of a Custom OIDC provider, formatted as a nonzero UUID. Required when `subject_authorization_state` is `enabled`. If omitted or `null`, no provider is associated. A non-null ID must be registered in the current organization and site, even when subject authorization is disabled. An unregistered ID returns `400 Bad Request`, and an unavailable registry returns `503 Service Unavailable`. Saving does not verify provider eligibility or key publication.
	SubjectAuthorizationOidcProviderId datadog.NullableUUID `json:"subject_authorization_oidc_provider_id,omitempty"`
	// Whether assignment requests for this environment require subject authorization. Allowed values are `disabled` and `enabled`. Enabling requires a provider ID formatted as a nonzero UUID. If omitted on create, defaults to `disabled`. If omitted on update, the stored state is preserved. `null` is not accepted. This setting applies only to the current Datadog site and is not copied to other sites. Before you enable it, configure an eligible Custom OIDC provider in the same organization and site, and verify that the provider's keys are published. Assignment requests fail when the required verification configuration is unavailable.
	SubjectAuthorizationState *EnvironmentSubjectAuthorizationState `json:"subject_authorization_state,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCreateEnvironmentAttributes instantiates a new CreateEnvironmentAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCreateEnvironmentAttributes(name string, queries []string) *CreateEnvironmentAttributes {
	this := CreateEnvironmentAttributes{}
	var isProduction bool = false
	this.IsProduction = &isProduction
	this.Name = name
	this.Queries = queries
	var requireFeatureFlagApproval bool = false
	this.RequireFeatureFlagApproval = &requireFeatureFlagApproval
	return &this
}

// NewCreateEnvironmentAttributesWithDefaults instantiates a new CreateEnvironmentAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCreateEnvironmentAttributesWithDefaults() *CreateEnvironmentAttributes {
	this := CreateEnvironmentAttributes{}
	var isProduction bool = false
	this.IsProduction = &isProduction
	var requireFeatureFlagApproval bool = false
	this.RequireFeatureFlagApproval = &requireFeatureFlagApproval
	return &this
}

// GetIsProduction returns the IsProduction field value if set, zero value otherwise.
func (o *CreateEnvironmentAttributes) GetIsProduction() bool {
	if o == nil || o.IsProduction == nil {
		var ret bool
		return ret
	}
	return *o.IsProduction
}

// GetIsProductionOk returns a tuple with the IsProduction field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateEnvironmentAttributes) GetIsProductionOk() (*bool, bool) {
	if o == nil || o.IsProduction == nil {
		return nil, false
	}
	return o.IsProduction, true
}

// HasIsProduction returns a boolean if a field has been set.
func (o *CreateEnvironmentAttributes) HasIsProduction() bool {
	return o != nil && o.IsProduction != nil
}

// SetIsProduction gets a reference to the given bool and assigns it to the IsProduction field.
func (o *CreateEnvironmentAttributes) SetIsProduction(v bool) {
	o.IsProduction = &v
}

// GetName returns the Name field value.
func (o *CreateEnvironmentAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *CreateEnvironmentAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *CreateEnvironmentAttributes) SetName(v string) {
	o.Name = v
}

// GetObserveFullEvaluationData returns the ObserveFullEvaluationData field value if set, zero value otherwise.
func (o *CreateEnvironmentAttributes) GetObserveFullEvaluationData() bool {
	if o == nil || o.ObserveFullEvaluationData == nil {
		var ret bool
		return ret
	}
	return *o.ObserveFullEvaluationData
}

// GetObserveFullEvaluationDataOk returns a tuple with the ObserveFullEvaluationData field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateEnvironmentAttributes) GetObserveFullEvaluationDataOk() (*bool, bool) {
	if o == nil || o.ObserveFullEvaluationData == nil {
		return nil, false
	}
	return o.ObserveFullEvaluationData, true
}

// HasObserveFullEvaluationData returns a boolean if a field has been set.
func (o *CreateEnvironmentAttributes) HasObserveFullEvaluationData() bool {
	return o != nil && o.ObserveFullEvaluationData != nil
}

// SetObserveFullEvaluationData gets a reference to the given bool and assigns it to the ObserveFullEvaluationData field.
func (o *CreateEnvironmentAttributes) SetObserveFullEvaluationData(v bool) {
	o.ObserveFullEvaluationData = &v
}

// GetQueries returns the Queries field value.
func (o *CreateEnvironmentAttributes) GetQueries() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Queries
}

// GetQueriesOk returns a tuple with the Queries field value
// and a boolean to check if the value has been set.
func (o *CreateEnvironmentAttributes) GetQueriesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Queries, true
}

// SetQueries sets field value.
func (o *CreateEnvironmentAttributes) SetQueries(v []string) {
	o.Queries = v
}

// GetRequireFeatureFlagApproval returns the RequireFeatureFlagApproval field value if set, zero value otherwise.
func (o *CreateEnvironmentAttributes) GetRequireFeatureFlagApproval() bool {
	if o == nil || o.RequireFeatureFlagApproval == nil {
		var ret bool
		return ret
	}
	return *o.RequireFeatureFlagApproval
}

// GetRequireFeatureFlagApprovalOk returns a tuple with the RequireFeatureFlagApproval field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateEnvironmentAttributes) GetRequireFeatureFlagApprovalOk() (*bool, bool) {
	if o == nil || o.RequireFeatureFlagApproval == nil {
		return nil, false
	}
	return o.RequireFeatureFlagApproval, true
}

// HasRequireFeatureFlagApproval returns a boolean if a field has been set.
func (o *CreateEnvironmentAttributes) HasRequireFeatureFlagApproval() bool {
	return o != nil && o.RequireFeatureFlagApproval != nil
}

// SetRequireFeatureFlagApproval gets a reference to the given bool and assigns it to the RequireFeatureFlagApproval field.
func (o *CreateEnvironmentAttributes) SetRequireFeatureFlagApproval(v bool) {
	o.RequireFeatureFlagApproval = &v
}

// GetSubjectAuthorizationOidcProviderId returns the SubjectAuthorizationOidcProviderId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CreateEnvironmentAttributes) GetSubjectAuthorizationOidcProviderId() uuid.UUID {
	if o == nil || o.SubjectAuthorizationOidcProviderId.Get() == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.SubjectAuthorizationOidcProviderId.Get()
}

// GetSubjectAuthorizationOidcProviderIdOk returns a tuple with the SubjectAuthorizationOidcProviderId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CreateEnvironmentAttributes) GetSubjectAuthorizationOidcProviderIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return o.SubjectAuthorizationOidcProviderId.Get(), o.SubjectAuthorizationOidcProviderId.IsSet()
}

// HasSubjectAuthorizationOidcProviderId returns a boolean if a field has been set.
func (o *CreateEnvironmentAttributes) HasSubjectAuthorizationOidcProviderId() bool {
	return o != nil && o.SubjectAuthorizationOidcProviderId.IsSet()
}

// SetSubjectAuthorizationOidcProviderId gets a reference to the given datadog.NullableUUID and assigns it to the SubjectAuthorizationOidcProviderId field.
func (o *CreateEnvironmentAttributes) SetSubjectAuthorizationOidcProviderId(v uuid.UUID) {
	o.SubjectAuthorizationOidcProviderId.Set(&v)
}

// SetSubjectAuthorizationOidcProviderIdNil sets the value for SubjectAuthorizationOidcProviderId to be an explicit nil.
func (o *CreateEnvironmentAttributes) SetSubjectAuthorizationOidcProviderIdNil() {
	o.SubjectAuthorizationOidcProviderId.Set(nil)
}

// UnsetSubjectAuthorizationOidcProviderId ensures that no value is present for SubjectAuthorizationOidcProviderId, not even an explicit nil.
func (o *CreateEnvironmentAttributes) UnsetSubjectAuthorizationOidcProviderId() {
	o.SubjectAuthorizationOidcProviderId.Unset()
}

// GetSubjectAuthorizationState returns the SubjectAuthorizationState field value if set, zero value otherwise.
func (o *CreateEnvironmentAttributes) GetSubjectAuthorizationState() EnvironmentSubjectAuthorizationState {
	if o == nil || o.SubjectAuthorizationState == nil {
		var ret EnvironmentSubjectAuthorizationState
		return ret
	}
	return *o.SubjectAuthorizationState
}

// GetSubjectAuthorizationStateOk returns a tuple with the SubjectAuthorizationState field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateEnvironmentAttributes) GetSubjectAuthorizationStateOk() (*EnvironmentSubjectAuthorizationState, bool) {
	if o == nil || o.SubjectAuthorizationState == nil {
		return nil, false
	}
	return o.SubjectAuthorizationState, true
}

// HasSubjectAuthorizationState returns a boolean if a field has been set.
func (o *CreateEnvironmentAttributes) HasSubjectAuthorizationState() bool {
	return o != nil && o.SubjectAuthorizationState != nil
}

// SetSubjectAuthorizationState gets a reference to the given EnvironmentSubjectAuthorizationState and assigns it to the SubjectAuthorizationState field.
func (o *CreateEnvironmentAttributes) SetSubjectAuthorizationState(v EnvironmentSubjectAuthorizationState) {
	o.SubjectAuthorizationState = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CreateEnvironmentAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.IsProduction != nil {
		toSerialize["is_production"] = o.IsProduction
	}
	toSerialize["name"] = o.Name
	if o.ObserveFullEvaluationData != nil {
		toSerialize["observe_full_evaluation_data"] = o.ObserveFullEvaluationData
	}
	toSerialize["queries"] = o.Queries
	if o.RequireFeatureFlagApproval != nil {
		toSerialize["require_feature_flag_approval"] = o.RequireFeatureFlagApproval
	}
	if o.SubjectAuthorizationOidcProviderId.IsSet() {
		toSerialize["subject_authorization_oidc_provider_id"] = o.SubjectAuthorizationOidcProviderId.Get()
	}
	if o.SubjectAuthorizationState != nil {
		toSerialize["subject_authorization_state"] = o.SubjectAuthorizationState
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CreateEnvironmentAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		IsProduction                       *bool                                 `json:"is_production,omitempty"`
		Name                               *string                               `json:"name"`
		ObserveFullEvaluationData          *bool                                 `json:"observe_full_evaluation_data,omitempty"`
		Queries                            *[]string                             `json:"queries"`
		RequireFeatureFlagApproval         *bool                                 `json:"require_feature_flag_approval,omitempty"`
		SubjectAuthorizationOidcProviderId datadog.NullableUUID                  `json:"subject_authorization_oidc_provider_id,omitempty"`
		SubjectAuthorizationState          *EnvironmentSubjectAuthorizationState `json:"subject_authorization_state,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Queries == nil {
		return fmt.Errorf("required field queries missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"is_production", "name", "observe_full_evaluation_data", "queries", "require_feature_flag_approval", "subject_authorization_oidc_provider_id", "subject_authorization_state"})
	} else {
		return err
	}

	hasInvalidField := false
	o.IsProduction = all.IsProduction
	o.Name = *all.Name
	o.ObserveFullEvaluationData = all.ObserveFullEvaluationData
	o.Queries = *all.Queries
	o.RequireFeatureFlagApproval = all.RequireFeatureFlagApproval
	o.SubjectAuthorizationOidcProviderId = all.SubjectAuthorizationOidcProviderId
	if all.SubjectAuthorizationState != nil && !all.SubjectAuthorizationState.IsValid() {
		hasInvalidField = true
	} else {
		o.SubjectAuthorizationState = all.SubjectAuthorizationState
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
