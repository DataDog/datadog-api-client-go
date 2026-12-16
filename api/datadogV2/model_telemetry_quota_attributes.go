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

// TelemetryQuotaAttributes The attributes of a telemetry quota.
type TelemetryQuotaAttributes struct {
	// The time the quota was created.
	CreatedAt time.Time `json:"created_at"`
	// The UUID of the user who created the quota.
	CreatedBy *uuid.UUID `json:"created_by,omitempty"`
	// The percentage of the limit above which all events are dropped. Omitted when dropping is
	// turned off.
	DroppingThreshold *int32 `json:"dropping_threshold,omitempty"`
	// Whether the quota is enforced.
	Enabled bool `json:"enabled"`
	// The length of the quota window: `daily` or `monthly`. Set when the quota is created; it
	// can't be changed.
	Granularity TelemetryQuotaGranularity `json:"granularity"`
	// The maximum number of events allowed in each quota window.
	Limit int64 `json:"limit"`
	// The name of the quota.
	Name string `json:"name"`
	// The notification thresholds of the quota. At most 10.
	NotificationThresholds []TelemetryQuotaNotificationThreshold `json:"notification_thresholds"`
	// The telemetry source the quota applies to. Set when the quota is created; it can't be changed.
	Origin TelemetryQuotaOrigin `json:"origin"`
	// The percentage of events kept while the quota is sampling. Omitted when sampling is
	// turned off.
	SamplingRate *int32 `json:"sampling_rate,omitempty"`
	// The percentage of the limit above which events are sampled. Omitted when sampling is
	// turned off.
	SamplingThreshold *int32 `json:"sampling_threshold,omitempty"`
	// The current enforcement status of the quota.
	// - `ok`: no notification threshold has been crossed.
	// - `notified`: a notification threshold has been crossed, but events aren't being limited.
	// - `quota_met`: usage has reached the limit, but no sampling or dropping applies yet.
	// - `sampling`: the quota is sampling events.
	// - `dropping`: the quota is dropping events.
	// - `disabled`: the quota isn't enabled.
	Status *TelemetryQuotaStatus `json:"status,omitempty"`
	// The time the quota was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTelemetryQuotaAttributes instantiates a new TelemetryQuotaAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTelemetryQuotaAttributes(createdAt time.Time, enabled bool, granularity TelemetryQuotaGranularity, limit int64, name string, notificationThresholds []TelemetryQuotaNotificationThreshold, origin TelemetryQuotaOrigin, updatedAt time.Time) *TelemetryQuotaAttributes {
	this := TelemetryQuotaAttributes{}
	this.CreatedAt = createdAt
	this.Enabled = enabled
	this.Granularity = granularity
	this.Limit = limit
	this.Name = name
	this.NotificationThresholds = notificationThresholds
	this.Origin = origin
	this.UpdatedAt = updatedAt
	return &this
}

// NewTelemetryQuotaAttributesWithDefaults instantiates a new TelemetryQuotaAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTelemetryQuotaAttributesWithDefaults() *TelemetryQuotaAttributes {
	this := TelemetryQuotaAttributes{}
	return &this
}

// GetCreatedAt returns the CreatedAt field value.
func (o *TelemetryQuotaAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *TelemetryQuotaAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value if set, zero value otherwise.
func (o *TelemetryQuotaAttributes) GetCreatedBy() uuid.UUID {
	if o == nil || o.CreatedBy == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaAttributes) GetCreatedByOk() (*uuid.UUID, bool) {
	if o == nil || o.CreatedBy == nil {
		return nil, false
	}
	return o.CreatedBy, true
}

// HasCreatedBy returns a boolean if a field has been set.
func (o *TelemetryQuotaAttributes) HasCreatedBy() bool {
	return o != nil && o.CreatedBy != nil
}

// SetCreatedBy gets a reference to the given uuid.UUID and assigns it to the CreatedBy field.
func (o *TelemetryQuotaAttributes) SetCreatedBy(v uuid.UUID) {
	o.CreatedBy = &v
}

// GetDroppingThreshold returns the DroppingThreshold field value if set, zero value otherwise.
func (o *TelemetryQuotaAttributes) GetDroppingThreshold() int32 {
	if o == nil || o.DroppingThreshold == nil {
		var ret int32
		return ret
	}
	return *o.DroppingThreshold
}

// GetDroppingThresholdOk returns a tuple with the DroppingThreshold field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaAttributes) GetDroppingThresholdOk() (*int32, bool) {
	if o == nil || o.DroppingThreshold == nil {
		return nil, false
	}
	return o.DroppingThreshold, true
}

// HasDroppingThreshold returns a boolean if a field has been set.
func (o *TelemetryQuotaAttributes) HasDroppingThreshold() bool {
	return o != nil && o.DroppingThreshold != nil
}

// SetDroppingThreshold gets a reference to the given int32 and assigns it to the DroppingThreshold field.
func (o *TelemetryQuotaAttributes) SetDroppingThreshold(v int32) {
	o.DroppingThreshold = &v
}

// GetEnabled returns the Enabled field value.
func (o *TelemetryQuotaAttributes) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *TelemetryQuotaAttributes) SetEnabled(v bool) {
	o.Enabled = v
}

// GetGranularity returns the Granularity field value.
func (o *TelemetryQuotaAttributes) GetGranularity() TelemetryQuotaGranularity {
	if o == nil {
		var ret TelemetryQuotaGranularity
		return ret
	}
	return o.Granularity
}

// GetGranularityOk returns a tuple with the Granularity field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaAttributes) GetGranularityOk() (*TelemetryQuotaGranularity, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Granularity, true
}

// SetGranularity sets field value.
func (o *TelemetryQuotaAttributes) SetGranularity(v TelemetryQuotaGranularity) {
	o.Granularity = v
}

// GetLimit returns the Limit field value.
func (o *TelemetryQuotaAttributes) GetLimit() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Limit
}

// GetLimitOk returns a tuple with the Limit field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaAttributes) GetLimitOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Limit, true
}

// SetLimit sets field value.
func (o *TelemetryQuotaAttributes) SetLimit(v int64) {
	o.Limit = v
}

// GetName returns the Name field value.
func (o *TelemetryQuotaAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *TelemetryQuotaAttributes) SetName(v string) {
	o.Name = v
}

// GetNotificationThresholds returns the NotificationThresholds field value.
func (o *TelemetryQuotaAttributes) GetNotificationThresholds() []TelemetryQuotaNotificationThreshold {
	if o == nil {
		var ret []TelemetryQuotaNotificationThreshold
		return ret
	}
	return o.NotificationThresholds
}

// GetNotificationThresholdsOk returns a tuple with the NotificationThresholds field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaAttributes) GetNotificationThresholdsOk() (*[]TelemetryQuotaNotificationThreshold, bool) {
	if o == nil {
		return nil, false
	}
	return &o.NotificationThresholds, true
}

// SetNotificationThresholds sets field value.
func (o *TelemetryQuotaAttributes) SetNotificationThresholds(v []TelemetryQuotaNotificationThreshold) {
	o.NotificationThresholds = v
}

// GetOrigin returns the Origin field value.
func (o *TelemetryQuotaAttributes) GetOrigin() TelemetryQuotaOrigin {
	if o == nil {
		var ret TelemetryQuotaOrigin
		return ret
	}
	return o.Origin
}

// GetOriginOk returns a tuple with the Origin field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaAttributes) GetOriginOk() (*TelemetryQuotaOrigin, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Origin, true
}

// SetOrigin sets field value.
func (o *TelemetryQuotaAttributes) SetOrigin(v TelemetryQuotaOrigin) {
	o.Origin = v
}

// GetSamplingRate returns the SamplingRate field value if set, zero value otherwise.
func (o *TelemetryQuotaAttributes) GetSamplingRate() int32 {
	if o == nil || o.SamplingRate == nil {
		var ret int32
		return ret
	}
	return *o.SamplingRate
}

// GetSamplingRateOk returns a tuple with the SamplingRate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaAttributes) GetSamplingRateOk() (*int32, bool) {
	if o == nil || o.SamplingRate == nil {
		return nil, false
	}
	return o.SamplingRate, true
}

// HasSamplingRate returns a boolean if a field has been set.
func (o *TelemetryQuotaAttributes) HasSamplingRate() bool {
	return o != nil && o.SamplingRate != nil
}

// SetSamplingRate gets a reference to the given int32 and assigns it to the SamplingRate field.
func (o *TelemetryQuotaAttributes) SetSamplingRate(v int32) {
	o.SamplingRate = &v
}

// GetSamplingThreshold returns the SamplingThreshold field value if set, zero value otherwise.
func (o *TelemetryQuotaAttributes) GetSamplingThreshold() int32 {
	if o == nil || o.SamplingThreshold == nil {
		var ret int32
		return ret
	}
	return *o.SamplingThreshold
}

// GetSamplingThresholdOk returns a tuple with the SamplingThreshold field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaAttributes) GetSamplingThresholdOk() (*int32, bool) {
	if o == nil || o.SamplingThreshold == nil {
		return nil, false
	}
	return o.SamplingThreshold, true
}

// HasSamplingThreshold returns a boolean if a field has been set.
func (o *TelemetryQuotaAttributes) HasSamplingThreshold() bool {
	return o != nil && o.SamplingThreshold != nil
}

// SetSamplingThreshold gets a reference to the given int32 and assigns it to the SamplingThreshold field.
func (o *TelemetryQuotaAttributes) SetSamplingThreshold(v int32) {
	o.SamplingThreshold = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *TelemetryQuotaAttributes) GetStatus() TelemetryQuotaStatus {
	if o == nil || o.Status == nil {
		var ret TelemetryQuotaStatus
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaAttributes) GetStatusOk() (*TelemetryQuotaStatus, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *TelemetryQuotaAttributes) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given TelemetryQuotaStatus and assigns it to the Status field.
func (o *TelemetryQuotaAttributes) SetStatus(v TelemetryQuotaStatus) {
	o.Status = &v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *TelemetryQuotaAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *TelemetryQuotaAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TelemetryQuotaAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.CreatedBy != nil {
		toSerialize["created_by"] = o.CreatedBy
	}
	if o.DroppingThreshold != nil {
		toSerialize["dropping_threshold"] = o.DroppingThreshold
	}
	toSerialize["enabled"] = o.Enabled
	toSerialize["granularity"] = o.Granularity
	toSerialize["limit"] = o.Limit
	toSerialize["name"] = o.Name
	toSerialize["notification_thresholds"] = o.NotificationThresholds
	toSerialize["origin"] = o.Origin
	if o.SamplingRate != nil {
		toSerialize["sampling_rate"] = o.SamplingRate
	}
	if o.SamplingThreshold != nil {
		toSerialize["sampling_threshold"] = o.SamplingThreshold
	}
	if o.Status != nil {
		toSerialize["status"] = o.Status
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
func (o *TelemetryQuotaAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CreatedAt              *time.Time                             `json:"created_at"`
		CreatedBy              *uuid.UUID                             `json:"created_by,omitempty"`
		DroppingThreshold      *int32                                 `json:"dropping_threshold,omitempty"`
		Enabled                *bool                                  `json:"enabled"`
		Granularity            *TelemetryQuotaGranularity             `json:"granularity"`
		Limit                  *int64                                 `json:"limit"`
		Name                   *string                                `json:"name"`
		NotificationThresholds *[]TelemetryQuotaNotificationThreshold `json:"notification_thresholds"`
		Origin                 *TelemetryQuotaOrigin                  `json:"origin"`
		SamplingRate           *int32                                 `json:"sampling_rate,omitempty"`
		SamplingThreshold      *int32                                 `json:"sampling_threshold,omitempty"`
		Status                 *TelemetryQuotaStatus                  `json:"status,omitempty"`
		UpdatedAt              *time.Time                             `json:"updated_at"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	if all.Granularity == nil {
		return fmt.Errorf("required field granularity missing")
	}
	if all.Limit == nil {
		return fmt.Errorf("required field limit missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.NotificationThresholds == nil {
		return fmt.Errorf("required field notification_thresholds missing")
	}
	if all.Origin == nil {
		return fmt.Errorf("required field origin missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updated_at missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"created_at", "created_by", "dropping_threshold", "enabled", "granularity", "limit", "name", "notification_thresholds", "origin", "sampling_rate", "sampling_threshold", "status", "updated_at"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CreatedAt = *all.CreatedAt
	o.CreatedBy = all.CreatedBy
	o.DroppingThreshold = all.DroppingThreshold
	o.Enabled = *all.Enabled
	if !all.Granularity.IsValid() {
		hasInvalidField = true
	} else {
		o.Granularity = *all.Granularity
	}
	o.Limit = *all.Limit
	o.Name = *all.Name
	o.NotificationThresholds = *all.NotificationThresholds
	if !all.Origin.IsValid() {
		hasInvalidField = true
	} else {
		o.Origin = *all.Origin
	}
	o.SamplingRate = all.SamplingRate
	o.SamplingThreshold = all.SamplingThreshold
	if all.Status != nil && !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = all.Status
	}
	o.UpdatedAt = *all.UpdatedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
