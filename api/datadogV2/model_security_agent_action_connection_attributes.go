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

// SecurityAgentActionConnectionAttributes Attributes of an external tool action connection binding.
type SecurityAgentActionConnectionAttributes struct {
	// Workflow Automation action connection UUID bound to this external source.
	ConnectionId uuid.UUID `json:"connection_id"`
	// Timestamp when this binding was created.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// Timestamp when Bits Security Analyst last invoked this connection, or `null` if never used.
	LastUse datadog.NullableTime `json:"last_use,omitempty"`
	// Timestamp when this binding was last updated.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentActionConnectionAttributes instantiates a new SecurityAgentActionConnectionAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentActionConnectionAttributes(connectionId uuid.UUID) *SecurityAgentActionConnectionAttributes {
	this := SecurityAgentActionConnectionAttributes{}
	this.ConnectionId = connectionId
	return &this
}

// NewSecurityAgentActionConnectionAttributesWithDefaults instantiates a new SecurityAgentActionConnectionAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentActionConnectionAttributesWithDefaults() *SecurityAgentActionConnectionAttributes {
	this := SecurityAgentActionConnectionAttributes{}
	return &this
}

// GetConnectionId returns the ConnectionId field value.
func (o *SecurityAgentActionConnectionAttributes) GetConnectionId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.ConnectionId
}

// GetConnectionIdOk returns a tuple with the ConnectionId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentActionConnectionAttributes) GetConnectionIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ConnectionId, true
}

// SetConnectionId sets field value.
func (o *SecurityAgentActionConnectionAttributes) SetConnectionId(v uuid.UUID) {
	o.ConnectionId = v
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *SecurityAgentActionConnectionAttributes) GetCreatedAt() time.Time {
	if o == nil || o.CreatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentActionConnectionAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || o.CreatedAt == nil {
		return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *SecurityAgentActionConnectionAttributes) HasCreatedAt() bool {
	return o != nil && o.CreatedAt != nil
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *SecurityAgentActionConnectionAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
}

// GetLastUse returns the LastUse field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SecurityAgentActionConnectionAttributes) GetLastUse() time.Time {
	if o == nil || o.LastUse.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.LastUse.Get()
}

// GetLastUseOk returns a tuple with the LastUse field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityAgentActionConnectionAttributes) GetLastUseOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.LastUse.Get(), o.LastUse.IsSet()
}

// HasLastUse returns a boolean if a field has been set.
func (o *SecurityAgentActionConnectionAttributes) HasLastUse() bool {
	return o != nil && o.LastUse.IsSet()
}

// SetLastUse gets a reference to the given datadog.NullableTime and assigns it to the LastUse field.
func (o *SecurityAgentActionConnectionAttributes) SetLastUse(v time.Time) {
	o.LastUse.Set(&v)
}

// SetLastUseNil sets the value for LastUse to be an explicit nil.
func (o *SecurityAgentActionConnectionAttributes) SetLastUseNil() {
	o.LastUse.Set(nil)
}

// UnsetLastUse ensures that no value is present for LastUse, not even an explicit nil.
func (o *SecurityAgentActionConnectionAttributes) UnsetLastUse() {
	o.LastUse.Unset()
}

// GetUpdatedAt returns the UpdatedAt field value if set, zero value otherwise.
func (o *SecurityAgentActionConnectionAttributes) GetUpdatedAt() time.Time {
	if o == nil || o.UpdatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentActionConnectionAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil || o.UpdatedAt == nil {
		return nil, false
	}
	return o.UpdatedAt, true
}

// HasUpdatedAt returns a boolean if a field has been set.
func (o *SecurityAgentActionConnectionAttributes) HasUpdatedAt() bool {
	return o != nil && o.UpdatedAt != nil
}

// SetUpdatedAt gets a reference to the given time.Time and assigns it to the UpdatedAt field.
func (o *SecurityAgentActionConnectionAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentActionConnectionAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["connection_id"] = o.ConnectionId
	if o.CreatedAt != nil {
		if o.CreatedAt.Nanosecond() == 0 {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.LastUse.IsSet() {
		toSerialize["last_use"] = o.LastUse.Get()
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
func (o *SecurityAgentActionConnectionAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ConnectionId *uuid.UUID           `json:"connection_id"`
		CreatedAt    *time.Time           `json:"created_at,omitempty"`
		LastUse      datadog.NullableTime `json:"last_use,omitempty"`
		UpdatedAt    *time.Time           `json:"updated_at,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ConnectionId == nil {
		return fmt.Errorf("required field connection_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"connection_id", "created_at", "last_use", "updated_at"})
	} else {
		return err
	}
	o.ConnectionId = *all.ConnectionId
	o.CreatedAt = all.CreatedAt
	o.LastUse = all.LastUse
	o.UpdatedAt = all.UpdatedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
