// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SyntheticsListTestsResponsePagination Numbered pagination metadata.
type SyntheticsListTestsResponsePagination struct {
	// The next zero-based page number to request. An explicit `null` means there is no next numbered page.
	// When this field is omitted, continuation is unknown. The next page may contain no readable tests.
	NextNumber datadog.NullableInt64 `json:"next_number,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSyntheticsListTestsResponsePagination instantiates a new SyntheticsListTestsResponsePagination object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSyntheticsListTestsResponsePagination() *SyntheticsListTestsResponsePagination {
	this := SyntheticsListTestsResponsePagination{}
	return &this
}

// NewSyntheticsListTestsResponsePaginationWithDefaults instantiates a new SyntheticsListTestsResponsePagination object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSyntheticsListTestsResponsePaginationWithDefaults() *SyntheticsListTestsResponsePagination {
	this := SyntheticsListTestsResponsePagination{}
	return &this
}

// GetNextNumber returns the NextNumber field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SyntheticsListTestsResponsePagination) GetNextNumber() int64 {
	if o == nil || o.NextNumber.Get() == nil {
		var ret int64
		return ret
	}
	return *o.NextNumber.Get()
}

// GetNextNumberOk returns a tuple with the NextNumber field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SyntheticsListTestsResponsePagination) GetNextNumberOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return o.NextNumber.Get(), o.NextNumber.IsSet()
}

// HasNextNumber returns a boolean if a field has been set.
func (o *SyntheticsListTestsResponsePagination) HasNextNumber() bool {
	return o != nil && o.NextNumber.IsSet()
}

// SetNextNumber gets a reference to the given datadog.NullableInt64 and assigns it to the NextNumber field.
func (o *SyntheticsListTestsResponsePagination) SetNextNumber(v int64) {
	o.NextNumber.Set(&v)
}

// SetNextNumberNil sets the value for NextNumber to be an explicit nil.
func (o *SyntheticsListTestsResponsePagination) SetNextNumberNil() {
	o.NextNumber.Set(nil)
}

// UnsetNextNumber ensures that no value is present for NextNumber, not even an explicit nil.
func (o *SyntheticsListTestsResponsePagination) UnsetNextNumber() {
	o.NextNumber.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o SyntheticsListTestsResponsePagination) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.NextNumber.IsSet() {
		toSerialize["next_number"] = o.NextNumber.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SyntheticsListTestsResponsePagination) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		NextNumber datadog.NullableInt64 `json:"next_number,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"next_number"})
	} else {
		return err
	}
	o.NextNumber = all.NextNumber

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
