// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ChangeDurationType Change Duration Type.
type ChangeDurationType struct {
	// Type discriminator.
	Type ChangeDurationTypeType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewChangeDurationType instantiates a new ChangeDurationType object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewChangeDurationType(typeVar ChangeDurationTypeType) *ChangeDurationType {
	this := ChangeDurationType{}
	this.Type = typeVar
	return &this
}

// NewChangeDurationTypeWithDefaults instantiates a new ChangeDurationType object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewChangeDurationTypeWithDefaults() *ChangeDurationType {
	this := ChangeDurationType{}
	return &this
}

// GetType returns the Type field value.
func (o *ChangeDurationType) GetType() ChangeDurationTypeType {
	if o == nil {
		var ret ChangeDurationTypeType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ChangeDurationType) GetTypeOk() (*ChangeDurationTypeType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ChangeDurationType) SetType(v ChangeDurationTypeType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ChangeDurationType) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ChangeDurationType) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Type *ChangeDurationTypeType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}

	hasInvalidField := false
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
