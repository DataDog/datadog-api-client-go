// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IssueStreamRequest List stream widget request for Error Tracking issues.
type IssueStreamRequest struct {
	// Columns to display.
	Columns []IssueStreamColumn `json:"columns"`
	// List stream query for Error Tracking issues.
	Query IssueStreamQuery `json:"query"`
	// Event list response format discriminator.
	ResponseFormat ListStreamResponseFormat `json:"response_format"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewIssueStreamRequest instantiates a new IssueStreamRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueStreamRequest(columns []IssueStreamColumn, query IssueStreamQuery, responseFormat ListStreamResponseFormat) *IssueStreamRequest {
	this := IssueStreamRequest{}
	this.Columns = columns
	this.Query = query
	this.ResponseFormat = responseFormat
	return &this
}

// NewIssueStreamRequestWithDefaults instantiates a new IssueStreamRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueStreamRequestWithDefaults() *IssueStreamRequest {
	this := IssueStreamRequest{}
	return &this
}

// GetColumns returns the Columns field value.
func (o *IssueStreamRequest) GetColumns() []IssueStreamColumn {
	if o == nil {
		var ret []IssueStreamColumn
		return ret
	}
	return o.Columns
}

// GetColumnsOk returns a tuple with the Columns field value
// and a boolean to check if the value has been set.
func (o *IssueStreamRequest) GetColumnsOk() (*[]IssueStreamColumn, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Columns, true
}

// SetColumns sets field value.
func (o *IssueStreamRequest) SetColumns(v []IssueStreamColumn) {
	o.Columns = v
}

// GetQuery returns the Query field value.
func (o *IssueStreamRequest) GetQuery() IssueStreamQuery {
	if o == nil {
		var ret IssueStreamQuery
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *IssueStreamRequest) GetQueryOk() (*IssueStreamQuery, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *IssueStreamRequest) SetQuery(v IssueStreamQuery) {
	o.Query = v
}

// GetResponseFormat returns the ResponseFormat field value.
func (o *IssueStreamRequest) GetResponseFormat() ListStreamResponseFormat {
	if o == nil {
		var ret ListStreamResponseFormat
		return ret
	}
	return o.ResponseFormat
}

// GetResponseFormatOk returns a tuple with the ResponseFormat field value
// and a boolean to check if the value has been set.
func (o *IssueStreamRequest) GetResponseFormatOk() (*ListStreamResponseFormat, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResponseFormat, true
}

// SetResponseFormat sets field value.
func (o *IssueStreamRequest) SetResponseFormat(v ListStreamResponseFormat) {
	o.ResponseFormat = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueStreamRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["columns"] = o.Columns
	toSerialize["query"] = o.Query
	toSerialize["response_format"] = o.ResponseFormat
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueStreamRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Columns        *[]IssueStreamColumn      `json:"columns"`
		Query          *IssueStreamQuery         `json:"query"`
		ResponseFormat *ListStreamResponseFormat `json:"response_format"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Columns == nil {
		return fmt.Errorf("required field columns missing")
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if all.ResponseFormat == nil {
		return fmt.Errorf("required field response_format missing")
	}

	hasInvalidField := false
	o.Columns = *all.Columns
	if all.Query.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Query = *all.Query
	if !all.ResponseFormat.IsValid() {
		hasInvalidField = true
	} else {
		o.ResponseFormat = *all.ResponseFormat
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
