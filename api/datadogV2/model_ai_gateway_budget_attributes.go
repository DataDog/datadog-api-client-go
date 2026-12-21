// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AiGatewayBudgetAttributes AI Gateway budget configuration and metadata.
type AiGatewayBudgetAttributes struct {
	// Budget capacity in microcents.
	CapacityMicrocents int64 `json:"capacity_microcents"`
	// Time when the resource was created.
	CreatedAt time.Time `json:"created_at"`
	// Identifier of the principal that created the resource.
	CreatedBy string `json:"created_by"`
	// Whether the resource is enabled.
	Enabled bool `json:"enabled"`
	// Action taken when spend exceeds the budget.
	Enforcement AiGatewayBudgetEnforcement `json:"enforcement"`
	// Datadog monitor ID provisioned for this budget. Null when monitor provisioning was skipped or failed.
	MonitorId datadog.NullableInt64 `json:"monitor_id"`
	// Result of the last attempt to sync the Datadog monitor with this rule. `rejected` means Datadog refused the change, for example because of the organization's monitor tag policy, so the monitor doesn't reflect the latest saved rule. Saving the rule again retries the sync. Absent until the first attempt is recorded.
	MonitorStatus *AiGatewayMonitorStatus `json:"monitor_status,omitempty"`
	// When the last attempt to sync the Datadog monitor finished. Absent until the first attempt is recorded.
	MonitorStatusCheckedAt *time.Time `json:"monitor_status_checked_at,omitempty"`
	// Why Datadog rejected the monitor change. Set only when `monitor_status` is `rejected`.
	MonitorStatusReason *string `json:"monitor_status_reason,omitempty"`
	// Tags added to the budget's Datadog monitor. Empty when there are none.
	MonitorTags []string `json:"monitor_tags,omitempty"`
	// Human-readable resource name.
	Name string `json:"name"`
	// Whether provider or model scope metadata was withheld. Omit unchanged scope fields on an unrelated update to preserve their saved values.
	ScopeRestricted bool `json:"scope_restricted"`
	// Time when the budget's scope (its user, Team, tags, or selector values) last changed. Null if the scope
	// has not changed since the budget was created. Send it back as `expected_scope_updated_at`, or send an empty
	// string when it is null; the comparison uses millisecond precision, so a value that round-trips through a
	// date type with millisecond precision still matches.
	ScopeUpdatedAt datadog.NullableTime `json:"scope_updated_at,omitempty"`
	// Dimension rules for a template budget. A nonempty selector creates independent counters for matched instances. Omit or pass an empty selector for a legacy fixed-scope budget.
	Selector []AiGatewayBudgetSelectorEntry `json:"selector,omitempty"`
	// Request tags that must match for the budget to apply.
	Tags map[string]string `json:"tags"`
	// Optional Datadog Team scope.
	TeamId *uuid.UUID `json:"team_id,omitempty"`
	// Result of the `track_existing` recount. Present on update responses only when the request sets
	// `track_existing` to `true`. A failed recount leaves the other changes, including a scope change, saved.
	// Retry it with another update.
	TrackExistingStatus *AiGatewayBudgetTrackExistingStatus `json:"track_existing_status,omitempty"`
	// Time when the resource was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// User scope. Omitted when the budget is not user-scoped.
	UserId *uuid.UUID `json:"user_id,omitempty"`
	// Fraction of capacity at which to issue a warning.
	WarningThreshold float64 `json:"warning_threshold"`
	// UTC accounting period for a budget.
	WindowPolicy AiGatewayBudgetWindowPolicy `json:"window_policy"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAiGatewayBudgetAttributes instantiates a new AiGatewayBudgetAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAiGatewayBudgetAttributes(capacityMicrocents int64, createdAt time.Time, createdBy string, enabled bool, enforcement AiGatewayBudgetEnforcement, monitorId datadog.NullableInt64, name string, scopeRestricted bool, tags map[string]string, updatedAt time.Time, warningThreshold float64, windowPolicy AiGatewayBudgetWindowPolicy) *AiGatewayBudgetAttributes {
	this := AiGatewayBudgetAttributes{}
	this.CapacityMicrocents = capacityMicrocents
	this.CreatedAt = createdAt
	this.CreatedBy = createdBy
	this.Enabled = enabled
	this.Enforcement = enforcement
	this.MonitorId = monitorId
	this.Name = name
	this.ScopeRestricted = scopeRestricted
	this.Tags = tags
	this.UpdatedAt = updatedAt
	this.WarningThreshold = warningThreshold
	this.WindowPolicy = windowPolicy
	return &this
}

// NewAiGatewayBudgetAttributesWithDefaults instantiates a new AiGatewayBudgetAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAiGatewayBudgetAttributesWithDefaults() *AiGatewayBudgetAttributes {
	this := AiGatewayBudgetAttributes{}
	return &this
}

// GetCapacityMicrocents returns the CapacityMicrocents field value.
func (o *AiGatewayBudgetAttributes) GetCapacityMicrocents() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.CapacityMicrocents
}

// GetCapacityMicrocentsOk returns a tuple with the CapacityMicrocents field value
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetCapacityMicrocentsOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CapacityMicrocents, true
}

// SetCapacityMicrocents sets field value.
func (o *AiGatewayBudgetAttributes) SetCapacityMicrocents(v int64) {
	o.CapacityMicrocents = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *AiGatewayBudgetAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *AiGatewayBudgetAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value.
func (o *AiGatewayBudgetAttributes) GetCreatedBy() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetCreatedByOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedBy, true
}

// SetCreatedBy sets field value.
func (o *AiGatewayBudgetAttributes) SetCreatedBy(v string) {
	o.CreatedBy = v
}

// GetEnabled returns the Enabled field value.
func (o *AiGatewayBudgetAttributes) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *AiGatewayBudgetAttributes) SetEnabled(v bool) {
	o.Enabled = v
}

// GetEnforcement returns the Enforcement field value.
func (o *AiGatewayBudgetAttributes) GetEnforcement() AiGatewayBudgetEnforcement {
	if o == nil {
		var ret AiGatewayBudgetEnforcement
		return ret
	}
	return o.Enforcement
}

// GetEnforcementOk returns a tuple with the Enforcement field value
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetEnforcementOk() (*AiGatewayBudgetEnforcement, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enforcement, true
}

// SetEnforcement sets field value.
func (o *AiGatewayBudgetAttributes) SetEnforcement(v AiGatewayBudgetEnforcement) {
	o.Enforcement = v
}

// GetMonitorId returns the MonitorId field value.
// If the value is explicit nil, the zero value for int64 will be returned.
func (o *AiGatewayBudgetAttributes) GetMonitorId() int64 {
	if o == nil || o.MonitorId.Get() == nil {
		var ret int64
		return ret
	}
	return *o.MonitorId.Get()
}

// GetMonitorIdOk returns a tuple with the MonitorId field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AiGatewayBudgetAttributes) GetMonitorIdOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return o.MonitorId.Get(), o.MonitorId.IsSet()
}

// SetMonitorId sets field value.
func (o *AiGatewayBudgetAttributes) SetMonitorId(v int64) {
	o.MonitorId.Set(&v)
}

// GetMonitorStatus returns the MonitorStatus field value if set, zero value otherwise.
func (o *AiGatewayBudgetAttributes) GetMonitorStatus() AiGatewayMonitorStatus {
	if o == nil || o.MonitorStatus == nil {
		var ret AiGatewayMonitorStatus
		return ret
	}
	return *o.MonitorStatus
}

// GetMonitorStatusOk returns a tuple with the MonitorStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetMonitorStatusOk() (*AiGatewayMonitorStatus, bool) {
	if o == nil || o.MonitorStatus == nil {
		return nil, false
	}
	return o.MonitorStatus, true
}

// HasMonitorStatus returns a boolean if a field has been set.
func (o *AiGatewayBudgetAttributes) HasMonitorStatus() bool {
	return o != nil && o.MonitorStatus != nil
}

// SetMonitorStatus gets a reference to the given AiGatewayMonitorStatus and assigns it to the MonitorStatus field.
func (o *AiGatewayBudgetAttributes) SetMonitorStatus(v AiGatewayMonitorStatus) {
	o.MonitorStatus = &v
}

// GetMonitorStatusCheckedAt returns the MonitorStatusCheckedAt field value if set, zero value otherwise.
func (o *AiGatewayBudgetAttributes) GetMonitorStatusCheckedAt() time.Time {
	if o == nil || o.MonitorStatusCheckedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.MonitorStatusCheckedAt
}

// GetMonitorStatusCheckedAtOk returns a tuple with the MonitorStatusCheckedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetMonitorStatusCheckedAtOk() (*time.Time, bool) {
	if o == nil || o.MonitorStatusCheckedAt == nil {
		return nil, false
	}
	return o.MonitorStatusCheckedAt, true
}

// HasMonitorStatusCheckedAt returns a boolean if a field has been set.
func (o *AiGatewayBudgetAttributes) HasMonitorStatusCheckedAt() bool {
	return o != nil && o.MonitorStatusCheckedAt != nil
}

// SetMonitorStatusCheckedAt gets a reference to the given time.Time and assigns it to the MonitorStatusCheckedAt field.
func (o *AiGatewayBudgetAttributes) SetMonitorStatusCheckedAt(v time.Time) {
	o.MonitorStatusCheckedAt = &v
}

// GetMonitorStatusReason returns the MonitorStatusReason field value if set, zero value otherwise.
func (o *AiGatewayBudgetAttributes) GetMonitorStatusReason() string {
	if o == nil || o.MonitorStatusReason == nil {
		var ret string
		return ret
	}
	return *o.MonitorStatusReason
}

// GetMonitorStatusReasonOk returns a tuple with the MonitorStatusReason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetMonitorStatusReasonOk() (*string, bool) {
	if o == nil || o.MonitorStatusReason == nil {
		return nil, false
	}
	return o.MonitorStatusReason, true
}

// HasMonitorStatusReason returns a boolean if a field has been set.
func (o *AiGatewayBudgetAttributes) HasMonitorStatusReason() bool {
	return o != nil && o.MonitorStatusReason != nil
}

// SetMonitorStatusReason gets a reference to the given string and assigns it to the MonitorStatusReason field.
func (o *AiGatewayBudgetAttributes) SetMonitorStatusReason(v string) {
	o.MonitorStatusReason = &v
}

// GetMonitorTags returns the MonitorTags field value if set, zero value otherwise.
func (o *AiGatewayBudgetAttributes) GetMonitorTags() []string {
	if o == nil || o.MonitorTags == nil {
		var ret []string
		return ret
	}
	return o.MonitorTags
}

// GetMonitorTagsOk returns a tuple with the MonitorTags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetMonitorTagsOk() (*[]string, bool) {
	if o == nil || o.MonitorTags == nil {
		return nil, false
	}
	return &o.MonitorTags, true
}

// HasMonitorTags returns a boolean if a field has been set.
func (o *AiGatewayBudgetAttributes) HasMonitorTags() bool {
	return o != nil && o.MonitorTags != nil
}

// SetMonitorTags gets a reference to the given []string and assigns it to the MonitorTags field.
func (o *AiGatewayBudgetAttributes) SetMonitorTags(v []string) {
	o.MonitorTags = v
}

// GetName returns the Name field value.
func (o *AiGatewayBudgetAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *AiGatewayBudgetAttributes) SetName(v string) {
	o.Name = v
}

// GetScopeRestricted returns the ScopeRestricted field value.
func (o *AiGatewayBudgetAttributes) GetScopeRestricted() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.ScopeRestricted
}

// GetScopeRestrictedOk returns a tuple with the ScopeRestricted field value
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetScopeRestrictedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ScopeRestricted, true
}

// SetScopeRestricted sets field value.
func (o *AiGatewayBudgetAttributes) SetScopeRestricted(v bool) {
	o.ScopeRestricted = v
}

// GetScopeUpdatedAt returns the ScopeUpdatedAt field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AiGatewayBudgetAttributes) GetScopeUpdatedAt() time.Time {
	if o == nil || o.ScopeUpdatedAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ScopeUpdatedAt.Get()
}

// GetScopeUpdatedAtOk returns a tuple with the ScopeUpdatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AiGatewayBudgetAttributes) GetScopeUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ScopeUpdatedAt.Get(), o.ScopeUpdatedAt.IsSet()
}

// HasScopeUpdatedAt returns a boolean if a field has been set.
func (o *AiGatewayBudgetAttributes) HasScopeUpdatedAt() bool {
	return o != nil && o.ScopeUpdatedAt.IsSet()
}

// SetScopeUpdatedAt gets a reference to the given datadog.NullableTime and assigns it to the ScopeUpdatedAt field.
func (o *AiGatewayBudgetAttributes) SetScopeUpdatedAt(v time.Time) {
	o.ScopeUpdatedAt.Set(&v)
}

// SetScopeUpdatedAtNil sets the value for ScopeUpdatedAt to be an explicit nil.
func (o *AiGatewayBudgetAttributes) SetScopeUpdatedAtNil() {
	o.ScopeUpdatedAt.Set(nil)
}

// UnsetScopeUpdatedAt ensures that no value is present for ScopeUpdatedAt, not even an explicit nil.
func (o *AiGatewayBudgetAttributes) UnsetScopeUpdatedAt() {
	o.ScopeUpdatedAt.Unset()
}

// GetSelector returns the Selector field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AiGatewayBudgetAttributes) GetSelector() []AiGatewayBudgetSelectorEntry {
	if o == nil {
		var ret []AiGatewayBudgetSelectorEntry
		return ret
	}
	return o.Selector
}

// GetSelectorOk returns a tuple with the Selector field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AiGatewayBudgetAttributes) GetSelectorOk() (*[]AiGatewayBudgetSelectorEntry, bool) {
	if o == nil || o.Selector == nil {
		return nil, false
	}
	return &o.Selector, true
}

// HasSelector returns a boolean if a field has been set.
func (o *AiGatewayBudgetAttributes) HasSelector() bool {
	return o != nil && o.Selector != nil
}

// SetSelector gets a reference to the given []AiGatewayBudgetSelectorEntry and assigns it to the Selector field.
func (o *AiGatewayBudgetAttributes) SetSelector(v []AiGatewayBudgetSelectorEntry) {
	o.Selector = v
}

// GetTags returns the Tags field value.
func (o *AiGatewayBudgetAttributes) GetTags() map[string]string {
	if o == nil {
		var ret map[string]string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetTagsOk() (*map[string]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Tags, true
}

// SetTags sets field value.
func (o *AiGatewayBudgetAttributes) SetTags(v map[string]string) {
	o.Tags = v
}

// GetTeamId returns the TeamId field value if set, zero value otherwise.
func (o *AiGatewayBudgetAttributes) GetTeamId() uuid.UUID {
	if o == nil || o.TeamId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.TeamId
}

// GetTeamIdOk returns a tuple with the TeamId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetTeamIdOk() (*uuid.UUID, bool) {
	if o == nil || o.TeamId == nil {
		return nil, false
	}
	return o.TeamId, true
}

// HasTeamId returns a boolean if a field has been set.
func (o *AiGatewayBudgetAttributes) HasTeamId() bool {
	return o != nil && o.TeamId != nil
}

// SetTeamId gets a reference to the given uuid.UUID and assigns it to the TeamId field.
func (o *AiGatewayBudgetAttributes) SetTeamId(v uuid.UUID) {
	o.TeamId = &v
}

// GetTrackExistingStatus returns the TrackExistingStatus field value if set, zero value otherwise.
func (o *AiGatewayBudgetAttributes) GetTrackExistingStatus() AiGatewayBudgetTrackExistingStatus {
	if o == nil || o.TrackExistingStatus == nil {
		var ret AiGatewayBudgetTrackExistingStatus
		return ret
	}
	return *o.TrackExistingStatus
}

// GetTrackExistingStatusOk returns a tuple with the TrackExistingStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetTrackExistingStatusOk() (*AiGatewayBudgetTrackExistingStatus, bool) {
	if o == nil || o.TrackExistingStatus == nil {
		return nil, false
	}
	return o.TrackExistingStatus, true
}

// HasTrackExistingStatus returns a boolean if a field has been set.
func (o *AiGatewayBudgetAttributes) HasTrackExistingStatus() bool {
	return o != nil && o.TrackExistingStatus != nil
}

// SetTrackExistingStatus gets a reference to the given AiGatewayBudgetTrackExistingStatus and assigns it to the TrackExistingStatus field.
func (o *AiGatewayBudgetAttributes) SetTrackExistingStatus(v AiGatewayBudgetTrackExistingStatus) {
	o.TrackExistingStatus = &v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *AiGatewayBudgetAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *AiGatewayBudgetAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// GetUserId returns the UserId field value if set, zero value otherwise.
func (o *AiGatewayBudgetAttributes) GetUserId() uuid.UUID {
	if o == nil || o.UserId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.UserId
}

// GetUserIdOk returns a tuple with the UserId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetUserIdOk() (*uuid.UUID, bool) {
	if o == nil || o.UserId == nil {
		return nil, false
	}
	return o.UserId, true
}

// HasUserId returns a boolean if a field has been set.
func (o *AiGatewayBudgetAttributes) HasUserId() bool {
	return o != nil && o.UserId != nil
}

// SetUserId gets a reference to the given uuid.UUID and assigns it to the UserId field.
func (o *AiGatewayBudgetAttributes) SetUserId(v uuid.UUID) {
	o.UserId = &v
}

// GetWarningThreshold returns the WarningThreshold field value.
func (o *AiGatewayBudgetAttributes) GetWarningThreshold() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.WarningThreshold
}

// GetWarningThresholdOk returns a tuple with the WarningThreshold field value
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetWarningThresholdOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.WarningThreshold, true
}

// SetWarningThreshold sets field value.
func (o *AiGatewayBudgetAttributes) SetWarningThreshold(v float64) {
	o.WarningThreshold = v
}

// GetWindowPolicy returns the WindowPolicy field value.
func (o *AiGatewayBudgetAttributes) GetWindowPolicy() AiGatewayBudgetWindowPolicy {
	if o == nil {
		var ret AiGatewayBudgetWindowPolicy
		return ret
	}
	return o.WindowPolicy
}

// GetWindowPolicyOk returns a tuple with the WindowPolicy field value
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetAttributes) GetWindowPolicyOk() (*AiGatewayBudgetWindowPolicy, bool) {
	if o == nil {
		return nil, false
	}
	return &o.WindowPolicy, true
}

// SetWindowPolicy sets field value.
func (o *AiGatewayBudgetAttributes) SetWindowPolicy(v AiGatewayBudgetWindowPolicy) {
	o.WindowPolicy = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AiGatewayBudgetAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["capacity_microcents"] = o.CapacityMicrocents
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["created_by"] = o.CreatedBy
	toSerialize["enabled"] = o.Enabled
	toSerialize["enforcement"] = o.Enforcement
	toSerialize["monitor_id"] = o.MonitorId.Get()
	if o.MonitorStatus != nil {
		toSerialize["monitor_status"] = o.MonitorStatus
	}
	if o.MonitorStatusCheckedAt != nil {
		if o.MonitorStatusCheckedAt.Nanosecond() == 0 {
			toSerialize["monitor_status_checked_at"] = o.MonitorStatusCheckedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["monitor_status_checked_at"] = o.MonitorStatusCheckedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.MonitorStatusReason != nil {
		toSerialize["monitor_status_reason"] = o.MonitorStatusReason
	}
	if o.MonitorTags != nil {
		toSerialize["monitor_tags"] = o.MonitorTags
	}
	toSerialize["name"] = o.Name
	toSerialize["scope_restricted"] = o.ScopeRestricted
	if o.ScopeUpdatedAt.IsSet() {
		toSerialize["scope_updated_at"] = o.ScopeUpdatedAt.Get()
	}
	if o.Selector != nil {
		toSerialize["selector"] = o.Selector
	}
	toSerialize["tags"] = o.Tags
	if o.TeamId != nil {
		toSerialize["team_id"] = o.TeamId
	}
	if o.TrackExistingStatus != nil {
		toSerialize["track_existing_status"] = o.TrackExistingStatus
	}
	if o.UpdatedAt.Nanosecond() == 0 {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.UserId != nil {
		toSerialize["user_id"] = o.UserId
	}
	toSerialize["warning_threshold"] = o.WarningThreshold
	toSerialize["window_policy"] = o.WindowPolicy

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AiGatewayBudgetAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CapacityMicrocents     *int64                              `json:"capacity_microcents"`
		CreatedAt              *time.Time                          `json:"created_at"`
		CreatedBy              *string                             `json:"created_by"`
		Enabled                *bool                               `json:"enabled"`
		Enforcement            *AiGatewayBudgetEnforcement         `json:"enforcement"`
		MonitorId              datadog.NullableInt64               `json:"monitor_id"`
		MonitorStatus          *AiGatewayMonitorStatus             `json:"monitor_status,omitempty"`
		MonitorStatusCheckedAt *time.Time                          `json:"monitor_status_checked_at,omitempty"`
		MonitorStatusReason    *string                             `json:"monitor_status_reason,omitempty"`
		MonitorTags            []string                            `json:"monitor_tags,omitempty"`
		Name                   *string                             `json:"name"`
		ScopeRestricted        *bool                               `json:"scope_restricted"`
		ScopeUpdatedAt         datadog.NullableTime                `json:"scope_updated_at,omitempty"`
		Selector               []AiGatewayBudgetSelectorEntry      `json:"selector,omitempty"`
		Tags                   *map[string]string                  `json:"tags"`
		TeamId                 *uuid.UUID                          `json:"team_id,omitempty"`
		TrackExistingStatus    *AiGatewayBudgetTrackExistingStatus `json:"track_existing_status,omitempty"`
		UpdatedAt              *time.Time                          `json:"updated_at"`
		UserId                 *uuid.UUID                          `json:"user_id,omitempty"`
		WarningThreshold       *float64                            `json:"warning_threshold"`
		WindowPolicy           *AiGatewayBudgetWindowPolicy        `json:"window_policy"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CapacityMicrocents == nil {
		return fmt.Errorf("required field capacity_microcents missing")
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.CreatedBy == nil {
		return fmt.Errorf("required field created_by missing")
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	if all.Enforcement == nil {
		return fmt.Errorf("required field enforcement missing")
	}
	if !all.MonitorId.IsSet() {
		return fmt.Errorf("required field monitor_id missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.ScopeRestricted == nil {
		return fmt.Errorf("required field scope_restricted missing")
	}
	if all.Tags == nil {
		return fmt.Errorf("required field tags missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updated_at missing")
	}
	if all.WarningThreshold == nil {
		return fmt.Errorf("required field warning_threshold missing")
	}
	if all.WindowPolicy == nil {
		return fmt.Errorf("required field window_policy missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"capacity_microcents", "created_at", "created_by", "enabled", "enforcement", "monitor_id", "monitor_status", "monitor_status_checked_at", "monitor_status_reason", "monitor_tags", "name", "scope_restricted", "scope_updated_at", "selector", "tags", "team_id", "track_existing_status", "updated_at", "user_id", "warning_threshold", "window_policy"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CapacityMicrocents = *all.CapacityMicrocents
	o.CreatedAt = *all.CreatedAt
	o.CreatedBy = *all.CreatedBy
	o.Enabled = *all.Enabled
	if !all.Enforcement.IsValid() {
		hasInvalidField = true
	} else {
		o.Enforcement = *all.Enforcement
	}
	o.MonitorId = all.MonitorId
	if all.MonitorStatus != nil && !all.MonitorStatus.IsValid() {
		hasInvalidField = true
	} else {
		o.MonitorStatus = all.MonitorStatus
	}
	o.MonitorStatusCheckedAt = all.MonitorStatusCheckedAt
	o.MonitorStatusReason = all.MonitorStatusReason
	o.MonitorTags = all.MonitorTags
	o.Name = *all.Name
	o.ScopeRestricted = *all.ScopeRestricted
	o.ScopeUpdatedAt = all.ScopeUpdatedAt
	o.Selector = all.Selector
	o.Tags = *all.Tags
	o.TeamId = all.TeamId
	if all.TrackExistingStatus != nil && !all.TrackExistingStatus.IsValid() {
		hasInvalidField = true
	} else {
		o.TrackExistingStatus = all.TrackExistingStatus
	}
	o.UpdatedAt = *all.UpdatedAt
	o.UserId = all.UserId
	o.WarningThreshold = *all.WarningThreshold
	if !all.WindowPolicy.IsValid() {
		hasInvalidField = true
	} else {
		o.WindowPolicy = *all.WindowPolicy
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
