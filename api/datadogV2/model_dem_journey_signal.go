// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DemJourneySignal A technical signal that contributes to the journey's health state. A configured association with the journey doesn't guarantee that a signal appears in this response.
type DemJourneySignal struct {
	// Optional signal-specific details. Only details applicable to the signal type and available in this response are populated.
	Detail *DemJourneySignalDetail `json:"detail,omitempty"`
	// The ID of the contributing SLO, not the ID of the related test, test suite, or RUM operation.
	SignalRef *string `json:"signal_ref,omitempty"`
	// The type of the contributing SLO, such as `test_suite_slo` or `operation_slo`.
	SignalType *string `json:"signal_type,omitempty"`
	// The evaluated status of this signal, such as `ok`. An unknown or no-data status doesn't indicate an execution result or a specific cause.
	Status *string `json:"status,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewDemJourneySignal instantiates a new DemJourneySignal object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDemJourneySignal() *DemJourneySignal {
	this := DemJourneySignal{}
	return &this
}

// NewDemJourneySignalWithDefaults instantiates a new DemJourneySignal object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDemJourneySignalWithDefaults() *DemJourneySignal {
	this := DemJourneySignal{}
	return &this
}

// GetDetail returns the Detail field value if set, zero value otherwise.
func (o *DemJourneySignal) GetDetail() DemJourneySignalDetail {
	if o == nil || o.Detail == nil {
		var ret DemJourneySignalDetail
		return ret
	}
	return *o.Detail
}

// GetDetailOk returns a tuple with the Detail field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DemJourneySignal) GetDetailOk() (*DemJourneySignalDetail, bool) {
	if o == nil || o.Detail == nil {
		return nil, false
	}
	return o.Detail, true
}

// HasDetail returns a boolean if a field has been set.
func (o *DemJourneySignal) HasDetail() bool {
	return o != nil && o.Detail != nil
}

// SetDetail gets a reference to the given DemJourneySignalDetail and assigns it to the Detail field.
func (o *DemJourneySignal) SetDetail(v DemJourneySignalDetail) {
	o.Detail = &v
}

// GetSignalRef returns the SignalRef field value if set, zero value otherwise.
func (o *DemJourneySignal) GetSignalRef() string {
	if o == nil || o.SignalRef == nil {
		var ret string
		return ret
	}
	return *o.SignalRef
}

// GetSignalRefOk returns a tuple with the SignalRef field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DemJourneySignal) GetSignalRefOk() (*string, bool) {
	if o == nil || o.SignalRef == nil {
		return nil, false
	}
	return o.SignalRef, true
}

// HasSignalRef returns a boolean if a field has been set.
func (o *DemJourneySignal) HasSignalRef() bool {
	return o != nil && o.SignalRef != nil
}

// SetSignalRef gets a reference to the given string and assigns it to the SignalRef field.
func (o *DemJourneySignal) SetSignalRef(v string) {
	o.SignalRef = &v
}

// GetSignalType returns the SignalType field value if set, zero value otherwise.
func (o *DemJourneySignal) GetSignalType() string {
	if o == nil || o.SignalType == nil {
		var ret string
		return ret
	}
	return *o.SignalType
}

// GetSignalTypeOk returns a tuple with the SignalType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DemJourneySignal) GetSignalTypeOk() (*string, bool) {
	if o == nil || o.SignalType == nil {
		return nil, false
	}
	return o.SignalType, true
}

// HasSignalType returns a boolean if a field has been set.
func (o *DemJourneySignal) HasSignalType() bool {
	return o != nil && o.SignalType != nil
}

// SetSignalType gets a reference to the given string and assigns it to the SignalType field.
func (o *DemJourneySignal) SetSignalType(v string) {
	o.SignalType = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *DemJourneySignal) GetStatus() string {
	if o == nil || o.Status == nil {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DemJourneySignal) GetStatusOk() (*string, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *DemJourneySignal) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *DemJourneySignal) SetStatus(v string) {
	o.Status = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o DemJourneySignal) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Detail != nil {
		toSerialize["detail"] = o.Detail
	}
	if o.SignalRef != nil {
		toSerialize["signal_ref"] = o.SignalRef
	}
	if o.SignalType != nil {
		toSerialize["signal_type"] = o.SignalType
	}
	if o.Status != nil {
		toSerialize["status"] = o.Status
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DemJourneySignal) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Detail     *DemJourneySignalDetail `json:"detail,omitempty"`
		SignalRef  *string                 `json:"signal_ref,omitempty"`
		SignalType *string                 `json:"signal_type,omitempty"`
		Status     *string                 `json:"status,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"detail", "signal_ref", "signal_type", "status"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Detail != nil && all.Detail.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Detail = all.Detail
	o.SignalRef = all.SignalRef
	o.SignalType = all.SignalType
	o.Status = all.Status

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
