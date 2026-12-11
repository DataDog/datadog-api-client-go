// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EnvironmentAttributes Attributes of an environment.
type EnvironmentAttributes struct {
	// The timestamp when the environment was created.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// Indicates whether this is a production environment.
	IsProduction *bool `json:"is_production,omitempty"`
	// The name of the environment.
	Name string `json:"name"`
	// Indicates whether feature flag evaluation events include original targeting identifiers and full evaluation context.
	ObserveFullEvaluationData *bool `json:"observe_full_evaluation_data,omitempty"`
	// List of queries to define the environment scope.
	Queries []string `json:"queries,omitempty"`
	// Indicates whether feature flag changes require approval in this environment.
	RequireFeatureFlagApproval *bool `json:"require_feature_flag_approval,omitempty"`
	// The associated Custom OIDC provider ID, or `null` when no provider is associated. Disabled environments may retain a provider association.
	SubjectAuthorizationOidcProviderId datadog.NullableUUID `json:"subject_authorization_oidc_provider_id,omitempty"`
	// Whether assignment requests for this environment require subject authorization. Allowed values are `disabled` and `enabled`. Enabling requires a provider ID formatted as a nonzero UUID. If omitted on create, defaults to `disabled`. If omitted on update, the stored state is preserved. `null` is not accepted. This setting applies only to the current Datadog site and is not copied to other sites. Before you enable it, configure an eligible Custom OIDC provider in the same organization and site, and verify that the provider's keys are published. Assignment requests fail when the required verification configuration is unavailable.
	SubjectAuthorizationState *EnvironmentSubjectAuthorizationState `json:"subject_authorization_state,omitempty"`
	// Indicates whether this environment is managed by Terraform.
	TerraformManaged *bool `json:"terraform_managed,omitempty"`
	// The timestamp when the environment was last updated.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEnvironmentAttributes instantiates a new EnvironmentAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEnvironmentAttributes(name string) *EnvironmentAttributes {
	this := EnvironmentAttributes{}
	this.Name = name
	return &this
}

// NewEnvironmentAttributesWithDefaults instantiates a new EnvironmentAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEnvironmentAttributesWithDefaults() *EnvironmentAttributes {
	this := EnvironmentAttributes{}
	return &this
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *EnvironmentAttributes) GetCreatedAt() time.Time {
	if o == nil || o.CreatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EnvironmentAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || o.CreatedAt == nil {
		return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *EnvironmentAttributes) HasCreatedAt() bool {
	return o != nil && o.CreatedAt != nil
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *EnvironmentAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
}

// GetIsProduction returns the IsProduction field value if set, zero value otherwise.
func (o *EnvironmentAttributes) GetIsProduction() bool {
	if o == nil || o.IsProduction == nil {
		var ret bool
		return ret
	}
	return *o.IsProduction
}

// GetIsProductionOk returns a tuple with the IsProduction field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EnvironmentAttributes) GetIsProductionOk() (*bool, bool) {
	if o == nil || o.IsProduction == nil {
		return nil, false
	}
	return o.IsProduction, true
}

// HasIsProduction returns a boolean if a field has been set.
func (o *EnvironmentAttributes) HasIsProduction() bool {
	return o != nil && o.IsProduction != nil
}

// SetIsProduction gets a reference to the given bool and assigns it to the IsProduction field.
func (o *EnvironmentAttributes) SetIsProduction(v bool) {
	o.IsProduction = &v
}

// GetName returns the Name field value.
func (o *EnvironmentAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *EnvironmentAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *EnvironmentAttributes) SetName(v string) {
	o.Name = v
}

// GetObserveFullEvaluationData returns the ObserveFullEvaluationData field value if set, zero value otherwise.
func (o *EnvironmentAttributes) GetObserveFullEvaluationData() bool {
	if o == nil || o.ObserveFullEvaluationData == nil {
		var ret bool
		return ret
	}
	return *o.ObserveFullEvaluationData
}

// GetObserveFullEvaluationDataOk returns a tuple with the ObserveFullEvaluationData field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EnvironmentAttributes) GetObserveFullEvaluationDataOk() (*bool, bool) {
	if o == nil || o.ObserveFullEvaluationData == nil {
		return nil, false
	}
	return o.ObserveFullEvaluationData, true
}

// HasObserveFullEvaluationData returns a boolean if a field has been set.
func (o *EnvironmentAttributes) HasObserveFullEvaluationData() bool {
	return o != nil && o.ObserveFullEvaluationData != nil
}

// SetObserveFullEvaluationData gets a reference to the given bool and assigns it to the ObserveFullEvaluationData field.
func (o *EnvironmentAttributes) SetObserveFullEvaluationData(v bool) {
	o.ObserveFullEvaluationData = &v
}

// GetQueries returns the Queries field value if set, zero value otherwise.
func (o *EnvironmentAttributes) GetQueries() []string {
	if o == nil || o.Queries == nil {
		var ret []string
		return ret
	}
	return o.Queries
}

// GetQueriesOk returns a tuple with the Queries field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EnvironmentAttributes) GetQueriesOk() (*[]string, bool) {
	if o == nil || o.Queries == nil {
		return nil, false
	}
	return &o.Queries, true
}

// HasQueries returns a boolean if a field has been set.
func (o *EnvironmentAttributes) HasQueries() bool {
	return o != nil && o.Queries != nil
}

// SetQueries gets a reference to the given []string and assigns it to the Queries field.
func (o *EnvironmentAttributes) SetQueries(v []string) {
	o.Queries = v
}

// GetRequireFeatureFlagApproval returns the RequireFeatureFlagApproval field value if set, zero value otherwise.
func (o *EnvironmentAttributes) GetRequireFeatureFlagApproval() bool {
	if o == nil || o.RequireFeatureFlagApproval == nil {
		var ret bool
		return ret
	}
	return *o.RequireFeatureFlagApproval
}

// GetRequireFeatureFlagApprovalOk returns a tuple with the RequireFeatureFlagApproval field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EnvironmentAttributes) GetRequireFeatureFlagApprovalOk() (*bool, bool) {
	if o == nil || o.RequireFeatureFlagApproval == nil {
		return nil, false
	}
	return o.RequireFeatureFlagApproval, true
}

// HasRequireFeatureFlagApproval returns a boolean if a field has been set.
func (o *EnvironmentAttributes) HasRequireFeatureFlagApproval() bool {
	return o != nil && o.RequireFeatureFlagApproval != nil
}

// SetRequireFeatureFlagApproval gets a reference to the given bool and assigns it to the RequireFeatureFlagApproval field.
func (o *EnvironmentAttributes) SetRequireFeatureFlagApproval(v bool) {
	o.RequireFeatureFlagApproval = &v
}

// GetSubjectAuthorizationOidcProviderId returns the SubjectAuthorizationOidcProviderId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *EnvironmentAttributes) GetSubjectAuthorizationOidcProviderId() uuid.UUID {
	if o == nil || o.SubjectAuthorizationOidcProviderId.Get() == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.SubjectAuthorizationOidcProviderId.Get()
}

// GetSubjectAuthorizationOidcProviderIdOk returns a tuple with the SubjectAuthorizationOidcProviderId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *EnvironmentAttributes) GetSubjectAuthorizationOidcProviderIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return o.SubjectAuthorizationOidcProviderId.Get(), o.SubjectAuthorizationOidcProviderId.IsSet()
}

// HasSubjectAuthorizationOidcProviderId returns a boolean if a field has been set.
func (o *EnvironmentAttributes) HasSubjectAuthorizationOidcProviderId() bool {
	return o != nil && o.SubjectAuthorizationOidcProviderId.IsSet()
}

// SetSubjectAuthorizationOidcProviderId gets a reference to the given datadog.NullableUUID and assigns it to the SubjectAuthorizationOidcProviderId field.
func (o *EnvironmentAttributes) SetSubjectAuthorizationOidcProviderId(v uuid.UUID) {
	o.SubjectAuthorizationOidcProviderId.Set(&v)
}

// SetSubjectAuthorizationOidcProviderIdNil sets the value for SubjectAuthorizationOidcProviderId to be an explicit nil.
func (o *EnvironmentAttributes) SetSubjectAuthorizationOidcProviderIdNil() {
	o.SubjectAuthorizationOidcProviderId.Set(nil)
}

// UnsetSubjectAuthorizationOidcProviderId ensures that no value is present for SubjectAuthorizationOidcProviderId, not even an explicit nil.
func (o *EnvironmentAttributes) UnsetSubjectAuthorizationOidcProviderId() {
	o.SubjectAuthorizationOidcProviderId.Unset()
}

// GetSubjectAuthorizationState returns the SubjectAuthorizationState field value if set, zero value otherwise.
func (o *EnvironmentAttributes) GetSubjectAuthorizationState() EnvironmentSubjectAuthorizationState {
	if o == nil || o.SubjectAuthorizationState == nil {
		var ret EnvironmentSubjectAuthorizationState
		return ret
	}
	return *o.SubjectAuthorizationState
}

// GetSubjectAuthorizationStateOk returns a tuple with the SubjectAuthorizationState field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EnvironmentAttributes) GetSubjectAuthorizationStateOk() (*EnvironmentSubjectAuthorizationState, bool) {
	if o == nil || o.SubjectAuthorizationState == nil {
		return nil, false
	}
	return o.SubjectAuthorizationState, true
}

// HasSubjectAuthorizationState returns a boolean if a field has been set.
func (o *EnvironmentAttributes) HasSubjectAuthorizationState() bool {
	return o != nil && o.SubjectAuthorizationState != nil
}

// SetSubjectAuthorizationState gets a reference to the given EnvironmentSubjectAuthorizationState and assigns it to the SubjectAuthorizationState field.
func (o *EnvironmentAttributes) SetSubjectAuthorizationState(v EnvironmentSubjectAuthorizationState) {
	o.SubjectAuthorizationState = &v
}

// GetTerraformManaged returns the TerraformManaged field value if set, zero value otherwise.
func (o *EnvironmentAttributes) GetTerraformManaged() bool {
	if o == nil || o.TerraformManaged == nil {
		var ret bool
		return ret
	}
	return *o.TerraformManaged
}

// GetTerraformManagedOk returns a tuple with the TerraformManaged field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EnvironmentAttributes) GetTerraformManagedOk() (*bool, bool) {
	if o == nil || o.TerraformManaged == nil {
		return nil, false
	}
	return o.TerraformManaged, true
}

// HasTerraformManaged returns a boolean if a field has been set.
func (o *EnvironmentAttributes) HasTerraformManaged() bool {
	return o != nil && o.TerraformManaged != nil
}

// SetTerraformManaged gets a reference to the given bool and assigns it to the TerraformManaged field.
func (o *EnvironmentAttributes) SetTerraformManaged(v bool) {
	o.TerraformManaged = &v
}

// GetUpdatedAt returns the UpdatedAt field value if set, zero value otherwise.
func (o *EnvironmentAttributes) GetUpdatedAt() time.Time {
	if o == nil || o.UpdatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EnvironmentAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil || o.UpdatedAt == nil {
		return nil, false
	}
	return o.UpdatedAt, true
}

// HasUpdatedAt returns a boolean if a field has been set.
func (o *EnvironmentAttributes) HasUpdatedAt() bool {
	return o != nil && o.UpdatedAt != nil
}

// SetUpdatedAt gets a reference to the given time.Time and assigns it to the UpdatedAt field.
func (o *EnvironmentAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o EnvironmentAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CreatedAt != nil {
		if o.CreatedAt.Nanosecond() == 0 {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.IsProduction != nil {
		toSerialize["is_production"] = o.IsProduction
	}
	toSerialize["name"] = o.Name
	if o.ObserveFullEvaluationData != nil {
		toSerialize["observe_full_evaluation_data"] = o.ObserveFullEvaluationData
	}
	if o.Queries != nil {
		toSerialize["queries"] = o.Queries
	}
	if o.RequireFeatureFlagApproval != nil {
		toSerialize["require_feature_flag_approval"] = o.RequireFeatureFlagApproval
	}
	if o.SubjectAuthorizationOidcProviderId.IsSet() {
		toSerialize["subject_authorization_oidc_provider_id"] = o.SubjectAuthorizationOidcProviderId.Get()
	}
	if o.SubjectAuthorizationState != nil {
		toSerialize["subject_authorization_state"] = o.SubjectAuthorizationState
	}
	if o.TerraformManaged != nil {
		toSerialize["terraform_managed"] = o.TerraformManaged
	}
	if o.UpdatedAt != nil {
		if o.UpdatedAt.Nanosecond() == 0 {
			toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EnvironmentAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CreatedAt                          *time.Time                            `json:"created_at,omitempty"`
		IsProduction                       *bool                                 `json:"is_production,omitempty"`
		Name                               *string                               `json:"name"`
		ObserveFullEvaluationData          *bool                                 `json:"observe_full_evaluation_data,omitempty"`
		Queries                            []string                              `json:"queries,omitempty"`
		RequireFeatureFlagApproval         *bool                                 `json:"require_feature_flag_approval,omitempty"`
		SubjectAuthorizationOidcProviderId datadog.NullableUUID                  `json:"subject_authorization_oidc_provider_id,omitempty"`
		SubjectAuthorizationState          *EnvironmentSubjectAuthorizationState `json:"subject_authorization_state,omitempty"`
		TerraformManaged                   *bool                                 `json:"terraform_managed,omitempty"`
		UpdatedAt                          *time.Time                            `json:"updated_at,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"created_at", "is_production", "name", "observe_full_evaluation_data", "queries", "require_feature_flag_approval", "subject_authorization_oidc_provider_id", "subject_authorization_state", "terraform_managed", "updated_at"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CreatedAt = all.CreatedAt
	o.IsProduction = all.IsProduction
	o.Name = *all.Name
	o.ObserveFullEvaluationData = all.ObserveFullEvaluationData
	o.Queries = all.Queries
	o.RequireFeatureFlagApproval = all.RequireFeatureFlagApproval
	o.SubjectAuthorizationOidcProviderId = all.SubjectAuthorizationOidcProviderId
	if all.SubjectAuthorizationState != nil && !all.SubjectAuthorizationState.IsValid() {
		hasInvalidField = true
	} else {
		o.SubjectAuthorizationState = all.SubjectAuthorizationState
	}
	o.TerraformManaged = all.TerraformManaged
	o.UpdatedAt = all.UpdatedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
