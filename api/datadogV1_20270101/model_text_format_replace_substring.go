// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TextFormatReplaceSubstring Text Format Replace Substring.
type TextFormatReplaceSubstring struct {
	// Substring.
	Substring string `json:"substring"`
	// Type discriminator.
	Type TextFormatReplaceSubstringType `json:"type"`
	// With.
	With string `json:"with"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewTextFormatReplaceSubstring instantiates a new TextFormatReplaceSubstring object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTextFormatReplaceSubstring(substring string, typeVar TextFormatReplaceSubstringType, with string) *TextFormatReplaceSubstring {
	this := TextFormatReplaceSubstring{}
	this.Substring = substring
	this.Type = typeVar
	this.With = with
	return &this
}

// NewTextFormatReplaceSubstringWithDefaults instantiates a new TextFormatReplaceSubstring object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTextFormatReplaceSubstringWithDefaults() *TextFormatReplaceSubstring {
	this := TextFormatReplaceSubstring{}
	return &this
}

// GetSubstring returns the Substring field value.
func (o *TextFormatReplaceSubstring) GetSubstring() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Substring
}

// GetSubstringOk returns a tuple with the Substring field value
// and a boolean to check if the value has been set.
func (o *TextFormatReplaceSubstring) GetSubstringOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Substring, true
}

// SetSubstring sets field value.
func (o *TextFormatReplaceSubstring) SetSubstring(v string) {
	o.Substring = v
}

// GetType returns the Type field value.
func (o *TextFormatReplaceSubstring) GetType() TextFormatReplaceSubstringType {
	if o == nil {
		var ret TextFormatReplaceSubstringType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *TextFormatReplaceSubstring) GetTypeOk() (*TextFormatReplaceSubstringType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *TextFormatReplaceSubstring) SetType(v TextFormatReplaceSubstringType) {
	o.Type = v
}

// GetWith returns the With field value.
func (o *TextFormatReplaceSubstring) GetWith() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.With
}

// GetWithOk returns a tuple with the With field value
// and a boolean to check if the value has been set.
func (o *TextFormatReplaceSubstring) GetWithOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.With, true
}

// SetWith sets field value.
func (o *TextFormatReplaceSubstring) SetWith(v string) {
	o.With = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TextFormatReplaceSubstring) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["substring"] = o.Substring
	toSerialize["type"] = o.Type
	toSerialize["with"] = o.With
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TextFormatReplaceSubstring) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Substring *string                         `json:"substring"`
		Type      *TextFormatReplaceSubstringType `json:"type"`
		With      *string                         `json:"with"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Substring == nil {
		return fmt.Errorf("required field substring missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	if all.With == nil {
		return fmt.Errorf("required field with missing")
	}

	hasInvalidField := false
	o.Substring = *all.Substring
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
