// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DemJourneySignalDetail Optional signal-specific details. Only details applicable to the signal type and available in this response are populated.
type DemJourneySignalDetail struct {
	// The stored SLO burn-rate snapshot, if available. This detail is returned when you get a single journey and can be omitted from search results. An omitted numeric field doesn't mean the value is zero.
	BurnRate *DemJourneyBurnRateSnapshot `json:"burn_rate,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewDemJourneySignalDetail instantiates a new DemJourneySignalDetail object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDemJourneySignalDetail() *DemJourneySignalDetail {
	this := DemJourneySignalDetail{}
	return &this
}

// NewDemJourneySignalDetailWithDefaults instantiates a new DemJourneySignalDetail object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDemJourneySignalDetailWithDefaults() *DemJourneySignalDetail {
	this := DemJourneySignalDetail{}
	return &this
}

// GetBurnRate returns the BurnRate field value if set, zero value otherwise.
func (o *DemJourneySignalDetail) GetBurnRate() DemJourneyBurnRateSnapshot {
	if o == nil || o.BurnRate == nil {
		var ret DemJourneyBurnRateSnapshot
		return ret
	}
	return *o.BurnRate
}

// GetBurnRateOk returns a tuple with the BurnRate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DemJourneySignalDetail) GetBurnRateOk() (*DemJourneyBurnRateSnapshot, bool) {
	if o == nil || o.BurnRate == nil {
		return nil, false
	}
	return o.BurnRate, true
}

// HasBurnRate returns a boolean if a field has been set.
func (o *DemJourneySignalDetail) HasBurnRate() bool {
	return o != nil && o.BurnRate != nil
}

// SetBurnRate gets a reference to the given DemJourneyBurnRateSnapshot and assigns it to the BurnRate field.
func (o *DemJourneySignalDetail) SetBurnRate(v DemJourneyBurnRateSnapshot) {
	o.BurnRate = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o DemJourneySignalDetail) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.BurnRate != nil {
		toSerialize["burn_rate"] = o.BurnRate
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DemJourneySignalDetail) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		BurnRate *DemJourneyBurnRateSnapshot `json:"burn_rate,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"burn_rate"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.BurnRate != nil && all.BurnRate.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.BurnRate = all.BurnRate

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
