// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// CaseResponse Work item response
type CaseResponse struct {
	// A work item
	Data *Case `json:"data,omitempty"`
	// Users referenced by the `assignee`, `created_by` and `modified_by` relationships of the work item, with their name, email and handle.
	Included []CaseIncludedUser `json:"included,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCaseResponse instantiates a new CaseResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCaseResponse() *CaseResponse {
	this := CaseResponse{}
	return &this
}

// NewCaseResponseWithDefaults instantiates a new CaseResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCaseResponseWithDefaults() *CaseResponse {
	this := CaseResponse{}
	return &this
}

// GetData returns the Data field value if set, zero value otherwise.
func (o *CaseResponse) GetData() Case {
	if o == nil || o.Data == nil {
		var ret Case
		return ret
	}
	return *o.Data
}

// GetDataOk returns a tuple with the Data field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseResponse) GetDataOk() (*Case, bool) {
	if o == nil || o.Data == nil {
		return nil, false
	}
	return o.Data, true
}

// HasData returns a boolean if a field has been set.
func (o *CaseResponse) HasData() bool {
	return o != nil && o.Data != nil
}

// SetData gets a reference to the given Case and assigns it to the Data field.
func (o *CaseResponse) SetData(v Case) {
	o.Data = &v
}

// GetIncluded returns the Included field value if set, zero value otherwise.
func (o *CaseResponse) GetIncluded() []CaseIncludedUser {
	if o == nil || o.Included == nil {
		var ret []CaseIncludedUser
		return ret
	}
	return o.Included
}

// GetIncludedOk returns a tuple with the Included field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CaseResponse) GetIncludedOk() (*[]CaseIncludedUser, bool) {
	if o == nil || o.Included == nil {
		return nil, false
	}
	return &o.Included, true
}

// HasIncluded returns a boolean if a field has been set.
func (o *CaseResponse) HasIncluded() bool {
	return o != nil && o.Included != nil
}

// SetIncluded gets a reference to the given []CaseIncludedUser and assigns it to the Included field.
func (o *CaseResponse) SetIncluded(v []CaseIncludedUser) {
	o.Included = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CaseResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Data != nil {
		toSerialize["data"] = o.Data
	}
	if o.Included != nil {
		toSerialize["included"] = o.Included
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CaseResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data     *Case              `json:"data,omitempty"`
		Included []CaseIncludedUser `json:"included,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"data", "included"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Data != nil && all.Data.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Data = all.Data
	o.Included = all.Included

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
