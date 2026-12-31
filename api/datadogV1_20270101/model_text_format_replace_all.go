// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TextFormatReplaceAll Text Format Replace All.
type TextFormatReplaceAll struct {
	// Type discriminator.
	Type TextFormatReplaceAllType `json:"type"`
	// With.
	With string `json:"with"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewTextFormatReplaceAll instantiates a new TextFormatReplaceAll object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTextFormatReplaceAll(typeVar TextFormatReplaceAllType, with string) *TextFormatReplaceAll {
	this := TextFormatReplaceAll{}
	this.Type = typeVar
	this.With = with
	return &this
}

// NewTextFormatReplaceAllWithDefaults instantiates a new TextFormatReplaceAll object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTextFormatReplaceAllWithDefaults() *TextFormatReplaceAll {
	this := TextFormatReplaceAll{}
	return &this
}

// GetType returns the Type field value.
func (o *TextFormatReplaceAll) GetType() TextFormatReplaceAllType {
	if o == nil {
		var ret TextFormatReplaceAllType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *TextFormatReplaceAll) GetTypeOk() (*TextFormatReplaceAllType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *TextFormatReplaceAll) SetType(v TextFormatReplaceAllType) {
	o.Type = v
}

// GetWith returns the With field value.
func (o *TextFormatReplaceAll) GetWith() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.With
}

// GetWithOk returns a tuple with the With field value
// and a boolean to check if the value has been set.
func (o *TextFormatReplaceAll) GetWithOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.With, true
}

// SetWith sets field value.
func (o *TextFormatReplaceAll) SetWith(v string) {
	o.With = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TextFormatReplaceAll) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["type"] = o.Type
	toSerialize["with"] = o.With
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TextFormatReplaceAll) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Type *TextFormatReplaceAllType `json:"type"`
		With *string                   `json:"with"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	if all.With == nil {
		return fmt.Errorf("required field with missing")
	}

	hasInvalidField := false
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}
	o.With = *all.With

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
