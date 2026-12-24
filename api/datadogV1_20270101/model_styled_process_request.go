// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// StyledProcessRequest Legacy process query request with widget style.
type StyledProcessRequest struct {
	// Process Query Definition.
	ProcessQuery ProcessQueryDefinition `json:"process_query"`
	// Request Style.
	Style *RequestStyle `json:"style,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewStyledProcessRequest instantiates a new StyledProcessRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewStyledProcessRequest(processQuery ProcessQueryDefinition) *StyledProcessRequest {
	this := StyledProcessRequest{}
	this.ProcessQuery = processQuery
	return &this
}

// NewStyledProcessRequestWithDefaults instantiates a new StyledProcessRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewStyledProcessRequestWithDefaults() *StyledProcessRequest {
	this := StyledProcessRequest{}
	return &this
}

// GetProcessQuery returns the ProcessQuery field value.
func (o *StyledProcessRequest) GetProcessQuery() ProcessQueryDefinition {
	if o == nil {
		var ret ProcessQueryDefinition
		return ret
	}
	return o.ProcessQuery
}

// GetProcessQueryOk returns a tuple with the ProcessQuery field value
// and a boolean to check if the value has been set.
func (o *StyledProcessRequest) GetProcessQueryOk() (*ProcessQueryDefinition, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProcessQuery, true
}

// SetProcessQuery sets field value.
func (o *StyledProcessRequest) SetProcessQuery(v ProcessQueryDefinition) {
	o.ProcessQuery = v
}

// GetStyle returns the Style field value if set, zero value otherwise.
func (o *StyledProcessRequest) GetStyle() RequestStyle {
	if o == nil || o.Style == nil {
		var ret RequestStyle
		return ret
	}
	return *o.Style
}

// GetStyleOk returns a tuple with the Style field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StyledProcessRequest) GetStyleOk() (*RequestStyle, bool) {
	if o == nil || o.Style == nil {
		return nil, false
	}
	return o.Style, true
}

// HasStyle returns a boolean if a field has been set.
func (o *StyledProcessRequest) HasStyle() bool {
	return o != nil && o.Style != nil
}

// SetStyle gets a reference to the given RequestStyle and assigns it to the Style field.
func (o *StyledProcessRequest) SetStyle(v RequestStyle) {
	o.Style = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o StyledProcessRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["process_query"] = o.ProcessQuery
	if o.Style != nil {
		toSerialize["style"] = o.Style
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *StyledProcessRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ProcessQuery *ProcessQueryDefinition `json:"process_query"`
		Style        *RequestStyle           `json:"style,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ProcessQuery == nil {
		return fmt.Errorf("required field process_query missing")
	}

	hasInvalidField := false
	if all.ProcessQuery.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ProcessQuery = *all.ProcessQuery
	if all.Style != nil && all.Style.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Style = all.Style

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
