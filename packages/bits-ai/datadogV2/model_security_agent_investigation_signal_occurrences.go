// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityAgentInvestigationSignalOccurrences Signals the same detection rule generated in the 30 days up to the investigation, including this one.
// Absent when the count is unavailable.
type SecurityAgentInvestigationSignalOccurrences struct {
	// Number of signals.
	Count int64 `json:"count"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentInvestigationSignalOccurrences instantiates a new SecurityAgentInvestigationSignalOccurrences object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentInvestigationSignalOccurrences(count int64) *SecurityAgentInvestigationSignalOccurrences {
	this := SecurityAgentInvestigationSignalOccurrences{}
	this.Count = count
	return &this
}

// NewSecurityAgentInvestigationSignalOccurrencesWithDefaults instantiates a new SecurityAgentInvestigationSignalOccurrences object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentInvestigationSignalOccurrencesWithDefaults() *SecurityAgentInvestigationSignalOccurrences {
	this := SecurityAgentInvestigationSignalOccurrences{}
	return &this
}

// GetCount returns the Count field value.
func (o *SecurityAgentInvestigationSignalOccurrences) GetCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Count
}

// GetCountOk returns a tuple with the Count field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentInvestigationSignalOccurrences) GetCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Count, true
}

// SetCount sets field value.
func (o *SecurityAgentInvestigationSignalOccurrences) SetCount(v int64) {
	o.Count = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentInvestigationSignalOccurrences) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["count"] = o.Count

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentInvestigationSignalOccurrences) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Count *int64 `json:"count"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Count == nil {
		return fmt.Errorf("required field count missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"count"})
	} else {
		return err
	}
	o.Count = *all.Count

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
