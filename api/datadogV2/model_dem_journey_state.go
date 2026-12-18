// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DemJourneyState The current technical health of the journey, evaluated from its contributing signals. Technical health is separate from journey conversion and observed user outcomes. An unknown or no-data state doesn't indicate a specific cause.
type DemJourneyState struct {
	// The overall technical health category of the journey, such as `good`. The list of categories can expand, so don't treat unrecognized values as healthy.
	Kind *string `json:"kind,omitempty"`
	// The time of the most recent change to the health category, if available. This value doesn't reflect when each contributing metric was observed.
	LastChangedAt *time.Time `json:"last_changed_at,omitempty"`
	// The technical signals that contribute to this health state. This list doesn't include every configured relationship and isn't a count of triggered monitors.
	Signals []DemJourneySignal `json:"signals,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewDemJourneyState instantiates a new DemJourneyState object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDemJourneyState() *DemJourneyState {
	this := DemJourneyState{}
	return &this
}

// NewDemJourneyStateWithDefaults instantiates a new DemJourneyState object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDemJourneyStateWithDefaults() *DemJourneyState {
	this := DemJourneyState{}
	return &this
}

// GetKind returns the Kind field value if set, zero value otherwise.
func (o *DemJourneyState) GetKind() string {
	if o == nil || o.Kind == nil {
		var ret string
		return ret
	}
	return *o.Kind
}

// GetKindOk returns a tuple with the Kind field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DemJourneyState) GetKindOk() (*string, bool) {
	if o == nil || o.Kind == nil {
		return nil, false
	}
	return o.Kind, true
}

// HasKind returns a boolean if a field has been set.
func (o *DemJourneyState) HasKind() bool {
	return o != nil && o.Kind != nil
}

// SetKind gets a reference to the given string and assigns it to the Kind field.
func (o *DemJourneyState) SetKind(v string) {
	o.Kind = &v
}

// GetLastChangedAt returns the LastChangedAt field value if set, zero value otherwise.
func (o *DemJourneyState) GetLastChangedAt() time.Time {
	if o == nil || o.LastChangedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.LastChangedAt
}

// GetLastChangedAtOk returns a tuple with the LastChangedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DemJourneyState) GetLastChangedAtOk() (*time.Time, bool) {
	if o == nil || o.LastChangedAt == nil {
		return nil, false
	}
	return o.LastChangedAt, true
}

// HasLastChangedAt returns a boolean if a field has been set.
func (o *DemJourneyState) HasLastChangedAt() bool {
	return o != nil && o.LastChangedAt != nil
}

// SetLastChangedAt gets a reference to the given time.Time and assigns it to the LastChangedAt field.
func (o *DemJourneyState) SetLastChangedAt(v time.Time) {
	o.LastChangedAt = &v
}

// GetSignals returns the Signals field value if set, zero value otherwise.
func (o *DemJourneyState) GetSignals() []DemJourneySignal {
	if o == nil || o.Signals == nil {
		var ret []DemJourneySignal
		return ret
	}
	return o.Signals
}

// GetSignalsOk returns a tuple with the Signals field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DemJourneyState) GetSignalsOk() (*[]DemJourneySignal, bool) {
	if o == nil || o.Signals == nil {
		return nil, false
	}
	return &o.Signals, true
}

// HasSignals returns a boolean if a field has been set.
func (o *DemJourneyState) HasSignals() bool {
	return o != nil && o.Signals != nil
}

// SetSignals gets a reference to the given []DemJourneySignal and assigns it to the Signals field.
func (o *DemJourneyState) SetSignals(v []DemJourneySignal) {
	o.Signals = v
}

// MarshalJSON serializes the struct using spec logic.
func (o DemJourneyState) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Kind != nil {
		toSerialize["kind"] = o.Kind
	}
	if o.LastChangedAt != nil {
		if o.LastChangedAt.Nanosecond() == 0 {
			toSerialize["last_changed_at"] = o.LastChangedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["last_changed_at"] = o.LastChangedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.Signals != nil {
		toSerialize["signals"] = o.Signals
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DemJourneyState) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Kind          *string            `json:"kind,omitempty"`
		LastChangedAt *time.Time         `json:"last_changed_at,omitempty"`
		Signals       []DemJourneySignal `json:"signals,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"kind", "last_changed_at", "signals"})
	} else {
		return err
	}
	o.Kind = all.Kind
	o.LastChangedAt = all.LastChangedAt
	o.Signals = all.Signals

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
