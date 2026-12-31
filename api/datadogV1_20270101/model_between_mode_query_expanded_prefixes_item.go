// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// BetweenModeQueryExpandedPrefixesItem Between Mode Query Expanded Prefixes Item.
type BetweenModeQueryExpandedPrefixesItem struct {
	// Events.
	Events []string `json:"events"`
	// Path limit.
	PathLimit *float64 `json:"path_limit,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewBetweenModeQueryExpandedPrefixesItem instantiates a new BetweenModeQueryExpandedPrefixesItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewBetweenModeQueryExpandedPrefixesItem(events []string) *BetweenModeQueryExpandedPrefixesItem {
	this := BetweenModeQueryExpandedPrefixesItem{}
	this.Events = events
	return &this
}

// NewBetweenModeQueryExpandedPrefixesItemWithDefaults instantiates a new BetweenModeQueryExpandedPrefixesItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewBetweenModeQueryExpandedPrefixesItemWithDefaults() *BetweenModeQueryExpandedPrefixesItem {
	this := BetweenModeQueryExpandedPrefixesItem{}
	return &this
}

// GetEvents returns the Events field value.
func (o *BetweenModeQueryExpandedPrefixesItem) GetEvents() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Events
}

// GetEventsOk returns a tuple with the Events field value
// and a boolean to check if the value has been set.
func (o *BetweenModeQueryExpandedPrefixesItem) GetEventsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Events, true
}

// SetEvents sets field value.
func (o *BetweenModeQueryExpandedPrefixesItem) SetEvents(v []string) {
	o.Events = v
}

// GetPathLimit returns the PathLimit field value if set, zero value otherwise.
func (o *BetweenModeQueryExpandedPrefixesItem) GetPathLimit() float64 {
	if o == nil || o.PathLimit == nil {
		var ret float64
		return ret
	}
	return *o.PathLimit
}

// GetPathLimitOk returns a tuple with the PathLimit field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BetweenModeQueryExpandedPrefixesItem) GetPathLimitOk() (*float64, bool) {
	if o == nil || o.PathLimit == nil {
		return nil, false
	}
	return o.PathLimit, true
}

// HasPathLimit returns a boolean if a field has been set.
func (o *BetweenModeQueryExpandedPrefixesItem) HasPathLimit() bool {
	return o != nil && o.PathLimit != nil
}

// SetPathLimit gets a reference to the given float64 and assigns it to the PathLimit field.
func (o *BetweenModeQueryExpandedPrefixesItem) SetPathLimit(v float64) {
	o.PathLimit = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o BetweenModeQueryExpandedPrefixesItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["events"] = o.Events
	if o.PathLimit != nil {
		toSerialize["path_limit"] = o.PathLimit
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *BetweenModeQueryExpandedPrefixesItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Events    *[]string `json:"events"`
		PathLimit *float64  `json:"path_limit,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Events == nil {
		return fmt.Errorf("required field events missing")
	}
	o.Events = *all.Events
	o.PathLimit = all.PathLimit

	return nil
}
