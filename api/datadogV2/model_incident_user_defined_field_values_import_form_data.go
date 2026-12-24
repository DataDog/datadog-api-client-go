// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	_io "io"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentUserDefinedFieldValuesImportFormData The multipart form used to import valid values into an incident user-defined field from a CSV file. At least one of `column_name` and `column_idx` is required. If neither is provided, the request returns HTTP 400 Bad Request.
type IncidentUserDefinedFieldValuesImportFormData struct {
	// The zero-based index of the column to read values from. Takes precedence over `column_name`.
	ColumnIdx *int64 `json:"column_idx,omitempty"`
	// The header of the column to read values from. Matching is case-insensitive and ignores surrounding whitespace.
	ColumnName *string `json:"column_name,omitempty"`
	// A CSV file with a header row. Each distinct, non-empty value in the selected column becomes a valid value of the field.
	File _io.Reader `json:"file"`
	// Whether to replace the field's existing valid values with the imported ones. When `false`, imported values are appended to the existing ones.
	ReplaceValues *bool `json:"replace_values,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentUserDefinedFieldValuesImportFormData instantiates a new IncidentUserDefinedFieldValuesImportFormData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentUserDefinedFieldValuesImportFormData(file _io.Reader) *IncidentUserDefinedFieldValuesImportFormData {
	this := IncidentUserDefinedFieldValuesImportFormData{}
	this.File = file
	var replaceValues bool = false
	this.ReplaceValues = &replaceValues
	return &this
}

// NewIncidentUserDefinedFieldValuesImportFormDataWithDefaults instantiates a new IncidentUserDefinedFieldValuesImportFormData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentUserDefinedFieldValuesImportFormDataWithDefaults() *IncidentUserDefinedFieldValuesImportFormData {
	this := IncidentUserDefinedFieldValuesImportFormData{}
	var replaceValues bool = false
	this.ReplaceValues = &replaceValues
	return &this
}

// GetColumnIdx returns the ColumnIdx field value if set, zero value otherwise.
func (o *IncidentUserDefinedFieldValuesImportFormData) GetColumnIdx() int64 {
	if o == nil || o.ColumnIdx == nil {
		var ret int64
		return ret
	}
	return *o.ColumnIdx
}

// GetColumnIdxOk returns a tuple with the ColumnIdx field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentUserDefinedFieldValuesImportFormData) GetColumnIdxOk() (*int64, bool) {
	if o == nil || o.ColumnIdx == nil {
		return nil, false
	}
	return o.ColumnIdx, true
}

// HasColumnIdx returns a boolean if a field has been set.
func (o *IncidentUserDefinedFieldValuesImportFormData) HasColumnIdx() bool {
	return o != nil && o.ColumnIdx != nil
}

// SetColumnIdx gets a reference to the given int64 and assigns it to the ColumnIdx field.
func (o *IncidentUserDefinedFieldValuesImportFormData) SetColumnIdx(v int64) {
	o.ColumnIdx = &v
}

// GetColumnName returns the ColumnName field value if set, zero value otherwise.
func (o *IncidentUserDefinedFieldValuesImportFormData) GetColumnName() string {
	if o == nil || o.ColumnName == nil {
		var ret string
		return ret
	}
	return *o.ColumnName
}

// GetColumnNameOk returns a tuple with the ColumnName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentUserDefinedFieldValuesImportFormData) GetColumnNameOk() (*string, bool) {
	if o == nil || o.ColumnName == nil {
		return nil, false
	}
	return o.ColumnName, true
}

// HasColumnName returns a boolean if a field has been set.
func (o *IncidentUserDefinedFieldValuesImportFormData) HasColumnName() bool {
	return o != nil && o.ColumnName != nil
}

// SetColumnName gets a reference to the given string and assigns it to the ColumnName field.
func (o *IncidentUserDefinedFieldValuesImportFormData) SetColumnName(v string) {
	o.ColumnName = &v
}

// GetFile returns the File field value.
func (o *IncidentUserDefinedFieldValuesImportFormData) GetFile() _io.Reader {
	if o == nil {
		var ret _io.Reader
		return ret
	}
	return o.File
}

// GetFileOk returns a tuple with the File field value
// and a boolean to check if the value has been set.
func (o *IncidentUserDefinedFieldValuesImportFormData) GetFileOk() (*_io.Reader, bool) {
	if o == nil {
		return nil, false
	}
	return &o.File, true
}

// SetFile sets field value.
func (o *IncidentUserDefinedFieldValuesImportFormData) SetFile(v _io.Reader) {
	o.File = v
}

// GetReplaceValues returns the ReplaceValues field value if set, zero value otherwise.
func (o *IncidentUserDefinedFieldValuesImportFormData) GetReplaceValues() bool {
	if o == nil || o.ReplaceValues == nil {
		var ret bool
		return ret
	}
	return *o.ReplaceValues
}

// GetReplaceValuesOk returns a tuple with the ReplaceValues field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentUserDefinedFieldValuesImportFormData) GetReplaceValuesOk() (*bool, bool) {
	if o == nil || o.ReplaceValues == nil {
		return nil, false
	}
	return o.ReplaceValues, true
}

// HasReplaceValues returns a boolean if a field has been set.
func (o *IncidentUserDefinedFieldValuesImportFormData) HasReplaceValues() bool {
	return o != nil && o.ReplaceValues != nil
}

// SetReplaceValues gets a reference to the given bool and assigns it to the ReplaceValues field.
func (o *IncidentUserDefinedFieldValuesImportFormData) SetReplaceValues(v bool) {
	o.ReplaceValues = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentUserDefinedFieldValuesImportFormData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ColumnIdx != nil {
		toSerialize["column_idx"] = o.ColumnIdx
	}
	if o.ColumnName != nil {
		toSerialize["column_name"] = o.ColumnName
	}
	toSerialize["file"] = o.File
	if o.ReplaceValues != nil {
		toSerialize["replace_values"] = o.ReplaceValues
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IncidentUserDefinedFieldValuesImportFormData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ColumnIdx     *int64      `json:"column_idx,omitempty"`
		ColumnName    *string     `json:"column_name,omitempty"`
		File          *_io.Reader `json:"file"`
		ReplaceValues *bool       `json:"replace_values,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.File == nil {
		return fmt.Errorf("required field file missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"column_idx", "column_name", "file", "replace_values"})
	} else {
		return err
	}
	o.ColumnIdx = all.ColumnIdx
	o.ColumnName = all.ColumnName
	o.File = *all.File
	o.ReplaceValues = all.ReplaceValues

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
