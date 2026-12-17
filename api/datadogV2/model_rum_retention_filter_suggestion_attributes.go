// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RUMRetentionFilterSuggestionAttributes The filter configuration and coverage information for a suggestion.
type RUMRetentionFilterSuggestionAttributes struct {
	// The category that the suggestion appears under.
	Category RUMRetentionFilterSuggestionCategory `json:"category"`
	// The RUM event type that the suggested filter applies to.
	EventType RUMRetentionFilterSuggestionEventType `json:"event_type"`
	// IDs of existing retention filters that cover this suggestion. Omitted when no filter matches
	// or coverage could not be evaluated.
	MatchingRetentionFilterIds []string `json:"matching_retention_filter_ids,omitempty"`
	// The suggested filter name.
	Name string `json:"name"`
	// The suggested filter query.
	Query string `json:"query"`
	// The ID of the existing retention filter targeted by an edit suggestion. Omitted when there is no filter to edit.
	RetentionFilterToEditId *string `json:"retention_filter_to_edit_id,omitempty"`
	// The percentage of matching sessions the suggested filter should retain.
	SampleRate float64 `json:"sample_rate"`
	// How the suggestion was generated. A `static` suggestion comes from a predefined set.
	// A `dynamic` suggestion is based on the application's RUM data.
	// An `edit` suggestion recommends changing the retention rate of an existing filter when one is available.
	Source RUMRetentionFilterSuggestionSource `json:"source"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRUMRetentionFilterSuggestionAttributes instantiates a new RUMRetentionFilterSuggestionAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRUMRetentionFilterSuggestionAttributes(category RUMRetentionFilterSuggestionCategory, eventType RUMRetentionFilterSuggestionEventType, name string, query string, sampleRate float64, source RUMRetentionFilterSuggestionSource) *RUMRetentionFilterSuggestionAttributes {
	this := RUMRetentionFilterSuggestionAttributes{}
	this.Category = category
	this.EventType = eventType
	this.Name = name
	this.Query = query
	this.SampleRate = sampleRate
	this.Source = source
	return &this
}

// NewRUMRetentionFilterSuggestionAttributesWithDefaults instantiates a new RUMRetentionFilterSuggestionAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRUMRetentionFilterSuggestionAttributesWithDefaults() *RUMRetentionFilterSuggestionAttributes {
	this := RUMRetentionFilterSuggestionAttributes{}
	return &this
}

// GetCategory returns the Category field value.
func (o *RUMRetentionFilterSuggestionAttributes) GetCategory() RUMRetentionFilterSuggestionCategory {
	if o == nil {
		var ret RUMRetentionFilterSuggestionCategory
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterSuggestionAttributes) GetCategoryOk() (*RUMRetentionFilterSuggestionCategory, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *RUMRetentionFilterSuggestionAttributes) SetCategory(v RUMRetentionFilterSuggestionCategory) {
	o.Category = v
}

// GetEventType returns the EventType field value.
func (o *RUMRetentionFilterSuggestionAttributes) GetEventType() RUMRetentionFilterSuggestionEventType {
	if o == nil {
		var ret RUMRetentionFilterSuggestionEventType
		return ret
	}
	return o.EventType
}

// GetEventTypeOk returns a tuple with the EventType field value
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterSuggestionAttributes) GetEventTypeOk() (*RUMRetentionFilterSuggestionEventType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.EventType, true
}

// SetEventType sets field value.
func (o *RUMRetentionFilterSuggestionAttributes) SetEventType(v RUMRetentionFilterSuggestionEventType) {
	o.EventType = v
}

// GetMatchingRetentionFilterIds returns the MatchingRetentionFilterIds field value if set, zero value otherwise.
func (o *RUMRetentionFilterSuggestionAttributes) GetMatchingRetentionFilterIds() []string {
	if o == nil || o.MatchingRetentionFilterIds == nil {
		var ret []string
		return ret
	}
	return o.MatchingRetentionFilterIds
}

// GetMatchingRetentionFilterIdsOk returns a tuple with the MatchingRetentionFilterIds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterSuggestionAttributes) GetMatchingRetentionFilterIdsOk() (*[]string, bool) {
	if o == nil || o.MatchingRetentionFilterIds == nil {
		return nil, false
	}
	return &o.MatchingRetentionFilterIds, true
}

// HasMatchingRetentionFilterIds returns a boolean if a field has been set.
func (o *RUMRetentionFilterSuggestionAttributes) HasMatchingRetentionFilterIds() bool {
	return o != nil && o.MatchingRetentionFilterIds != nil
}

// SetMatchingRetentionFilterIds gets a reference to the given []string and assigns it to the MatchingRetentionFilterIds field.
func (o *RUMRetentionFilterSuggestionAttributes) SetMatchingRetentionFilterIds(v []string) {
	o.MatchingRetentionFilterIds = v
}

// GetName returns the Name field value.
func (o *RUMRetentionFilterSuggestionAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterSuggestionAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *RUMRetentionFilterSuggestionAttributes) SetName(v string) {
	o.Name = v
}

// GetQuery returns the Query field value.
func (o *RUMRetentionFilterSuggestionAttributes) GetQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterSuggestionAttributes) GetQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *RUMRetentionFilterSuggestionAttributes) SetQuery(v string) {
	o.Query = v
}

// GetRetentionFilterToEditId returns the RetentionFilterToEditId field value if set, zero value otherwise.
func (o *RUMRetentionFilterSuggestionAttributes) GetRetentionFilterToEditId() string {
	if o == nil || o.RetentionFilterToEditId == nil {
		var ret string
		return ret
	}
	return *o.RetentionFilterToEditId
}

// GetRetentionFilterToEditIdOk returns a tuple with the RetentionFilterToEditId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterSuggestionAttributes) GetRetentionFilterToEditIdOk() (*string, bool) {
	if o == nil || o.RetentionFilterToEditId == nil {
		return nil, false
	}
	return o.RetentionFilterToEditId, true
}

// HasRetentionFilterToEditId returns a boolean if a field has been set.
func (o *RUMRetentionFilterSuggestionAttributes) HasRetentionFilterToEditId() bool {
	return o != nil && o.RetentionFilterToEditId != nil
}

// SetRetentionFilterToEditId gets a reference to the given string and assigns it to the RetentionFilterToEditId field.
func (o *RUMRetentionFilterSuggestionAttributes) SetRetentionFilterToEditId(v string) {
	o.RetentionFilterToEditId = &v
}

// GetSampleRate returns the SampleRate field value.
func (o *RUMRetentionFilterSuggestionAttributes) GetSampleRate() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.SampleRate
}

// GetSampleRateOk returns a tuple with the SampleRate field value
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterSuggestionAttributes) GetSampleRateOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SampleRate, true
}

// SetSampleRate sets field value.
func (o *RUMRetentionFilterSuggestionAttributes) SetSampleRate(v float64) {
	o.SampleRate = v
}

// GetSource returns the Source field value.
func (o *RUMRetentionFilterSuggestionAttributes) GetSource() RUMRetentionFilterSuggestionSource {
	if o == nil {
		var ret RUMRetentionFilterSuggestionSource
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterSuggestionAttributes) GetSourceOk() (*RUMRetentionFilterSuggestionSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *RUMRetentionFilterSuggestionAttributes) SetSource(v RUMRetentionFilterSuggestionSource) {
	o.Source = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RUMRetentionFilterSuggestionAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["category"] = o.Category
	toSerialize["event_type"] = o.EventType
	if o.MatchingRetentionFilterIds != nil {
		toSerialize["matching_retention_filter_ids"] = o.MatchingRetentionFilterIds
	}
	toSerialize["name"] = o.Name
	toSerialize["query"] = o.Query
	if o.RetentionFilterToEditId != nil {
		toSerialize["retention_filter_to_edit_id"] = o.RetentionFilterToEditId
	}
	toSerialize["sample_rate"] = o.SampleRate
	toSerialize["source"] = o.Source

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RUMRetentionFilterSuggestionAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category                   *RUMRetentionFilterSuggestionCategory  `json:"category"`
		EventType                  *RUMRetentionFilterSuggestionEventType `json:"event_type"`
		MatchingRetentionFilterIds []string                               `json:"matching_retention_filter_ids,omitempty"`
		Name                       *string                                `json:"name"`
		Query                      *string                                `json:"query"`
		RetentionFilterToEditId    *string                                `json:"retention_filter_to_edit_id,omitempty"`
		SampleRate                 *float64                               `json:"sample_rate"`
		Source                     *RUMRetentionFilterSuggestionSource    `json:"source"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Category == nil {
		return fmt.Errorf("required field category missing")
	}
	if all.EventType == nil {
		return fmt.Errorf("required field event_type missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if all.SampleRate == nil {
		return fmt.Errorf("required field sample_rate missing")
	}
	if all.Source == nil {
		return fmt.Errorf("required field source missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "event_type", "matching_retention_filter_ids", "name", "query", "retention_filter_to_edit_id", "sample_rate", "source"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Category.IsValid() {
		hasInvalidField = true
	} else {
		o.Category = *all.Category
	}
	if !all.EventType.IsValid() {
		hasInvalidField = true
	} else {
		o.EventType = *all.EventType
	}
	o.MatchingRetentionFilterIds = all.MatchingRetentionFilterIds
	o.Name = *all.Name
	o.Query = *all.Query
	o.RetentionFilterToEditId = all.RetentionFilterToEditId
	o.SampleRate = *all.SampleRate
	if !all.Source.IsValid() {
		hasInvalidField = true
	} else {
		o.Source = *all.Source
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
