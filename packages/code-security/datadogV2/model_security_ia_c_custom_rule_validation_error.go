// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SecurityIaCCustomRuleValidationError An error that the Rego compiler or the scanner reports.
type SecurityIaCCustomRuleValidationError struct {
	// The error code, for example `rego_parse_error`, `rego_runtime_error`, or `scanner_timeout` when the scanner doesn't finish within 30 seconds.
	Code string `json:"code"`
	// The column where the error ends, starting at `1`. `0` when the position is unknown.
	EndColumn int64 `json:"end_column"`
	// The line where the error ends, starting at `1`. `0` when the position is unknown.
	EndLine int64 `json:"end_line"`
	// The error message.
	Message string `json:"message"`
	// The column where the error starts, starting at `1`. `0` when the position is unknown.
	StartColumn int64 `json:"start_column"`
	// The line where the error starts, starting at `1`. `0` when the position is unknown.
	StartLine int64 `json:"start_line"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityIaCCustomRuleValidationError instantiates a new SecurityIaCCustomRuleValidationError object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityIaCCustomRuleValidationError(code string, endColumn int64, endLine int64, message string, startColumn int64, startLine int64) *SecurityIaCCustomRuleValidationError {
	this := SecurityIaCCustomRuleValidationError{}
	this.Code = code
	this.EndColumn = endColumn
	this.EndLine = endLine
	this.Message = message
	this.StartColumn = startColumn
	this.StartLine = startLine
	return &this
}

// NewSecurityIaCCustomRuleValidationErrorWithDefaults instantiates a new SecurityIaCCustomRuleValidationError object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityIaCCustomRuleValidationErrorWithDefaults() *SecurityIaCCustomRuleValidationError {
	this := SecurityIaCCustomRuleValidationError{}
	return &this
}

// GetCode returns the Code field value.
func (o *SecurityIaCCustomRuleValidationError) GetCode() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Code
}

// GetCodeOk returns a tuple with the Code field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationError) GetCodeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Code, true
}

// SetCode sets field value.
func (o *SecurityIaCCustomRuleValidationError) SetCode(v string) {
	o.Code = v
}

// GetEndColumn returns the EndColumn field value.
func (o *SecurityIaCCustomRuleValidationError) GetEndColumn() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.EndColumn
}

// GetEndColumnOk returns a tuple with the EndColumn field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationError) GetEndColumnOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.EndColumn, true
}

// SetEndColumn sets field value.
func (o *SecurityIaCCustomRuleValidationError) SetEndColumn(v int64) {
	o.EndColumn = v
}

// GetEndLine returns the EndLine field value.
func (o *SecurityIaCCustomRuleValidationError) GetEndLine() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.EndLine
}

// GetEndLineOk returns a tuple with the EndLine field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationError) GetEndLineOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.EndLine, true
}

// SetEndLine sets field value.
func (o *SecurityIaCCustomRuleValidationError) SetEndLine(v int64) {
	o.EndLine = v
}

// GetMessage returns the Message field value.
func (o *SecurityIaCCustomRuleValidationError) GetMessage() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Message
}

// GetMessageOk returns a tuple with the Message field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationError) GetMessageOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Message, true
}

// SetMessage sets field value.
func (o *SecurityIaCCustomRuleValidationError) SetMessage(v string) {
	o.Message = v
}

// GetStartColumn returns the StartColumn field value.
func (o *SecurityIaCCustomRuleValidationError) GetStartColumn() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.StartColumn
}

// GetStartColumnOk returns a tuple with the StartColumn field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationError) GetStartColumnOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.StartColumn, true
}

// SetStartColumn sets field value.
func (o *SecurityIaCCustomRuleValidationError) SetStartColumn(v int64) {
	o.StartColumn = v
}

// GetStartLine returns the StartLine field value.
func (o *SecurityIaCCustomRuleValidationError) GetStartLine() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.StartLine
}

// GetStartLineOk returns a tuple with the StartLine field value
// and a boolean to check if the value has been set.
func (o *SecurityIaCCustomRuleValidationError) GetStartLineOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.StartLine, true
}

// SetStartLine sets field value.
func (o *SecurityIaCCustomRuleValidationError) SetStartLine(v int64) {
	o.StartLine = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityIaCCustomRuleValidationError) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["code"] = o.Code
	toSerialize["end_column"] = o.EndColumn
	toSerialize["end_line"] = o.EndLine
	toSerialize["message"] = o.Message
	toSerialize["start_column"] = o.StartColumn
	toSerialize["start_line"] = o.StartLine

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityIaCCustomRuleValidationError) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Code        *string `json:"code"`
		EndColumn   *int64  `json:"end_column"`
		EndLine     *int64  `json:"end_line"`
		Message     *string `json:"message"`
		StartColumn *int64  `json:"start_column"`
		StartLine   *int64  `json:"start_line"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Code == nil {
		return fmt.Errorf("required field code missing")
	}
	if all.EndColumn == nil {
		return fmt.Errorf("required field end_column missing")
	}
	if all.EndLine == nil {
		return fmt.Errorf("required field end_line missing")
	}
	if all.Message == nil {
		return fmt.Errorf("required field message missing")
	}
	if all.StartColumn == nil {
		return fmt.Errorf("required field start_column missing")
	}
	if all.StartLine == nil {
		return fmt.Errorf("required field start_line missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"code", "end_column", "end_line", "message", "start_column", "start_line"})
	} else {
		return err
	}
	o.Code = *all.Code
	o.EndColumn = *all.EndColumn
	o.EndLine = *all.EndLine
	o.Message = *all.Message
	o.StartColumn = *all.StartColumn
	o.StartLine = *all.StartLine

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
