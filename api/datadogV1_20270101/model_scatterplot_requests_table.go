// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ScatterplotRequestsTable Scatterplot Requests Table.
type ScatterplotRequestsTable struct {
	// Scatterplot Backend Table Request.
	Table ScatterplotBackendTableRequest `json:"table"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewScatterplotRequestsTable instantiates a new ScatterplotRequestsTable object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewScatterplotRequestsTable(table ScatterplotBackendTableRequest) *ScatterplotRequestsTable {
	this := ScatterplotRequestsTable{}
	this.Table = table
	return &this
}

// NewScatterplotRequestsTableWithDefaults instantiates a new ScatterplotRequestsTable object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewScatterplotRequestsTableWithDefaults() *ScatterplotRequestsTable {
	this := ScatterplotRequestsTable{}
	return &this
}

// GetTable returns the Table field value.
func (o *ScatterplotRequestsTable) GetTable() ScatterplotBackendTableRequest {
	if o == nil {
		var ret ScatterplotBackendTableRequest
		return ret
	}
	return o.Table
}

// GetTableOk returns a tuple with the Table field value
// and a boolean to check if the value has been set.
func (o *ScatterplotRequestsTable) GetTableOk() (*ScatterplotBackendTableRequest, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Table, true
}

// SetTable sets field value.
func (o *ScatterplotRequestsTable) SetTable(v ScatterplotBackendTableRequest) {
	o.Table = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ScatterplotRequestsTable) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["table"] = o.Table
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ScatterplotRequestsTable) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Table *ScatterplotBackendTableRequest `json:"table"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Table == nil {
		return fmt.Errorf("required field table missing")
	}
	o.Table = *all.Table

	return nil
}
