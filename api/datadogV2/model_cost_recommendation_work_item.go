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

// CostRecommendationWorkItem The Cloud Cost Management work item tracking the recommendation. Omitted when the recommendation
// has no work item. Use its `key` with the Case Management API to read or update the work item.
type CostRecommendationWorkItem struct {
	// UUID of the work item's case. Required by the Case Management link-cases and watch APIs, which
	// do not accept the key.
	Id uuid.UUID `json:"id"`
	// Key of the work item (for example, `CCM-123`).
	Key string `json:"key"`
	// Status of the work item (for example, `Open`, `In Progress`, `Completed`, or `Dismissed`). It
	// follows the same live rules as the recommendation's `status`.
	Status string `json:"status"`
	// Time the work item was last updated. Omitted when unknown.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCostRecommendationWorkItem instantiates a new CostRecommendationWorkItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCostRecommendationWorkItem(id uuid.UUID, key string, status string) *CostRecommendationWorkItem {
	this := CostRecommendationWorkItem{}
	this.Id = id
	this.Key = key
	this.Status = status
	return &this
}

// NewCostRecommendationWorkItemWithDefaults instantiates a new CostRecommendationWorkItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCostRecommendationWorkItemWithDefaults() *CostRecommendationWorkItem {
	this := CostRecommendationWorkItem{}
	return &this
}

// GetId returns the Id field value.
func (o *CostRecommendationWorkItem) GetId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *CostRecommendationWorkItem) GetIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *CostRecommendationWorkItem) SetId(v uuid.UUID) {
	o.Id = v
}

// GetKey returns the Key field value.
func (o *CostRecommendationWorkItem) GetKey() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Key
}

// GetKeyOk returns a tuple with the Key field value
// and a boolean to check if the value has been set.
func (o *CostRecommendationWorkItem) GetKeyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Key, true
}

// SetKey sets field value.
func (o *CostRecommendationWorkItem) SetKey(v string) {
	o.Key = v
}

// GetStatus returns the Status field value.
func (o *CostRecommendationWorkItem) GetStatus() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *CostRecommendationWorkItem) GetStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *CostRecommendationWorkItem) SetStatus(v string) {
	o.Status = v
}

// GetUpdatedAt returns the UpdatedAt field value if set, zero value otherwise.
func (o *CostRecommendationWorkItem) GetUpdatedAt() time.Time {
	if o == nil || o.UpdatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationWorkItem) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil || o.UpdatedAt == nil {
		return nil, false
	}
	return o.UpdatedAt, true
}

// HasUpdatedAt returns a boolean if a field has been set.
func (o *CostRecommendationWorkItem) HasUpdatedAt() bool {
	return o != nil && o.UpdatedAt != nil
}

// SetUpdatedAt gets a reference to the given time.Time and assigns it to the UpdatedAt field.
func (o *CostRecommendationWorkItem) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CostRecommendationWorkItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["key"] = o.Key
	toSerialize["status"] = o.Status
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
func (o *CostRecommendationWorkItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id        *uuid.UUID `json:"id"`
		Key       *string    `json:"key"`
		Status    *string    `json:"status"`
		UpdatedAt *time.Time `json:"updated_at,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Key == nil {
		return fmt.Errorf("required field key missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"id", "key", "status", "updated_at"})
	} else {
		return err
	}
	o.Id = *all.Id
	o.Key = *all.Key
	o.Status = *all.Status
	o.UpdatedAt = all.UpdatedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
