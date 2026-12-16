// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TelemetryQuotaUpdateAttributes The attributes of a telemetry quota to update. Omitted attributes keep their current values.
// `origin` and `granularity` can't be changed.
type TelemetryQuotaUpdateAttributes struct {
	// The percentage of the limit above which all events are dropped, from 1 to 150. Must be
	// greater than `sampling_threshold` when both are set. Send `0` to turn off dropping.
	DroppingThreshold *int32 `json:"dropping_threshold,omitempty"`
	// Whether the quota is enforced.
	Enabled *bool `json:"enabled,omitempty"`
	// The maximum number of events allowed in each quota window, from 1 to 1,000,000,000,000.
	Limit *int64 `json:"limit,omitempty"`
	// The name of the quota. At most 200 characters.
	Name *string `json:"name,omitempty"`
	// The notification thresholds of the quota. At most 10.
	NotificationThresholds []TelemetryQuotaNotificationThreshold `json:"notification_thresholds,omitempty"`
	// The percentage of events to keep while the quota is sampling, from 1 to 99. Send `0`
	// with `sampling_threshold` set to `0` to turn off sampling. Not supported for `metrics`
	// quotas.
	SamplingRate *int32 `json:"sampling_rate,omitempty"`
	// The percentage of the limit above which events are sampled, from 1 to 149. Send `0` with
	// `sampling_rate` set to `0` to turn off sampling. Not supported for `metrics` quotas.
	SamplingThreshold *int32 `json:"sampling_threshold,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTelemetryQuotaUpdateAttributes instantiates a new TelemetryQuotaUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTelemetryQuotaUpdateAttributes() *TelemetryQuotaUpdateAttributes {
	this := TelemetryQuotaUpdateAttributes{}
	return &this
}

// NewTelemetryQuotaUpdateAttributesWithDefaults instantiates a new TelemetryQuotaUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTelemetryQuotaUpdateAttributesWithDefaults() *TelemetryQuotaUpdateAttributes {
	this := TelemetryQuotaUpdateAttributes{}
	return &this
}

// GetDroppingThreshold returns the DroppingThreshold field value if set, zero value otherwise.
func (o *TelemetryQuotaUpdateAttributes) GetDroppingThreshold() int32 {
	if o == nil || o.DroppingThreshold == nil {
		var ret int32
		return ret
	}
	return *o.DroppingThreshold
}

// GetDroppingThresholdOk returns a tuple with the DroppingThreshold field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaUpdateAttributes) GetDroppingThresholdOk() (*int32, bool) {
	if o == nil || o.DroppingThreshold == nil {
		return nil, false
	}
	return o.DroppingThreshold, true
}

// HasDroppingThreshold returns a boolean if a field has been set.
func (o *TelemetryQuotaUpdateAttributes) HasDroppingThreshold() bool {
	return o != nil && o.DroppingThreshold != nil
}

// SetDroppingThreshold gets a reference to the given int32 and assigns it to the DroppingThreshold field.
func (o *TelemetryQuotaUpdateAttributes) SetDroppingThreshold(v int32) {
	o.DroppingThreshold = &v
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *TelemetryQuotaUpdateAttributes) GetEnabled() bool {
	if o == nil || o.Enabled == nil {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaUpdateAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil || o.Enabled == nil {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *TelemetryQuotaUpdateAttributes) HasEnabled() bool {
	return o != nil && o.Enabled != nil
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *TelemetryQuotaUpdateAttributes) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetLimit returns the Limit field value if set, zero value otherwise.
func (o *TelemetryQuotaUpdateAttributes) GetLimit() int64 {
	if o == nil || o.Limit == nil {
		var ret int64
		return ret
	}
	return *o.Limit
}

// GetLimitOk returns a tuple with the Limit field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaUpdateAttributes) GetLimitOk() (*int64, bool) {
	if o == nil || o.Limit == nil {
		return nil, false
	}
	return o.Limit, true
}

// HasLimit returns a boolean if a field has been set.
func (o *TelemetryQuotaUpdateAttributes) HasLimit() bool {
	return o != nil && o.Limit != nil
}

// SetLimit gets a reference to the given int64 and assigns it to the Limit field.
func (o *TelemetryQuotaUpdateAttributes) SetLimit(v int64) {
	o.Limit = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *TelemetryQuotaUpdateAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaUpdateAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *TelemetryQuotaUpdateAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *TelemetryQuotaUpdateAttributes) SetName(v string) {
	o.Name = &v
}

// GetNotificationThresholds returns the NotificationThresholds field value if set, zero value otherwise.
func (o *TelemetryQuotaUpdateAttributes) GetNotificationThresholds() []TelemetryQuotaNotificationThreshold {
	if o == nil || o.NotificationThresholds == nil {
		var ret []TelemetryQuotaNotificationThreshold
		return ret
	}
	return o.NotificationThresholds
}

// GetNotificationThresholdsOk returns a tuple with the NotificationThresholds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaUpdateAttributes) GetNotificationThresholdsOk() (*[]TelemetryQuotaNotificationThreshold, bool) {
	if o == nil || o.NotificationThresholds == nil {
		return nil, false
	}
	return &o.NotificationThresholds, true
}

// HasNotificationThresholds returns a boolean if a field has been set.
func (o *TelemetryQuotaUpdateAttributes) HasNotificationThresholds() bool {
	return o != nil && o.NotificationThresholds != nil
}

// SetNotificationThresholds gets a reference to the given []TelemetryQuotaNotificationThreshold and assigns it to the NotificationThresholds field.
func (o *TelemetryQuotaUpdateAttributes) SetNotificationThresholds(v []TelemetryQuotaNotificationThreshold) {
	o.NotificationThresholds = v
}

// GetSamplingRate returns the SamplingRate field value if set, zero value otherwise.
func (o *TelemetryQuotaUpdateAttributes) GetSamplingRate() int32 {
	if o == nil || o.SamplingRate == nil {
		var ret int32
		return ret
	}
	return *o.SamplingRate
}

// GetSamplingRateOk returns a tuple with the SamplingRate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaUpdateAttributes) GetSamplingRateOk() (*int32, bool) {
	if o == nil || o.SamplingRate == nil {
		return nil, false
	}
	return o.SamplingRate, true
}

// HasSamplingRate returns a boolean if a field has been set.
func (o *TelemetryQuotaUpdateAttributes) HasSamplingRate() bool {
	return o != nil && o.SamplingRate != nil
}

// SetSamplingRate gets a reference to the given int32 and assigns it to the SamplingRate field.
func (o *TelemetryQuotaUpdateAttributes) SetSamplingRate(v int32) {
	o.SamplingRate = &v
}

// GetSamplingThreshold returns the SamplingThreshold field value if set, zero value otherwise.
func (o *TelemetryQuotaUpdateAttributes) GetSamplingThreshold() int32 {
	if o == nil || o.SamplingThreshold == nil {
		var ret int32
		return ret
	}
	return *o.SamplingThreshold
}

// GetSamplingThresholdOk returns a tuple with the SamplingThreshold field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaUpdateAttributes) GetSamplingThresholdOk() (*int32, bool) {
	if o == nil || o.SamplingThreshold == nil {
		return nil, false
	}
	return o.SamplingThreshold, true
}

// HasSamplingThreshold returns a boolean if a field has been set.
func (o *TelemetryQuotaUpdateAttributes) HasSamplingThreshold() bool {
	return o != nil && o.SamplingThreshold != nil
}

// SetSamplingThreshold gets a reference to the given int32 and assigns it to the SamplingThreshold field.
func (o *TelemetryQuotaUpdateAttributes) SetSamplingThreshold(v int32) {
	o.SamplingThreshold = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o TelemetryQuotaUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.DroppingThreshold != nil {
		toSerialize["dropping_threshold"] = o.DroppingThreshold
	}
	if o.Enabled != nil {
		toSerialize["enabled"] = o.Enabled
	}
	if o.Limit != nil {
		toSerialize["limit"] = o.Limit
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.NotificationThresholds != nil {
		toSerialize["notification_thresholds"] = o.NotificationThresholds
	}
	if o.SamplingRate != nil {
		toSerialize["sampling_rate"] = o.SamplingRate
	}
	if o.SamplingThreshold != nil {
		toSerialize["sampling_threshold"] = o.SamplingThreshold
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TelemetryQuotaUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DroppingThreshold      *int32                                `json:"dropping_threshold,omitempty"`
		Enabled                *bool                                 `json:"enabled,omitempty"`
		Limit                  *int64                                `json:"limit,omitempty"`
		Name                   *string                               `json:"name,omitempty"`
		NotificationThresholds []TelemetryQuotaNotificationThreshold `json:"notification_thresholds,omitempty"`
		SamplingRate           *int32                                `json:"sampling_rate,omitempty"`
		SamplingThreshold      *int32                                `json:"sampling_threshold,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"dropping_threshold", "enabled", "limit", "name", "notification_thresholds", "sampling_rate", "sampling_threshold"})
	} else {
		return err
	}
	o.DroppingThreshold = all.DroppingThreshold
	o.Enabled = all.Enabled
	o.Limit = all.Limit
	o.Name = all.Name
	o.NotificationThresholds = all.NotificationThresholds
	o.SamplingRate = all.SamplingRate
	o.SamplingThreshold = all.SamplingThreshold

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
