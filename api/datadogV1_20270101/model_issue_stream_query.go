// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IssueStreamQuery List stream query for Error Tracking issues.
type IssueStreamQuery struct {
	// Assignee uuids.
	AssigneeUuids []string `json:"assignee_uuids,omitempty"`
	// Code gen fix states.
	CodeGenFixStates []string `json:"code_gen_fix_states,omitempty"`
	// Source organization UUIDs for cross-organization queries.
	CrossOrgUuids []string `json:"cross_org_uuids,omitempty"`
	// Data source for Error Tracking issue stream queries.
	DataSource IssueStreamDataSource `json:"data_source"`
	// List of indexes to query.
	Indexes []string `json:"indexes,omitempty"`
	// Muted.
	Muted *bool `json:"muted,omitempty"`
	// Issues search persona filter.
	// While we unified the issues search by returning issues regardless of track,
	// We should still be able to serve each individual persona with the Data they understand
	// eg. by applying browser, widget renders only issues related to/from browser.
	Persona *IssueStreamPersona `json:"persona,omitempty"`
	// Query string used to filter results.
	QueryString string `json:"query_string"`
	// Issue Stream Sort.
	Sort *IssueStreamSort `json:"sort,omitempty"`
	// States.
	States []IssueStreamState `json:"states,omitempty"`
	// Suspected causes.
	SuspectedCauses []string `json:"suspected_causes,omitempty"`
	// Team handles.
	TeamHandles []string `json:"team_handles,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewIssueStreamQuery instantiates a new IssueStreamQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueStreamQuery(dataSource IssueStreamDataSource, queryString string) *IssueStreamQuery {
	this := IssueStreamQuery{}
	this.DataSource = dataSource
	this.QueryString = queryString
	return &this
}

// NewIssueStreamQueryWithDefaults instantiates a new IssueStreamQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueStreamQueryWithDefaults() *IssueStreamQuery {
	this := IssueStreamQuery{}
	return &this
}

// GetAssigneeUuids returns the AssigneeUuids field value if set, zero value otherwise.
func (o *IssueStreamQuery) GetAssigneeUuids() []string {
	if o == nil || o.AssigneeUuids == nil {
		var ret []string
		return ret
	}
	return o.AssigneeUuids
}

// GetAssigneeUuidsOk returns a tuple with the AssigneeUuids field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStreamQuery) GetAssigneeUuidsOk() (*[]string, bool) {
	if o == nil || o.AssigneeUuids == nil {
		return nil, false
	}
	return &o.AssigneeUuids, true
}

// HasAssigneeUuids returns a boolean if a field has been set.
func (o *IssueStreamQuery) HasAssigneeUuids() bool {
	return o != nil && o.AssigneeUuids != nil
}

// SetAssigneeUuids gets a reference to the given []string and assigns it to the AssigneeUuids field.
func (o *IssueStreamQuery) SetAssigneeUuids(v []string) {
	o.AssigneeUuids = v
}

// GetCodeGenFixStates returns the CodeGenFixStates field value if set, zero value otherwise.
func (o *IssueStreamQuery) GetCodeGenFixStates() []string {
	if o == nil || o.CodeGenFixStates == nil {
		var ret []string
		return ret
	}
	return o.CodeGenFixStates
}

// GetCodeGenFixStatesOk returns a tuple with the CodeGenFixStates field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStreamQuery) GetCodeGenFixStatesOk() (*[]string, bool) {
	if o == nil || o.CodeGenFixStates == nil {
		return nil, false
	}
	return &o.CodeGenFixStates, true
}

// HasCodeGenFixStates returns a boolean if a field has been set.
func (o *IssueStreamQuery) HasCodeGenFixStates() bool {
	return o != nil && o.CodeGenFixStates != nil
}

// SetCodeGenFixStates gets a reference to the given []string and assigns it to the CodeGenFixStates field.
func (o *IssueStreamQuery) SetCodeGenFixStates(v []string) {
	o.CodeGenFixStates = v
}

// GetCrossOrgUuids returns the CrossOrgUuids field value if set, zero value otherwise.
func (o *IssueStreamQuery) GetCrossOrgUuids() []string {
	if o == nil || o.CrossOrgUuids == nil {
		var ret []string
		return ret
	}
	return o.CrossOrgUuids
}

// GetCrossOrgUuidsOk returns a tuple with the CrossOrgUuids field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStreamQuery) GetCrossOrgUuidsOk() (*[]string, bool) {
	if o == nil || o.CrossOrgUuids == nil {
		return nil, false
	}
	return &o.CrossOrgUuids, true
}

// HasCrossOrgUuids returns a boolean if a field has been set.
func (o *IssueStreamQuery) HasCrossOrgUuids() bool {
	return o != nil && o.CrossOrgUuids != nil
}

// SetCrossOrgUuids gets a reference to the given []string and assigns it to the CrossOrgUuids field.
func (o *IssueStreamQuery) SetCrossOrgUuids(v []string) {
	o.CrossOrgUuids = v
}

// GetDataSource returns the DataSource field value.
func (o *IssueStreamQuery) GetDataSource() IssueStreamDataSource {
	if o == nil {
		var ret IssueStreamDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *IssueStreamQuery) GetDataSourceOk() (*IssueStreamDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *IssueStreamQuery) SetDataSource(v IssueStreamDataSource) {
	o.DataSource = v
}

// GetIndexes returns the Indexes field value if set, zero value otherwise.
func (o *IssueStreamQuery) GetIndexes() []string {
	if o == nil || o.Indexes == nil {
		var ret []string
		return ret
	}
	return o.Indexes
}

// GetIndexesOk returns a tuple with the Indexes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStreamQuery) GetIndexesOk() (*[]string, bool) {
	if o == nil || o.Indexes == nil {
		return nil, false
	}
	return &o.Indexes, true
}

// HasIndexes returns a boolean if a field has been set.
func (o *IssueStreamQuery) HasIndexes() bool {
	return o != nil && o.Indexes != nil
}

// SetIndexes gets a reference to the given []string and assigns it to the Indexes field.
func (o *IssueStreamQuery) SetIndexes(v []string) {
	o.Indexes = v
}

// GetMuted returns the Muted field value if set, zero value otherwise.
func (o *IssueStreamQuery) GetMuted() bool {
	if o == nil || o.Muted == nil {
		var ret bool
		return ret
	}
	return *o.Muted
}

// GetMutedOk returns a tuple with the Muted field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStreamQuery) GetMutedOk() (*bool, bool) {
	if o == nil || o.Muted == nil {
		return nil, false
	}
	return o.Muted, true
}

// HasMuted returns a boolean if a field has been set.
func (o *IssueStreamQuery) HasMuted() bool {
	return o != nil && o.Muted != nil
}

// SetMuted gets a reference to the given bool and assigns it to the Muted field.
func (o *IssueStreamQuery) SetMuted(v bool) {
	o.Muted = &v
}

// GetPersona returns the Persona field value if set, zero value otherwise.
func (o *IssueStreamQuery) GetPersona() IssueStreamPersona {
	if o == nil || o.Persona == nil {
		var ret IssueStreamPersona
		return ret
	}
	return *o.Persona
}

// GetPersonaOk returns a tuple with the Persona field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStreamQuery) GetPersonaOk() (*IssueStreamPersona, bool) {
	if o == nil || o.Persona == nil {
		return nil, false
	}
	return o.Persona, true
}

// HasPersona returns a boolean if a field has been set.
func (o *IssueStreamQuery) HasPersona() bool {
	return o != nil && o.Persona != nil
}

// SetPersona gets a reference to the given IssueStreamPersona and assigns it to the Persona field.
func (o *IssueStreamQuery) SetPersona(v IssueStreamPersona) {
	o.Persona = &v
}

// GetQueryString returns the QueryString field value.
func (o *IssueStreamQuery) GetQueryString() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.QueryString
}

// GetQueryStringOk returns a tuple with the QueryString field value
// and a boolean to check if the value has been set.
func (o *IssueStreamQuery) GetQueryStringOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.QueryString, true
}

// SetQueryString sets field value.
func (o *IssueStreamQuery) SetQueryString(v string) {
	o.QueryString = v
}

// GetSort returns the Sort field value if set, zero value otherwise.
func (o *IssueStreamQuery) GetSort() IssueStreamSort {
	if o == nil || o.Sort == nil {
		var ret IssueStreamSort
		return ret
	}
	return *o.Sort
}

// GetSortOk returns a tuple with the Sort field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStreamQuery) GetSortOk() (*IssueStreamSort, bool) {
	if o == nil || o.Sort == nil {
		return nil, false
	}
	return o.Sort, true
}

// HasSort returns a boolean if a field has been set.
func (o *IssueStreamQuery) HasSort() bool {
	return o != nil && o.Sort != nil
}

// SetSort gets a reference to the given IssueStreamSort and assigns it to the Sort field.
func (o *IssueStreamQuery) SetSort(v IssueStreamSort) {
	o.Sort = &v
}

// GetStates returns the States field value if set, zero value otherwise.
func (o *IssueStreamQuery) GetStates() []IssueStreamState {
	if o == nil || o.States == nil {
		var ret []IssueStreamState
		return ret
	}
	return o.States
}

// GetStatesOk returns a tuple with the States field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStreamQuery) GetStatesOk() (*[]IssueStreamState, bool) {
	if o == nil || o.States == nil {
		return nil, false
	}
	return &o.States, true
}

// HasStates returns a boolean if a field has been set.
func (o *IssueStreamQuery) HasStates() bool {
	return o != nil && o.States != nil
}

// SetStates gets a reference to the given []IssueStreamState and assigns it to the States field.
func (o *IssueStreamQuery) SetStates(v []IssueStreamState) {
	o.States = v
}

// GetSuspectedCauses returns the SuspectedCauses field value if set, zero value otherwise.
func (o *IssueStreamQuery) GetSuspectedCauses() []string {
	if o == nil || o.SuspectedCauses == nil {
		var ret []string
		return ret
	}
	return o.SuspectedCauses
}

// GetSuspectedCausesOk returns a tuple with the SuspectedCauses field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStreamQuery) GetSuspectedCausesOk() (*[]string, bool) {
	if o == nil || o.SuspectedCauses == nil {
		return nil, false
	}
	return &o.SuspectedCauses, true
}

// HasSuspectedCauses returns a boolean if a field has been set.
func (o *IssueStreamQuery) HasSuspectedCauses() bool {
	return o != nil && o.SuspectedCauses != nil
}

// SetSuspectedCauses gets a reference to the given []string and assigns it to the SuspectedCauses field.
func (o *IssueStreamQuery) SetSuspectedCauses(v []string) {
	o.SuspectedCauses = v
}

// GetTeamHandles returns the TeamHandles field value if set, zero value otherwise.
func (o *IssueStreamQuery) GetTeamHandles() []string {
	if o == nil || o.TeamHandles == nil {
		var ret []string
		return ret
	}
	return o.TeamHandles
}

// GetTeamHandlesOk returns a tuple with the TeamHandles field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStreamQuery) GetTeamHandlesOk() (*[]string, bool) {
	if o == nil || o.TeamHandles == nil {
		return nil, false
	}
	return &o.TeamHandles, true
}

// HasTeamHandles returns a boolean if a field has been set.
func (o *IssueStreamQuery) HasTeamHandles() bool {
	return o != nil && o.TeamHandles != nil
}

// SetTeamHandles gets a reference to the given []string and assigns it to the TeamHandles field.
func (o *IssueStreamQuery) SetTeamHandles(v []string) {
	o.TeamHandles = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueStreamQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AssigneeUuids != nil {
		toSerialize["assignee_uuids"] = o.AssigneeUuids
	}
	if o.CodeGenFixStates != nil {
		toSerialize["code_gen_fix_states"] = o.CodeGenFixStates
	}
	if o.CrossOrgUuids != nil {
		toSerialize["cross_org_uuids"] = o.CrossOrgUuids
	}
	toSerialize["data_source"] = o.DataSource
	if o.Indexes != nil {
		toSerialize["indexes"] = o.Indexes
	}
	if o.Muted != nil {
		toSerialize["muted"] = o.Muted
	}
	if o.Persona != nil {
		toSerialize["persona"] = o.Persona
	}
	toSerialize["query_string"] = o.QueryString
	if o.Sort != nil {
		toSerialize["sort"] = o.Sort
	}
	if o.States != nil {
		toSerialize["states"] = o.States
	}
	if o.SuspectedCauses != nil {
		toSerialize["suspected_causes"] = o.SuspectedCauses
	}
	if o.TeamHandles != nil {
		toSerialize["team_handles"] = o.TeamHandles
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueStreamQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AssigneeUuids    []string               `json:"assignee_uuids,omitempty"`
		CodeGenFixStates []string               `json:"code_gen_fix_states,omitempty"`
		CrossOrgUuids    []string               `json:"cross_org_uuids,omitempty"`
		DataSource       *IssueStreamDataSource `json:"data_source"`
		Indexes          []string               `json:"indexes,omitempty"`
		Muted            *bool                  `json:"muted,omitempty"`
		Persona          *IssueStreamPersona    `json:"persona,omitempty"`
		QueryString      *string                `json:"query_string"`
		Sort             *IssueStreamSort       `json:"sort,omitempty"`
		States           []IssueStreamState     `json:"states,omitempty"`
		SuspectedCauses  []string               `json:"suspected_causes,omitempty"`
		TeamHandles      []string               `json:"team_handles,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DataSource == nil {
		return fmt.Errorf("required field data_source missing")
	}
	if all.QueryString == nil {
		return fmt.Errorf("required field query_string missing")
	}

	hasInvalidField := false
	o.AssigneeUuids = all.AssigneeUuids
	o.CodeGenFixStates = all.CodeGenFixStates
	o.CrossOrgUuids = all.CrossOrgUuids
	if !all.DataSource.IsValid() {
		hasInvalidField = true
	} else {
		o.DataSource = *all.DataSource
	}
	o.Indexes = all.Indexes
	o.Muted = all.Muted
	if all.Persona != nil && !all.Persona.IsValid() {
		hasInvalidField = true
	} else {
		o.Persona = all.Persona
	}
	o.QueryString = *all.QueryString
	if all.Sort != nil && all.Sort.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Sort = all.Sort
	o.States = all.States
	o.SuspectedCauses = all.SuspectedCauses
	o.TeamHandles = all.TeamHandles

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
