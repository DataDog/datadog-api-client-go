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

// TeamRemappingAttributes Attributes of a team handle remapping.
type TeamRemappingAttributes struct {
	// Timestamp when the remapping became active. Omitted when unset.
	ActivatedAt *time.Time `json:"activated_at,omitempty"`
	// Timestamp when the remapping was created.
	CreatedAt time.Time `json:"created_at"`
	// UUID of the user who created the remapping, if applicable. Omitted when unset.
	CreatedById *uuid.UUID `json:"created_by_id,omitempty"`
	// Mechanism that created the remapping. Known values include `handle_change` (created automatically when a team handle changed) and `api` (created via API). New values may be added in the future; clients must accept unknown `created_via` values.
	CreatedVia string `json:"created_via"`
	// Handle of the destination team at the time the remapping was created.
	DestHandleAtCreation string `json:"dest_handle_at_creation"`
	// Current handle of the destination team.
	DestTeamHandle string `json:"dest_team_handle"`
	// UUID of the destination team that receives traffic for the source handle.
	DestTeamId uuid.UUID `json:"dest_team_id"`
	// Timestamp when the remapping ended. Omitted for active remappings or when unset.
	EndedAt *time.Time `json:"ended_at,omitempty"`
	// UUID of the user who ended the remapping, if applicable. Omitted when unset.
	EndedById *uuid.UUID `json:"ended_by_id,omitempty"`
	// Reason the remapping ended. Omitted while the remapping is active. Known values include `expired` (ended automatically when `expires_at` was reached), `reverted` (the destination team changed its handle back to `source_team_handle`), `dest_deleted` (the destination team was deleted), and `manual` (ended early via the end endpoint). New values may be added in the future; clients must accept unknown `ended_via` values.
	EndedVia *string `json:"ended_via,omitempty"`
	// Timestamp when the remapping is scheduled to expire automatically. Omitted when unset.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// Historical team handle being remapped to the destination team.
	SourceTeamHandle string `json:"source_team_handle"`
	// UUID of the source team, if applicable. Omitted when unset.
	SourceTeamId *uuid.UUID `json:"source_team_id,omitempty"`
	// Current lifecycle status of a team remapping. Internal pending remappings are never exposed.
	Status TeamRemappingStatus `json:"status"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTeamRemappingAttributes instantiates a new TeamRemappingAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTeamRemappingAttributes(createdAt time.Time, createdVia string, destHandleAtCreation string, destTeamHandle string, destTeamId uuid.UUID, sourceTeamHandle string, status TeamRemappingStatus) *TeamRemappingAttributes {
	this := TeamRemappingAttributes{}
	this.CreatedAt = createdAt
	this.CreatedVia = createdVia
	this.DestHandleAtCreation = destHandleAtCreation
	this.DestTeamHandle = destTeamHandle
	this.DestTeamId = destTeamId
	this.SourceTeamHandle = sourceTeamHandle
	this.Status = status
	return &this
}

// NewTeamRemappingAttributesWithDefaults instantiates a new TeamRemappingAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTeamRemappingAttributesWithDefaults() *TeamRemappingAttributes {
	this := TeamRemappingAttributes{}
	return &this
}

// GetActivatedAt returns the ActivatedAt field value if set, zero value otherwise.
func (o *TeamRemappingAttributes) GetActivatedAt() time.Time {
	if o == nil || o.ActivatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.ActivatedAt
}

// GetActivatedAtOk returns a tuple with the ActivatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetActivatedAtOk() (*time.Time, bool) {
	if o == nil || o.ActivatedAt == nil {
		return nil, false
	}
	return o.ActivatedAt, true
}

// HasActivatedAt returns a boolean if a field has been set.
func (o *TeamRemappingAttributes) HasActivatedAt() bool {
	return o != nil && o.ActivatedAt != nil
}

// SetActivatedAt gets a reference to the given time.Time and assigns it to the ActivatedAt field.
func (o *TeamRemappingAttributes) SetActivatedAt(v time.Time) {
	o.ActivatedAt = &v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *TeamRemappingAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *TeamRemappingAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedById returns the CreatedById field value if set, zero value otherwise.
func (o *TeamRemappingAttributes) GetCreatedById() uuid.UUID {
	if o == nil || o.CreatedById == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.CreatedById
}

// GetCreatedByIdOk returns a tuple with the CreatedById field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetCreatedByIdOk() (*uuid.UUID, bool) {
	if o == nil || o.CreatedById == nil {
		return nil, false
	}
	return o.CreatedById, true
}

// HasCreatedById returns a boolean if a field has been set.
func (o *TeamRemappingAttributes) HasCreatedById() bool {
	return o != nil && o.CreatedById != nil
}

// SetCreatedById gets a reference to the given uuid.UUID and assigns it to the CreatedById field.
func (o *TeamRemappingAttributes) SetCreatedById(v uuid.UUID) {
	o.CreatedById = &v
}

// GetCreatedVia returns the CreatedVia field value.
func (o *TeamRemappingAttributes) GetCreatedVia() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CreatedVia
}

// GetCreatedViaOk returns a tuple with the CreatedVia field value
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetCreatedViaOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedVia, true
}

// SetCreatedVia sets field value.
func (o *TeamRemappingAttributes) SetCreatedVia(v string) {
	o.CreatedVia = v
}

// GetDestHandleAtCreation returns the DestHandleAtCreation field value.
func (o *TeamRemappingAttributes) GetDestHandleAtCreation() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.DestHandleAtCreation
}

// GetDestHandleAtCreationOk returns a tuple with the DestHandleAtCreation field value
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetDestHandleAtCreationOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DestHandleAtCreation, true
}

// SetDestHandleAtCreation sets field value.
func (o *TeamRemappingAttributes) SetDestHandleAtCreation(v string) {
	o.DestHandleAtCreation = v
}

// GetDestTeamHandle returns the DestTeamHandle field value.
func (o *TeamRemappingAttributes) GetDestTeamHandle() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.DestTeamHandle
}

// GetDestTeamHandleOk returns a tuple with the DestTeamHandle field value
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetDestTeamHandleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DestTeamHandle, true
}

// SetDestTeamHandle sets field value.
func (o *TeamRemappingAttributes) SetDestTeamHandle(v string) {
	o.DestTeamHandle = v
}

// GetDestTeamId returns the DestTeamId field value.
func (o *TeamRemappingAttributes) GetDestTeamId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.DestTeamId
}

// GetDestTeamIdOk returns a tuple with the DestTeamId field value
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetDestTeamIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DestTeamId, true
}

// SetDestTeamId sets field value.
func (o *TeamRemappingAttributes) SetDestTeamId(v uuid.UUID) {
	o.DestTeamId = v
}

// GetEndedAt returns the EndedAt field value if set, zero value otherwise.
func (o *TeamRemappingAttributes) GetEndedAt() time.Time {
	if o == nil || o.EndedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.EndedAt
}

// GetEndedAtOk returns a tuple with the EndedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetEndedAtOk() (*time.Time, bool) {
	if o == nil || o.EndedAt == nil {
		return nil, false
	}
	return o.EndedAt, true
}

// HasEndedAt returns a boolean if a field has been set.
func (o *TeamRemappingAttributes) HasEndedAt() bool {
	return o != nil && o.EndedAt != nil
}

// SetEndedAt gets a reference to the given time.Time and assigns it to the EndedAt field.
func (o *TeamRemappingAttributes) SetEndedAt(v time.Time) {
	o.EndedAt = &v
}

// GetEndedById returns the EndedById field value if set, zero value otherwise.
func (o *TeamRemappingAttributes) GetEndedById() uuid.UUID {
	if o == nil || o.EndedById == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.EndedById
}

// GetEndedByIdOk returns a tuple with the EndedById field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetEndedByIdOk() (*uuid.UUID, bool) {
	if o == nil || o.EndedById == nil {
		return nil, false
	}
	return o.EndedById, true
}

// HasEndedById returns a boolean if a field has been set.
func (o *TeamRemappingAttributes) HasEndedById() bool {
	return o != nil && o.EndedById != nil
}

// SetEndedById gets a reference to the given uuid.UUID and assigns it to the EndedById field.
func (o *TeamRemappingAttributes) SetEndedById(v uuid.UUID) {
	o.EndedById = &v
}

// GetEndedVia returns the EndedVia field value if set, zero value otherwise.
func (o *TeamRemappingAttributes) GetEndedVia() string {
	if o == nil || o.EndedVia == nil {
		var ret string
		return ret
	}
	return *o.EndedVia
}

// GetEndedViaOk returns a tuple with the EndedVia field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetEndedViaOk() (*string, bool) {
	if o == nil || o.EndedVia == nil {
		return nil, false
	}
	return o.EndedVia, true
}

// HasEndedVia returns a boolean if a field has been set.
func (o *TeamRemappingAttributes) HasEndedVia() bool {
	return o != nil && o.EndedVia != nil
}

// SetEndedVia gets a reference to the given string and assigns it to the EndedVia field.
func (o *TeamRemappingAttributes) SetEndedVia(v string) {
	o.EndedVia = &v
}

// GetExpiresAt returns the ExpiresAt field value if set, zero value otherwise.
func (o *TeamRemappingAttributes) GetExpiresAt() time.Time {
	if o == nil || o.ExpiresAt == nil {
		var ret time.Time
		return ret
	}
	return *o.ExpiresAt
}

// GetExpiresAtOk returns a tuple with the ExpiresAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetExpiresAtOk() (*time.Time, bool) {
	if o == nil || o.ExpiresAt == nil {
		return nil, false
	}
	return o.ExpiresAt, true
}

// HasExpiresAt returns a boolean if a field has been set.
func (o *TeamRemappingAttributes) HasExpiresAt() bool {
	return o != nil && o.ExpiresAt != nil
}

// SetExpiresAt gets a reference to the given time.Time and assigns it to the ExpiresAt field.
func (o *TeamRemappingAttributes) SetExpiresAt(v time.Time) {
	o.ExpiresAt = &v
}

// GetSourceTeamHandle returns the SourceTeamHandle field value.
func (o *TeamRemappingAttributes) GetSourceTeamHandle() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.SourceTeamHandle
}

// GetSourceTeamHandleOk returns a tuple with the SourceTeamHandle field value
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetSourceTeamHandleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceTeamHandle, true
}

// SetSourceTeamHandle sets field value.
func (o *TeamRemappingAttributes) SetSourceTeamHandle(v string) {
	o.SourceTeamHandle = v
}

// GetSourceTeamId returns the SourceTeamId field value if set, zero value otherwise.
func (o *TeamRemappingAttributes) GetSourceTeamId() uuid.UUID {
	if o == nil || o.SourceTeamId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.SourceTeamId
}

// GetSourceTeamIdOk returns a tuple with the SourceTeamId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetSourceTeamIdOk() (*uuid.UUID, bool) {
	if o == nil || o.SourceTeamId == nil {
		return nil, false
	}
	return o.SourceTeamId, true
}

// HasSourceTeamId returns a boolean if a field has been set.
func (o *TeamRemappingAttributes) HasSourceTeamId() bool {
	return o != nil && o.SourceTeamId != nil
}

// SetSourceTeamId gets a reference to the given uuid.UUID and assigns it to the SourceTeamId field.
func (o *TeamRemappingAttributes) SetSourceTeamId(v uuid.UUID) {
	o.SourceTeamId = &v
}

// GetStatus returns the Status field value.
func (o *TeamRemappingAttributes) GetStatus() TeamRemappingStatus {
	if o == nil {
		var ret TeamRemappingStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *TeamRemappingAttributes) GetStatusOk() (*TeamRemappingStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *TeamRemappingAttributes) SetStatus(v TeamRemappingStatus) {
	o.Status = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TeamRemappingAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ActivatedAt != nil {
		if o.ActivatedAt.Nanosecond() == 0 {
			toSerialize["activated_at"] = o.ActivatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["activated_at"] = o.ActivatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.CreatedById != nil {
		toSerialize["created_by_id"] = o.CreatedById
	}
	toSerialize["created_via"] = o.CreatedVia
	toSerialize["dest_handle_at_creation"] = o.DestHandleAtCreation
	toSerialize["dest_team_handle"] = o.DestTeamHandle
	toSerialize["dest_team_id"] = o.DestTeamId
	if o.EndedAt != nil {
		if o.EndedAt.Nanosecond() == 0 {
			toSerialize["ended_at"] = o.EndedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["ended_at"] = o.EndedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.EndedById != nil {
		toSerialize["ended_by_id"] = o.EndedById
	}
	if o.EndedVia != nil {
		toSerialize["ended_via"] = o.EndedVia
	}
	if o.ExpiresAt != nil {
		if o.ExpiresAt.Nanosecond() == 0 {
			toSerialize["expires_at"] = o.ExpiresAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["expires_at"] = o.ExpiresAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	toSerialize["source_team_handle"] = o.SourceTeamHandle
	if o.SourceTeamId != nil {
		toSerialize["source_team_id"] = o.SourceTeamId
	}
	toSerialize["status"] = o.Status

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TeamRemappingAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ActivatedAt          *time.Time           `json:"activated_at,omitempty"`
		CreatedAt            *time.Time           `json:"created_at"`
		CreatedById          *uuid.UUID           `json:"created_by_id,omitempty"`
		CreatedVia           *string              `json:"created_via"`
		DestHandleAtCreation *string              `json:"dest_handle_at_creation"`
		DestTeamHandle       *string              `json:"dest_team_handle"`
		DestTeamId           *uuid.UUID           `json:"dest_team_id"`
		EndedAt              *time.Time           `json:"ended_at,omitempty"`
		EndedById            *uuid.UUID           `json:"ended_by_id,omitempty"`
		EndedVia             *string              `json:"ended_via,omitempty"`
		ExpiresAt            *time.Time           `json:"expires_at,omitempty"`
		SourceTeamHandle     *string              `json:"source_team_handle"`
		SourceTeamId         *uuid.UUID           `json:"source_team_id,omitempty"`
		Status               *TeamRemappingStatus `json:"status"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.CreatedVia == nil {
		return fmt.Errorf("required field created_via missing")
	}
	if all.DestHandleAtCreation == nil {
		return fmt.Errorf("required field dest_handle_at_creation missing")
	}
	if all.DestTeamHandle == nil {
		return fmt.Errorf("required field dest_team_handle missing")
	}
	if all.DestTeamId == nil {
		return fmt.Errorf("required field dest_team_id missing")
	}
	if all.SourceTeamHandle == nil {
		return fmt.Errorf("required field source_team_handle missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"activated_at", "created_at", "created_by_id", "created_via", "dest_handle_at_creation", "dest_team_handle", "dest_team_id", "ended_at", "ended_by_id", "ended_via", "expires_at", "source_team_handle", "source_team_id", "status"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ActivatedAt = all.ActivatedAt
	o.CreatedAt = *all.CreatedAt
	o.CreatedById = all.CreatedById
	o.CreatedVia = *all.CreatedVia
	o.DestHandleAtCreation = *all.DestHandleAtCreation
	o.DestTeamHandle = *all.DestTeamHandle
	o.DestTeamId = *all.DestTeamId
	o.EndedAt = all.EndedAt
	o.EndedById = all.EndedById
	o.EndedVia = all.EndedVia
	o.ExpiresAt = all.ExpiresAt
	o.SourceTeamHandle = *all.SourceTeamHandle
	o.SourceTeamId = all.SourceTeamId
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
