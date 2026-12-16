// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TelemetryQuotaCreateAttributes The attributes of a new telemetry quota. To sample events, set both `sampling_rate` and
// `sampling_threshold`; sampling isn't supported for `metrics` quotas.
type TelemetryQuotaCreateAttributes struct {
	// The percentage of the limit above which all events are dropped, from 1 to 150. Must be
	// greater than `sampling_threshold` when both are set.
	DroppingThreshold *int32 `json:"dropping_threshold,omitempty"`
	// Whether the quota is enforced. Defaults to `true`.
	Enabled *bool `json:"enabled,omitempty"`
	// The length of the quota window: `daily` or `monthly`. Set when the quota is created; it
	// can't be changed.
	Granularity TelemetryQuotaGranularity `json:"granularity"`
	// The maximum number of events allowed in each quota window, from 1 to 1,000,000,000,000.
	Limit int64 `json:"limit"`
	// The name of the quota. At most 200 characters.
	Name string `json:"name"`
	// The notification thresholds of the quota. At most 10.
	NotificationThresholds []TelemetryQuotaNotificationThreshold `json:"notification_thresholds,omitempty"`
	// The telemetry source the quota applies to. Set when the quota is created; it can't be changed.
	Origin TelemetryQuotaOrigin `json:"origin"`
	// The percentage of events to keep while the quota is sampling, from 1 to 99. Requires
	// `sampling_threshold`. Not supported for `metrics` quotas.
	SamplingRate *int32 `json:"sampling_rate,omitempty"`
	// The percentage of the limit above which events are sampled, from 1 to 149. Requires
	// `sampling_rate`. Not supported for `metrics` quotas.
	SamplingThreshold *int32 `json:"sampling_threshold,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTelemetryQuotaCreateAttributes instantiates a new TelemetryQuotaCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTelemetryQuotaCreateAttributes(granularity TelemetryQuotaGranularity, limit int64, name string, origin TelemetryQuotaOrigin) *TelemetryQuotaCreateAttributes {
	this := TelemetryQuotaCreateAttributes{}
	var enabled bool = true
	this.Enabled = &enabled
	this.Granularity = granularity
	this.Limit = limit
	this.Name = name
	this.Origin = origin
	return &this
}

// NewTelemetryQuotaCreateAttributesWithDefaults instantiates a new TelemetryQuotaCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTelemetryQuotaCreateAttributesWithDefaults() *TelemetryQuotaCreateAttributes {
	this := TelemetryQuotaCreateAttributes{}
	var enabled bool = true
	this.Enabled = &enabled
	return &this
}

// GetDroppingThreshold returns the DroppingThreshold field value if set, zero value otherwise.
func (o *TelemetryQuotaCreateAttributes) GetDroppingThreshold() int32 {
	if o == nil || o.DroppingThreshold == nil {
		var ret int32
		return ret
	}
	return *o.DroppingThreshold
}

// GetDroppingThresholdOk returns a tuple with the DroppingThreshold field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaCreateAttributes) GetDroppingThresholdOk() (*int32, bool) {
	if o == nil || o.DroppingThreshold == nil {
		return nil, false
	}
	return o.DroppingThreshold, true
}

// HasDroppingThreshold returns a boolean if a field has been set.
func (o *TelemetryQuotaCreateAttributes) HasDroppingThreshold() bool {
	return o != nil && o.DroppingThreshold != nil
}

// SetDroppingThreshold gets a reference to the given int32 and assigns it to the DroppingThreshold field.
func (o *TelemetryQuotaCreateAttributes) SetDroppingThreshold(v int32) {
	o.DroppingThreshold = &v
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *TelemetryQuotaCreateAttributes) GetEnabled() bool {
	if o == nil || o.Enabled == nil {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaCreateAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil || o.Enabled == nil {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *TelemetryQuotaCreateAttributes) HasEnabled() bool {
	return o != nil && o.Enabled != nil
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *TelemetryQuotaCreateAttributes) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetGranularity returns the Granularity field value.
func (o *TelemetryQuotaCreateAttributes) GetGranularity() TelemetryQuotaGranularity {
	if o == nil {
		var ret TelemetryQuotaGranularity
		return ret
	}
	return o.Granularity
}

// GetGranularityOk returns a tuple with the Granularity field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaCreateAttributes) GetGranularityOk() (*TelemetryQuotaGranularity, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Granularity, true
}

// SetGranularity sets field value.
func (o *TelemetryQuotaCreateAttributes) SetGranularity(v TelemetryQuotaGranularity) {
	o.Granularity = v
}

// GetLimit returns the Limit field value.
func (o *TelemetryQuotaCreateAttributes) GetLimit() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Limit
}

// GetLimitOk returns a tuple with the Limit field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaCreateAttributes) GetLimitOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Limit, true
}

// SetLimit sets field value.
func (o *TelemetryQuotaCreateAttributes) SetLimit(v int64) {
	o.Limit = v
}

// GetName returns the Name field value.
func (o *TelemetryQuotaCreateAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaCreateAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *TelemetryQuotaCreateAttributes) SetName(v string) {
	o.Name = v
}

// GetNotificationThresholds returns the NotificationThresholds field value if set, zero value otherwise.
func (o *TelemetryQuotaCreateAttributes) GetNotificationThresholds() []TelemetryQuotaNotificationThreshold {
	if o == nil || o.NotificationThresholds == nil {
		var ret []TelemetryQuotaNotificationThreshold
		return ret
	}
	return o.NotificationThresholds
}

// GetNotificationThresholdsOk returns a tuple with the NotificationThresholds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaCreateAttributes) GetNotificationThresholdsOk() (*[]TelemetryQuotaNotificationThreshold, bool) {
	if o == nil || o.NotificationThresholds == nil {
		return nil, false
	}
	return &o.NotificationThresholds, true
}

// HasNotificationThresholds returns a boolean if a field has been set.
func (o *TelemetryQuotaCreateAttributes) HasNotificationThresholds() bool {
	return o != nil && o.NotificationThresholds != nil
}

// SetNotificationThresholds gets a reference to the given []TelemetryQuotaNotificationThreshold and assigns it to the NotificationThresholds field.
func (o *TelemetryQuotaCreateAttributes) SetNotificationThresholds(v []TelemetryQuotaNotificationThreshold) {
	o.NotificationThresholds = v
}

// GetOrigin returns the Origin field value.
func (o *TelemetryQuotaCreateAttributes) GetOrigin() TelemetryQuotaOrigin {
	if o == nil {
		var ret TelemetryQuotaOrigin
		return ret
	}
	return o.Origin
}

// GetOriginOk returns a tuple with the Origin field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaCreateAttributes) GetOriginOk() (*TelemetryQuotaOrigin, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Origin, true
}

// SetOrigin sets field value.
func (o *TelemetryQuotaCreateAttributes) SetOrigin(v TelemetryQuotaOrigin) {
	o.Origin = v
}

// GetSamplingRate returns the SamplingRate field value if set, zero value otherwise.
func (o *TelemetryQuotaCreateAttributes) GetSamplingRate() int32 {
	if o == nil || o.SamplingRate == nil {
		var ret int32
		return ret
	}
	return *o.SamplingRate
}

// GetSamplingRateOk returns a tuple with the SamplingRate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaCreateAttributes) GetSamplingRateOk() (*int32, bool) {
	if o == nil || o.SamplingRate == nil {
		return nil, false
	}
	return o.SamplingRate, true
}

// HasSamplingRate returns a boolean if a field has been set.
func (o *TelemetryQuotaCreateAttributes) HasSamplingRate() bool {
	return o != nil && o.SamplingRate != nil
}

// SetSamplingRate gets a reference to the given int32 and assigns it to the SamplingRate field.
func (o *TelemetryQuotaCreateAttributes) SetSamplingRate(v int32) {
	o.SamplingRate = &v
}

// GetSamplingThreshold returns the SamplingThreshold field value if set, zero value otherwise.
func (o *TelemetryQuotaCreateAttributes) GetSamplingThreshold() int32 {
	if o == nil || o.SamplingThreshold == nil {
		var ret int32
		return ret
	}
	return *o.SamplingThreshold
}

// GetSamplingThresholdOk returns a tuple with the SamplingThreshold field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaCreateAttributes) GetSamplingThresholdOk() (*int32, bool) {
	if o == nil || o.SamplingThreshold == nil {
		return nil, false
	}
	return o.SamplingThreshold, true
}

// HasSamplingThreshold returns a boolean if a field has been set.
func (o *TelemetryQuotaCreateAttributes) HasSamplingThreshold() bool {
	return o != nil && o.SamplingThreshold != nil
}

// SetSamplingThreshold gets a reference to the given int32 and assigns it to the SamplingThreshold field.
func (o *TelemetryQuotaCreateAttributes) SetSamplingThreshold(v int32) {
	o.SamplingThreshold = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o TelemetryQuotaCreateAttributes) MarshalJSON() ([]byte, error) {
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
	toSerialize["granularity"] = o.Granularity
	toSerialize["limit"] = o.Limit
	toSerialize["name"] = o.Name
	if o.NotificationThresholds != nil {
		toSerialize["notification_thresholds"] = o.NotificationThresholds
	}
	toSerialize["origin"] = o.Origin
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
func (o *TelemetryQuotaCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DroppingThreshold      *int32                                `json:"dropping_threshold,omitempty"`
		Enabled                *bool                                 `json:"enabled,omitempty"`
		Granularity            *TelemetryQuotaGranularity            `json:"granularity"`
		Limit                  *int64                                `json:"limit"`
		Name                   *string                               `json:"name"`
		NotificationThresholds []TelemetryQuotaNotificationThreshold `json:"notification_thresholds,omitempty"`
		Origin                 *TelemetryQuotaOrigin                 `json:"origin"`
		SamplingRate           *int32                                `json:"sampling_rate,omitempty"`
		SamplingThreshold      *int32                                `json:"sampling_threshold,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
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
	if all.Origin == nil {
		return fmt.Errorf("required field origin missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"dropping_threshold", "enabled", "granularity", "limit", "name", "notification_thresholds", "origin", "sampling_rate", "sampling_threshold"})
	} else {
		return err
	}

	hasInvalidField := false
	o.DroppingThreshold = all.DroppingThreshold
	o.Enabled = all.Enabled
	if !all.Granularity.IsValid() {
		hasInvalidField = true
	} else {
		o.Granularity = *all.Granularity
	}
	o.Limit = *all.Limit
	o.Name = *all.Name
	o.NotificationThresholds = all.NotificationThresholds
	if !all.Origin.IsValid() {
		hasInvalidField = true
	} else {
		o.Origin = *all.Origin
	}
	o.SamplingRate = all.SamplingRate
	o.SamplingThreshold = all.SamplingThreshold

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
