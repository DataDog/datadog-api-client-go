// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CSMThreatsAgentEventsQueryFilter Search and filter query settings.
type CSMThreatsAgentEventsQueryFilter struct {
	// Minimum time for the requested events. Supports ISO 8601 dates, date math, and timestamps
	// in milliseconds.
	From *string `json:"from,omitempty"`
	// Include internal agent events, such as heartbeats, rule set loads, self-tests, and activity dumps.
	// By default, internal events are excluded, matching the Agent Events explorer.
	IncludeInternalEvents *bool `json:"include_internal_events,omitempty"`
	// Search query following the event search syntax. The query is always scoped to
	// Workload Protection agent events.
	Query *string `json:"query,omitempty"`
	// Maximum time for the requested events. Supports ISO 8601 dates, date math, and timestamps
	// in milliseconds.
	To *string `json:"to,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCSMThreatsAgentEventsQueryFilter instantiates a new CSMThreatsAgentEventsQueryFilter object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCSMThreatsAgentEventsQueryFilter() *CSMThreatsAgentEventsQueryFilter {
	this := CSMThreatsAgentEventsQueryFilter{}
	var from string = "now-15m"
	this.From = &from
	var includeInternalEvents bool = false
	this.IncludeInternalEvents = &includeInternalEvents
	var query string = "*"
	this.Query = &query
	var to string = "now"
	this.To = &to
	return &this
}

// NewCSMThreatsAgentEventsQueryFilterWithDefaults instantiates a new CSMThreatsAgentEventsQueryFilter object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCSMThreatsAgentEventsQueryFilterWithDefaults() *CSMThreatsAgentEventsQueryFilter {
	this := CSMThreatsAgentEventsQueryFilter{}
	var from string = "now-15m"
	this.From = &from
	var includeInternalEvents bool = false
	this.IncludeInternalEvents = &includeInternalEvents
	var query string = "*"
	this.Query = &query
	var to string = "now"
	this.To = &to
	return &this
}

// GetFrom returns the From field value if set, zero value otherwise.
func (o *CSMThreatsAgentEventsQueryFilter) GetFrom() string {
	if o == nil || o.From == nil {
		var ret string
		return ret
	}
	return *o.From
}

// GetFromOk returns a tuple with the From field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CSMThreatsAgentEventsQueryFilter) GetFromOk() (*string, bool) {
	if o == nil || o.From == nil {
		return nil, false
	}
	return o.From, true
}

// HasFrom returns a boolean if a field has been set.
func (o *CSMThreatsAgentEventsQueryFilter) HasFrom() bool {
	return o != nil && o.From != nil
}

// SetFrom gets a reference to the given string and assigns it to the From field.
func (o *CSMThreatsAgentEventsQueryFilter) SetFrom(v string) {
	o.From = &v
}

// GetIncludeInternalEvents returns the IncludeInternalEvents field value if set, zero value otherwise.
func (o *CSMThreatsAgentEventsQueryFilter) GetIncludeInternalEvents() bool {
	if o == nil || o.IncludeInternalEvents == nil {
		var ret bool
		return ret
	}
	return *o.IncludeInternalEvents
}

// GetIncludeInternalEventsOk returns a tuple with the IncludeInternalEvents field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CSMThreatsAgentEventsQueryFilter) GetIncludeInternalEventsOk() (*bool, bool) {
	if o == nil || o.IncludeInternalEvents == nil {
		return nil, false
	}
	return o.IncludeInternalEvents, true
}

// HasIncludeInternalEvents returns a boolean if a field has been set.
func (o *CSMThreatsAgentEventsQueryFilter) HasIncludeInternalEvents() bool {
	return o != nil && o.IncludeInternalEvents != nil
}

// SetIncludeInternalEvents gets a reference to the given bool and assigns it to the IncludeInternalEvents field.
func (o *CSMThreatsAgentEventsQueryFilter) SetIncludeInternalEvents(v bool) {
	o.IncludeInternalEvents = &v
}

// GetQuery returns the Query field value if set, zero value otherwise.
func (o *CSMThreatsAgentEventsQueryFilter) GetQuery() string {
	if o == nil || o.Query == nil {
		var ret string
		return ret
	}
	return *o.Query
}

// GetQueryOk returns a tuple with the Query field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CSMThreatsAgentEventsQueryFilter) GetQueryOk() (*string, bool) {
	if o == nil || o.Query == nil {
		return nil, false
	}
	return o.Query, true
}

// HasQuery returns a boolean if a field has been set.
func (o *CSMThreatsAgentEventsQueryFilter) HasQuery() bool {
	return o != nil && o.Query != nil
}

// SetQuery gets a reference to the given string and assigns it to the Query field.
func (o *CSMThreatsAgentEventsQueryFilter) SetQuery(v string) {
	o.Query = &v
}

// GetTo returns the To field value if set, zero value otherwise.
func (o *CSMThreatsAgentEventsQueryFilter) GetTo() string {
	if o == nil || o.To == nil {
		var ret string
		return ret
	}
	return *o.To
}

// GetToOk returns a tuple with the To field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CSMThreatsAgentEventsQueryFilter) GetToOk() (*string, bool) {
	if o == nil || o.To == nil {
		return nil, false
	}
	return o.To, true
}

// HasTo returns a boolean if a field has been set.
func (o *CSMThreatsAgentEventsQueryFilter) HasTo() bool {
	return o != nil && o.To != nil
}

// SetTo gets a reference to the given string and assigns it to the To field.
func (o *CSMThreatsAgentEventsQueryFilter) SetTo(v string) {
	o.To = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CSMThreatsAgentEventsQueryFilter) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.From != nil {
		toSerialize["from"] = o.From
	}
	if o.IncludeInternalEvents != nil {
		toSerialize["include_internal_events"] = o.IncludeInternalEvents
	}
	if o.Query != nil {
		toSerialize["query"] = o.Query
	}
	if o.To != nil {
		toSerialize["to"] = o.To
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CSMThreatsAgentEventsQueryFilter) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		From                  *string `json:"from,omitempty"`
		IncludeInternalEvents *bool   `json:"include_internal_events,omitempty"`
		Query                 *string `json:"query,omitempty"`
		To                    *string `json:"to,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"from", "include_internal_events", "query", "to"})
	} else {
		return err
	}
	o.From = all.From
	o.IncludeInternalEvents = all.IncludeInternalEvents
	o.Query = all.Query
	o.To = all.To

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
