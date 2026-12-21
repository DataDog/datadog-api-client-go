// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AiGatewayBudgetUpdateAttributes Mutable attributes of an AI Gateway budget. Only the attributes sent are changed.
type AiGatewayBudgetUpdateAttributes struct {
	// Whether a capacity change also applies to the active accounting period. Requires capacity_microcents. Unsupported for template budgets.
	ApplyToCurrentPeriod *bool `json:"apply_to_current_period,omitempty"`
	// Default capacity for future accounting periods, in microcents.
	CapacityMicrocents *int64 `json:"capacity_microcents,omitempty"`
	// Whether the budget is enabled.
	Enabled *bool `json:"enabled,omitempty"`
	// Action taken when spend exceeds the budget.
	Enforcement *AiGatewayBudgetEnforcement `json:"enforcement,omitempty"`
	// The `scope_updated_at` value the client last read, in RFC 3339 format, or an empty string if the scope has
	// never changed. Omit to skip the check. The comparison uses millisecond precision, so a value that
	// round-trips through a date type with millisecond precision still matches. When the update sends a scope
	// attribute or sets `track_existing` to `true`, and the saved scope has changed since, the update returns 409.
	// The check detects only scope changes whose timestamps differ at millisecond precision.
	ExpectedScopeUpdatedAt *string `json:"expected_scope_updated_at,omitempty"`
	// Replaces the tags added to the budget's Datadog monitor and updates the monitor. An empty array removes them. Null or omitted keeps them. The rules on create apply. Returns 400 when Monitor Gateway rejects the monitor with the new tags.
	MonitorTags datadog.NullableList[string] `json:"monitor_tags,omitempty"`
	// Human-readable resource name.
	Name *string `json:"name,omitempty"`
	// Optional reason recorded with an active-period capacity adjustment.
	Reason *string `json:"reason,omitempty"`
	// Replaces the selector of a template budget. Applies only to budgets with a selector. Send the same
	// dimensions with the same `per_value` flags as the saved selector; only the `values` of each entry can
	// change. An entry with `per_value` set to `true` can switch between a list and any value (`values`
	// omitted), and its list must keep at least two values. An entry with `per_value` set to `false` that lists
	// values must keep a list. Omit to keep the current selector.
	Selector []AiGatewayBudgetSelectorEntry `json:"selector,omitempty"`
	// Replaces all scope tags of a budget without a selector. An empty object clears them. Omit to keep the
	// current tags. Keys must be nonempty and at most 256 characters, and reserved metadata keys are rejected.
	Tags map[string]string `json:"tags,omitempty"`
	// Replaces the Datadog Team scope with a Team UUID. An empty string clears it. Omit to keep the current
	// Team scope. Applies only to budgets without a selector.
	TeamId *string `json:"team_id,omitempty"`
	// Recount current-period spend from historical priced LLM Observability spans. Each counter is adjusted by
	// the difference between the spend that matches the budget's current scope this period and the spend already
	// charged to the budget, and never goes below zero. Charges recorded after the recount starts are kept. After
	// a scope change, the recount adds earlier spend that now matches and removes spend that no longer matches,
	// down to zero when the new scope has none. For a template budget, each counter is recounted. Defaults to
	// false. When false, spend already counted in the current period is kept. The response's
	// `track_existing_status` reports whether the recount succeeded. To retry a failed recount, including one that
	// followed a scope change, send an update with `track_existing` set to `true` and the `scope_updated_at` from
	// the failed recount's response as `expected_scope_updated_at`, so the retry recounts the same scope. A 409
	// means the scope changed since; read the budget again before retrying.
	TrackExisting *bool `json:"track_existing,omitempty"`
	// Replaces the user scope with a user UUID. An empty string clears it. Omit to keep the current user scope.
	// Applies only to budgets without a selector.
	UserId *string `json:"user_id,omitempty"`
	// Fraction of capacity at which to issue a warning.
	WarningThreshold *float64 `json:"warning_threshold,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAiGatewayBudgetUpdateAttributes instantiates a new AiGatewayBudgetUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAiGatewayBudgetUpdateAttributes() *AiGatewayBudgetUpdateAttributes {
	this := AiGatewayBudgetUpdateAttributes{}
	var applyToCurrentPeriod bool = false
	this.ApplyToCurrentPeriod = &applyToCurrentPeriod
	var trackExisting bool = false
	this.TrackExisting = &trackExisting
	return &this
}

// NewAiGatewayBudgetUpdateAttributesWithDefaults instantiates a new AiGatewayBudgetUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAiGatewayBudgetUpdateAttributesWithDefaults() *AiGatewayBudgetUpdateAttributes {
	this := AiGatewayBudgetUpdateAttributes{}
	var applyToCurrentPeriod bool = false
	this.ApplyToCurrentPeriod = &applyToCurrentPeriod
	var trackExisting bool = false
	this.TrackExisting = &trackExisting
	return &this
}

// GetApplyToCurrentPeriod returns the ApplyToCurrentPeriod field value if set, zero value otherwise.
func (o *AiGatewayBudgetUpdateAttributes) GetApplyToCurrentPeriod() bool {
	if o == nil || o.ApplyToCurrentPeriod == nil {
		var ret bool
		return ret
	}
	return *o.ApplyToCurrentPeriod
}

// GetApplyToCurrentPeriodOk returns a tuple with the ApplyToCurrentPeriod field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetUpdateAttributes) GetApplyToCurrentPeriodOk() (*bool, bool) {
	if o == nil || o.ApplyToCurrentPeriod == nil {
		return nil, false
	}
	return o.ApplyToCurrentPeriod, true
}

// HasApplyToCurrentPeriod returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasApplyToCurrentPeriod() bool {
	return o != nil && o.ApplyToCurrentPeriod != nil
}

// SetApplyToCurrentPeriod gets a reference to the given bool and assigns it to the ApplyToCurrentPeriod field.
func (o *AiGatewayBudgetUpdateAttributes) SetApplyToCurrentPeriod(v bool) {
	o.ApplyToCurrentPeriod = &v
}

// GetCapacityMicrocents returns the CapacityMicrocents field value if set, zero value otherwise.
func (o *AiGatewayBudgetUpdateAttributes) GetCapacityMicrocents() int64 {
	if o == nil || o.CapacityMicrocents == nil {
		var ret int64
		return ret
	}
	return *o.CapacityMicrocents
}

// GetCapacityMicrocentsOk returns a tuple with the CapacityMicrocents field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetUpdateAttributes) GetCapacityMicrocentsOk() (*int64, bool) {
	if o == nil || o.CapacityMicrocents == nil {
		return nil, false
	}
	return o.CapacityMicrocents, true
}

// HasCapacityMicrocents returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasCapacityMicrocents() bool {
	return o != nil && o.CapacityMicrocents != nil
}

// SetCapacityMicrocents gets a reference to the given int64 and assigns it to the CapacityMicrocents field.
func (o *AiGatewayBudgetUpdateAttributes) SetCapacityMicrocents(v int64) {
	o.CapacityMicrocents = &v
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *AiGatewayBudgetUpdateAttributes) GetEnabled() bool {
	if o == nil || o.Enabled == nil {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetUpdateAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil || o.Enabled == nil {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasEnabled() bool {
	return o != nil && o.Enabled != nil
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *AiGatewayBudgetUpdateAttributes) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetEnforcement returns the Enforcement field value if set, zero value otherwise.
func (o *AiGatewayBudgetUpdateAttributes) GetEnforcement() AiGatewayBudgetEnforcement {
	if o == nil || o.Enforcement == nil {
		var ret AiGatewayBudgetEnforcement
		return ret
	}
	return *o.Enforcement
}

// GetEnforcementOk returns a tuple with the Enforcement field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetUpdateAttributes) GetEnforcementOk() (*AiGatewayBudgetEnforcement, bool) {
	if o == nil || o.Enforcement == nil {
		return nil, false
	}
	return o.Enforcement, true
}

// HasEnforcement returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasEnforcement() bool {
	return o != nil && o.Enforcement != nil
}

// SetEnforcement gets a reference to the given AiGatewayBudgetEnforcement and assigns it to the Enforcement field.
func (o *AiGatewayBudgetUpdateAttributes) SetEnforcement(v AiGatewayBudgetEnforcement) {
	o.Enforcement = &v
}

// GetExpectedScopeUpdatedAt returns the ExpectedScopeUpdatedAt field value if set, zero value otherwise.
func (o *AiGatewayBudgetUpdateAttributes) GetExpectedScopeUpdatedAt() string {
	if o == nil || o.ExpectedScopeUpdatedAt == nil {
		var ret string
		return ret
	}
	return *o.ExpectedScopeUpdatedAt
}

// GetExpectedScopeUpdatedAtOk returns a tuple with the ExpectedScopeUpdatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetUpdateAttributes) GetExpectedScopeUpdatedAtOk() (*string, bool) {
	if o == nil || o.ExpectedScopeUpdatedAt == nil {
		return nil, false
	}
	return o.ExpectedScopeUpdatedAt, true
}

// HasExpectedScopeUpdatedAt returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasExpectedScopeUpdatedAt() bool {
	return o != nil && o.ExpectedScopeUpdatedAt != nil
}

// SetExpectedScopeUpdatedAt gets a reference to the given string and assigns it to the ExpectedScopeUpdatedAt field.
func (o *AiGatewayBudgetUpdateAttributes) SetExpectedScopeUpdatedAt(v string) {
	o.ExpectedScopeUpdatedAt = &v
}

// GetMonitorTags returns the MonitorTags field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AiGatewayBudgetUpdateAttributes) GetMonitorTags() []string {
	if o == nil || o.MonitorTags.Get() == nil {
		var ret []string
		return ret
	}
	return *o.MonitorTags.Get()
}

// GetMonitorTagsOk returns a tuple with the MonitorTags field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AiGatewayBudgetUpdateAttributes) GetMonitorTagsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return o.MonitorTags.Get(), o.MonitorTags.IsSet()
}

// HasMonitorTags returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasMonitorTags() bool {
	return o != nil && o.MonitorTags.IsSet()
}

// SetMonitorTags gets a reference to the given datadog.NullableList[string] and assigns it to the MonitorTags field.
func (o *AiGatewayBudgetUpdateAttributes) SetMonitorTags(v []string) {
	o.MonitorTags.Set(&v)
}

// SetMonitorTagsNil sets the value for MonitorTags to be an explicit nil.
func (o *AiGatewayBudgetUpdateAttributes) SetMonitorTagsNil() {
	o.MonitorTags.Set(nil)
}

// UnsetMonitorTags ensures that no value is present for MonitorTags, not even an explicit nil.
func (o *AiGatewayBudgetUpdateAttributes) UnsetMonitorTags() {
	o.MonitorTags.Unset()
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *AiGatewayBudgetUpdateAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetUpdateAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *AiGatewayBudgetUpdateAttributes) SetName(v string) {
	o.Name = &v
}

// GetReason returns the Reason field value if set, zero value otherwise.
func (o *AiGatewayBudgetUpdateAttributes) GetReason() string {
	if o == nil || o.Reason == nil {
		var ret string
		return ret
	}
	return *o.Reason
}

// GetReasonOk returns a tuple with the Reason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetUpdateAttributes) GetReasonOk() (*string, bool) {
	if o == nil || o.Reason == nil {
		return nil, false
	}
	return o.Reason, true
}

// HasReason returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasReason() bool {
	return o != nil && o.Reason != nil
}

// SetReason gets a reference to the given string and assigns it to the Reason field.
func (o *AiGatewayBudgetUpdateAttributes) SetReason(v string) {
	o.Reason = &v
}

// GetSelector returns the Selector field value if set, zero value otherwise.
func (o *AiGatewayBudgetUpdateAttributes) GetSelector() []AiGatewayBudgetSelectorEntry {
	if o == nil || o.Selector == nil {
		var ret []AiGatewayBudgetSelectorEntry
		return ret
	}
	return o.Selector
}

// GetSelectorOk returns a tuple with the Selector field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetUpdateAttributes) GetSelectorOk() (*[]AiGatewayBudgetSelectorEntry, bool) {
	if o == nil || o.Selector == nil {
		return nil, false
	}
	return &o.Selector, true
}

// HasSelector returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasSelector() bool {
	return o != nil && o.Selector != nil
}

// SetSelector gets a reference to the given []AiGatewayBudgetSelectorEntry and assigns it to the Selector field.
func (o *AiGatewayBudgetUpdateAttributes) SetSelector(v []AiGatewayBudgetSelectorEntry) {
	o.Selector = v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *AiGatewayBudgetUpdateAttributes) GetTags() map[string]string {
	if o == nil || o.Tags == nil {
		var ret map[string]string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetUpdateAttributes) GetTagsOk() (*map[string]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given map[string]string and assigns it to the Tags field.
func (o *AiGatewayBudgetUpdateAttributes) SetTags(v map[string]string) {
	o.Tags = v
}

// GetTeamId returns the TeamId field value if set, zero value otherwise.
func (o *AiGatewayBudgetUpdateAttributes) GetTeamId() string {
	if o == nil || o.TeamId == nil {
		var ret string
		return ret
	}
	return *o.TeamId
}

// GetTeamIdOk returns a tuple with the TeamId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetUpdateAttributes) GetTeamIdOk() (*string, bool) {
	if o == nil || o.TeamId == nil {
		return nil, false
	}
	return o.TeamId, true
}

// HasTeamId returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasTeamId() bool {
	return o != nil && o.TeamId != nil
}

// SetTeamId gets a reference to the given string and assigns it to the TeamId field.
func (o *AiGatewayBudgetUpdateAttributes) SetTeamId(v string) {
	o.TeamId = &v
}

// GetTrackExisting returns the TrackExisting field value if set, zero value otherwise.
func (o *AiGatewayBudgetUpdateAttributes) GetTrackExisting() bool {
	if o == nil || o.TrackExisting == nil {
		var ret bool
		return ret
	}
	return *o.TrackExisting
}

// GetTrackExistingOk returns a tuple with the TrackExisting field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetUpdateAttributes) GetTrackExistingOk() (*bool, bool) {
	if o == nil || o.TrackExisting == nil {
		return nil, false
	}
	return o.TrackExisting, true
}

// HasTrackExisting returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasTrackExisting() bool {
	return o != nil && o.TrackExisting != nil
}

// SetTrackExisting gets a reference to the given bool and assigns it to the TrackExisting field.
func (o *AiGatewayBudgetUpdateAttributes) SetTrackExisting(v bool) {
	o.TrackExisting = &v
}

// GetUserId returns the UserId field value if set, zero value otherwise.
func (o *AiGatewayBudgetUpdateAttributes) GetUserId() string {
	if o == nil || o.UserId == nil {
		var ret string
		return ret
	}
	return *o.UserId
}

// GetUserIdOk returns a tuple with the UserId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetUpdateAttributes) GetUserIdOk() (*string, bool) {
	if o == nil || o.UserId == nil {
		return nil, false
	}
	return o.UserId, true
}

// HasUserId returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasUserId() bool {
	return o != nil && o.UserId != nil
}

// SetUserId gets a reference to the given string and assigns it to the UserId field.
func (o *AiGatewayBudgetUpdateAttributes) SetUserId(v string) {
	o.UserId = &v
}

// GetWarningThreshold returns the WarningThreshold field value if set, zero value otherwise.
func (o *AiGatewayBudgetUpdateAttributes) GetWarningThreshold() float64 {
	if o == nil || o.WarningThreshold == nil {
		var ret float64
		return ret
	}
	return *o.WarningThreshold
}

// GetWarningThresholdOk returns a tuple with the WarningThreshold field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetUpdateAttributes) GetWarningThresholdOk() (*float64, bool) {
	if o == nil || o.WarningThreshold == nil {
		return nil, false
	}
	return o.WarningThreshold, true
}

// HasWarningThreshold returns a boolean if a field has been set.
func (o *AiGatewayBudgetUpdateAttributes) HasWarningThreshold() bool {
	return o != nil && o.WarningThreshold != nil
}

// SetWarningThreshold gets a reference to the given float64 and assigns it to the WarningThreshold field.
func (o *AiGatewayBudgetUpdateAttributes) SetWarningThreshold(v float64) {
	o.WarningThreshold = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AiGatewayBudgetUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ApplyToCurrentPeriod != nil {
		toSerialize["apply_to_current_period"] = o.ApplyToCurrentPeriod
	}
	if o.CapacityMicrocents != nil {
		toSerialize["capacity_microcents"] = o.CapacityMicrocents
	}
	if o.Enabled != nil {
		toSerialize["enabled"] = o.Enabled
	}
	if o.Enforcement != nil {
		toSerialize["enforcement"] = o.Enforcement
	}
	if o.ExpectedScopeUpdatedAt != nil {
		toSerialize["expected_scope_updated_at"] = o.ExpectedScopeUpdatedAt
	}
	if o.MonitorTags.IsSet() {
		toSerialize["monitor_tags"] = o.MonitorTags.Get()
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Reason != nil {
		toSerialize["reason"] = o.Reason
	}
	if o.Selector != nil {
		toSerialize["selector"] = o.Selector
	}
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	if o.TeamId != nil {
		toSerialize["team_id"] = o.TeamId
	}
	if o.TrackExisting != nil {
		toSerialize["track_existing"] = o.TrackExisting
	}
	if o.UserId != nil {
		toSerialize["user_id"] = o.UserId
	}
	if o.WarningThreshold != nil {
		toSerialize["warning_threshold"] = o.WarningThreshold
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AiGatewayBudgetUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ApplyToCurrentPeriod   *bool                          `json:"apply_to_current_period,omitempty"`
		CapacityMicrocents     *int64                         `json:"capacity_microcents,omitempty"`
		Enabled                *bool                          `json:"enabled,omitempty"`
		Enforcement            *AiGatewayBudgetEnforcement    `json:"enforcement,omitempty"`
		ExpectedScopeUpdatedAt *string                        `json:"expected_scope_updated_at,omitempty"`
		MonitorTags            datadog.NullableList[string]   `json:"monitor_tags,omitempty"`
		Name                   *string                        `json:"name,omitempty"`
		Reason                 *string                        `json:"reason,omitempty"`
		Selector               []AiGatewayBudgetSelectorEntry `json:"selector,omitempty"`
		Tags                   map[string]string              `json:"tags,omitempty"`
		TeamId                 *string                        `json:"team_id,omitempty"`
		TrackExisting          *bool                          `json:"track_existing,omitempty"`
		UserId                 *string                        `json:"user_id,omitempty"`
		WarningThreshold       *float64                       `json:"warning_threshold,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"apply_to_current_period", "capacity_microcents", "enabled", "enforcement", "expected_scope_updated_at", "monitor_tags", "name", "reason", "selector", "tags", "team_id", "track_existing", "user_id", "warning_threshold"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ApplyToCurrentPeriod = all.ApplyToCurrentPeriod
	o.CapacityMicrocents = all.CapacityMicrocents
	o.Enabled = all.Enabled
	if all.Enforcement != nil && !all.Enforcement.IsValid() {
		hasInvalidField = true
	} else {
		o.Enforcement = all.Enforcement
	}
	o.ExpectedScopeUpdatedAt = all.ExpectedScopeUpdatedAt
	o.MonitorTags = all.MonitorTags
	o.Name = all.Name
	o.Reason = all.Reason
	o.Selector = all.Selector
	o.Tags = all.Tags
	o.TeamId = all.TeamId
	o.TrackExisting = all.TrackExisting
	o.UserId = all.UserId
	o.WarningThreshold = all.WarningThreshold

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
