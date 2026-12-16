// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TelemetryQuotaNotificationThreshold A usage percentage at which notifications are sent, and the targets that receive them.
type TelemetryQuotaNotificationThreshold struct {
	// The notification targets, such as `@user@example.com` or `@slack-channel`. Between 1 and 10
	// targets, each at most 200 characters.
	Targets []string `json:"targets"`
	// The percentage of the quota limit at which notifications are sent, from 0 to 150. Each
	// threshold of a quota must be unique.
	Threshold int32 `json:"threshold"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTelemetryQuotaNotificationThreshold instantiates a new TelemetryQuotaNotificationThreshold object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTelemetryQuotaNotificationThreshold(targets []string, threshold int32) *TelemetryQuotaNotificationThreshold {
	this := TelemetryQuotaNotificationThreshold{}
	this.Targets = targets
	this.Threshold = threshold
	return &this
}

// NewTelemetryQuotaNotificationThresholdWithDefaults instantiates a new TelemetryQuotaNotificationThreshold object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTelemetryQuotaNotificationThresholdWithDefaults() *TelemetryQuotaNotificationThreshold {
	this := TelemetryQuotaNotificationThreshold{}
	return &this
}

// GetTargets returns the Targets field value.
func (o *TelemetryQuotaNotificationThreshold) GetTargets() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Targets
}

// GetTargetsOk returns a tuple with the Targets field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaNotificationThreshold) GetTargetsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Targets, true
}

// SetTargets sets field value.
func (o *TelemetryQuotaNotificationThreshold) SetTargets(v []string) {
	o.Targets = v
}

// GetThreshold returns the Threshold field value.
func (o *TelemetryQuotaNotificationThreshold) GetThreshold() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.Threshold
}

// GetThresholdOk returns a tuple with the Threshold field value
// and a boolean to check if the value has been set.
func (o *TelemetryQuotaNotificationThreshold) GetThresholdOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Threshold, true
}

// SetThreshold sets field value.
func (o *TelemetryQuotaNotificationThreshold) SetThreshold(v int32) {
	o.Threshold = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TelemetryQuotaNotificationThreshold) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["targets"] = o.Targets
	toSerialize["threshold"] = o.Threshold

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TelemetryQuotaNotificationThreshold) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Targets   *[]string `json:"targets"`
		Threshold *int32    `json:"threshold"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Targets == nil {
		return fmt.Errorf("required field targets missing")
	}
	if all.Threshold == nil {
		return fmt.Errorf("required field threshold missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"targets", "threshold"})
	} else {
		return err
	}
	o.Targets = *all.Targets
	o.Threshold = *all.Threshold

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
