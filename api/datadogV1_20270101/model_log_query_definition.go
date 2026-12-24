// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LogQueryDefinition Log Query Definition.
type LogQueryDefinition struct {
	// Calculated fields derived from event attributes.
	CalculatedFields []EventsCalculatedField `json:"calculated_fields,omitempty"`
	// Logs Query Compute.
	Compute *LogsQueryCompute `json:"compute,omitempty"`
	// Grouping rules for aggregating results.
	GroupBy []LogQueryDefinitionGroupBy `json:"group_by,omitempty"`
	// A coma separated-list of index names. Use "*" query all indexes at once. [Multiple Indexes](https://docs.datadoghq.com/logs/indexes/#multiple-indexes)
	Index *string `json:"index,omitempty"`
	// This field is mutually exclusive with `compute`.
	MultiCompute []LogsQueryCompute `json:"multi_compute,omitempty"`
	// Search query configuration for events-platform queries.
	Search *FormulaAndFunctionEventQueryDefinitionSearch `json:"search,omitempty"`
	// Storage Type.
	Storage *StorageType `json:"storage,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewLogQueryDefinition instantiates a new LogQueryDefinition object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLogQueryDefinition() *LogQueryDefinition {
	this := LogQueryDefinition{}
	return &this
}

// NewLogQueryDefinitionWithDefaults instantiates a new LogQueryDefinition object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLogQueryDefinitionWithDefaults() *LogQueryDefinition {
	this := LogQueryDefinition{}
	return &this
}

// GetCalculatedFields returns the CalculatedFields field value if set, zero value otherwise.
func (o *LogQueryDefinition) GetCalculatedFields() []EventsCalculatedField {
	if o == nil || o.CalculatedFields == nil {
		var ret []EventsCalculatedField
		return ret
	}
	return o.CalculatedFields
}

// GetCalculatedFieldsOk returns a tuple with the CalculatedFields field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogQueryDefinition) GetCalculatedFieldsOk() (*[]EventsCalculatedField, bool) {
	if o == nil || o.CalculatedFields == nil {
		return nil, false
	}
	return &o.CalculatedFields, true
}

// HasCalculatedFields returns a boolean if a field has been set.
func (o *LogQueryDefinition) HasCalculatedFields() bool {
	return o != nil && o.CalculatedFields != nil
}

// SetCalculatedFields gets a reference to the given []EventsCalculatedField and assigns it to the CalculatedFields field.
func (o *LogQueryDefinition) SetCalculatedFields(v []EventsCalculatedField) {
	o.CalculatedFields = v
}

// GetCompute returns the Compute field value if set, zero value otherwise.
func (o *LogQueryDefinition) GetCompute() LogsQueryCompute {
	if o == nil || o.Compute == nil {
		var ret LogsQueryCompute
		return ret
	}
	return *o.Compute
}

// GetComputeOk returns a tuple with the Compute field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogQueryDefinition) GetComputeOk() (*LogsQueryCompute, bool) {
	if o == nil || o.Compute == nil {
		return nil, false
	}
	return o.Compute, true
}

// HasCompute returns a boolean if a field has been set.
func (o *LogQueryDefinition) HasCompute() bool {
	return o != nil && o.Compute != nil
}

// SetCompute gets a reference to the given LogsQueryCompute and assigns it to the Compute field.
func (o *LogQueryDefinition) SetCompute(v LogsQueryCompute) {
	o.Compute = &v
}

// GetGroupBy returns the GroupBy field value if set, zero value otherwise.
func (o *LogQueryDefinition) GetGroupBy() []LogQueryDefinitionGroupBy {
	if o == nil || o.GroupBy == nil {
		var ret []LogQueryDefinitionGroupBy
		return ret
	}
	return o.GroupBy
}

// GetGroupByOk returns a tuple with the GroupBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogQueryDefinition) GetGroupByOk() (*[]LogQueryDefinitionGroupBy, bool) {
	if o == nil || o.GroupBy == nil {
		return nil, false
	}
	return &o.GroupBy, true
}

// HasGroupBy returns a boolean if a field has been set.
func (o *LogQueryDefinition) HasGroupBy() bool {
	return o != nil && o.GroupBy != nil
}

// SetGroupBy gets a reference to the given []LogQueryDefinitionGroupBy and assigns it to the GroupBy field.
func (o *LogQueryDefinition) SetGroupBy(v []LogQueryDefinitionGroupBy) {
	o.GroupBy = v
}

// GetIndex returns the Index field value if set, zero value otherwise.
func (o *LogQueryDefinition) GetIndex() string {
	if o == nil || o.Index == nil {
		var ret string
		return ret
	}
	return *o.Index
}

// GetIndexOk returns a tuple with the Index field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogQueryDefinition) GetIndexOk() (*string, bool) {
	if o == nil || o.Index == nil {
		return nil, false
	}
	return o.Index, true
}

// HasIndex returns a boolean if a field has been set.
func (o *LogQueryDefinition) HasIndex() bool {
	return o != nil && o.Index != nil
}

// SetIndex gets a reference to the given string and assigns it to the Index field.
func (o *LogQueryDefinition) SetIndex(v string) {
	o.Index = &v
}

// GetMultiCompute returns the MultiCompute field value if set, zero value otherwise.
func (o *LogQueryDefinition) GetMultiCompute() []LogsQueryCompute {
	if o == nil || o.MultiCompute == nil {
		var ret []LogsQueryCompute
		return ret
	}
	return o.MultiCompute
}

// GetMultiComputeOk returns a tuple with the MultiCompute field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogQueryDefinition) GetMultiComputeOk() (*[]LogsQueryCompute, bool) {
	if o == nil || o.MultiCompute == nil {
		return nil, false
	}
	return &o.MultiCompute, true
}

// HasMultiCompute returns a boolean if a field has been set.
func (o *LogQueryDefinition) HasMultiCompute() bool {
	return o != nil && o.MultiCompute != nil
}

// SetMultiCompute gets a reference to the given []LogsQueryCompute and assigns it to the MultiCompute field.
func (o *LogQueryDefinition) SetMultiCompute(v []LogsQueryCompute) {
	o.MultiCompute = v
}

// GetSearch returns the Search field value if set, zero value otherwise.
func (o *LogQueryDefinition) GetSearch() FormulaAndFunctionEventQueryDefinitionSearch {
	if o == nil || o.Search == nil {
		var ret FormulaAndFunctionEventQueryDefinitionSearch
		return ret
	}
	return *o.Search
}

// GetSearchOk returns a tuple with the Search field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogQueryDefinition) GetSearchOk() (*FormulaAndFunctionEventQueryDefinitionSearch, bool) {
	if o == nil || o.Search == nil {
		return nil, false
	}
	return o.Search, true
}

// HasSearch returns a boolean if a field has been set.
func (o *LogQueryDefinition) HasSearch() bool {
	return o != nil && o.Search != nil
}

// SetSearch gets a reference to the given FormulaAndFunctionEventQueryDefinitionSearch and assigns it to the Search field.
func (o *LogQueryDefinition) SetSearch(v FormulaAndFunctionEventQueryDefinitionSearch) {
	o.Search = &v
}

// GetStorage returns the Storage field value if set, zero value otherwise.
func (o *LogQueryDefinition) GetStorage() StorageType {
	if o == nil || o.Storage == nil {
		var ret StorageType
		return ret
	}
	return *o.Storage
}

// GetStorageOk returns a tuple with the Storage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogQueryDefinition) GetStorageOk() (*StorageType, bool) {
	if o == nil || o.Storage == nil {
		return nil, false
	}
	return o.Storage, true
}

// HasStorage returns a boolean if a field has been set.
func (o *LogQueryDefinition) HasStorage() bool {
	return o != nil && o.Storage != nil
}

// SetStorage gets a reference to the given StorageType and assigns it to the Storage field.
func (o *LogQueryDefinition) SetStorage(v StorageType) {
	o.Storage = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o LogQueryDefinition) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CalculatedFields != nil {
		toSerialize["calculated_fields"] = o.CalculatedFields
	}
	if o.Compute != nil {
		toSerialize["compute"] = o.Compute
	}
	if o.GroupBy != nil {
		toSerialize["group_by"] = o.GroupBy
	}
	if o.Index != nil {
		toSerialize["index"] = o.Index
	}
	if o.MultiCompute != nil {
		toSerialize["multi_compute"] = o.MultiCompute
	}
	if o.Search != nil {
		toSerialize["search"] = o.Search
	}
	if o.Storage != nil {
		toSerialize["storage"] = o.Storage
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LogQueryDefinition) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CalculatedFields []EventsCalculatedField                       `json:"calculated_fields,omitempty"`
		Compute          *LogsQueryCompute                             `json:"compute,omitempty"`
		GroupBy          []LogQueryDefinitionGroupBy                   `json:"group_by,omitempty"`
		Index            *string                                       `json:"index,omitempty"`
		MultiCompute     []LogsQueryCompute                            `json:"multi_compute,omitempty"`
		Search           *FormulaAndFunctionEventQueryDefinitionSearch `json:"search,omitempty"`
		Storage          *StorageType                                  `json:"storage,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	hasInvalidField := false
	o.CalculatedFields = all.CalculatedFields
	if all.Compute != nil && all.Compute.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Compute = all.Compute
	o.GroupBy = all.GroupBy
	o.Index = all.Index
	o.MultiCompute = all.MultiCompute
	if all.Search != nil && all.Search.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Search = all.Search
	if all.Storage != nil && !all.Storage.IsValid() {
		hasInvalidField = true
	} else {
		o.Storage = all.Storage
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
