// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// BetweenModeQueryTarget Between Mode Query Target.
type BetweenModeQueryTarget struct {
	// End.
	End string `json:"end"`
	// Start.
	Start string `json:"start"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewBetweenModeQueryTarget instantiates a new BetweenModeQueryTarget object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewBetweenModeQueryTarget(end string, start string) *BetweenModeQueryTarget {
	this := BetweenModeQueryTarget{}
	this.End = end
	this.Start = start
	return &this
}

// NewBetweenModeQueryTargetWithDefaults instantiates a new BetweenModeQueryTarget object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewBetweenModeQueryTargetWithDefaults() *BetweenModeQueryTarget {
	this := BetweenModeQueryTarget{}
	return &this
}

// GetEnd returns the End field value.
func (o *BetweenModeQueryTarget) GetEnd() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.End
}

// GetEndOk returns a tuple with the End field value
// and a boolean to check if the value has been set.
func (o *BetweenModeQueryTarget) GetEndOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.End, true
}

// SetEnd sets field value.
func (o *BetweenModeQueryTarget) SetEnd(v string) {
	o.End = v
}

// GetStart returns the Start field value.
func (o *BetweenModeQueryTarget) GetStart() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Start
}

// GetStartOk returns a tuple with the Start field value
// and a boolean to check if the value has been set.
func (o *BetweenModeQueryTarget) GetStartOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Start, true
}

// SetStart sets field value.
func (o *BetweenModeQueryTarget) SetStart(v string) {
	o.Start = v
}

// MarshalJSON serializes the struct using spec logic.
func (o BetweenModeQueryTarget) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["end"] = o.End
	toSerialize["start"] = o.Start
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *BetweenModeQueryTarget) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		End   *string `json:"end"`
		Start *string `json:"start"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.End == nil {
		return fmt.Errorf("required field end missing")
	}
	if all.Start == nil {
		return fmt.Errorf("required field start missing")
	}
	o.End = *all.End
	o.Start = *all.Start

	return nil
}
