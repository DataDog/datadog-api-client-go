// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LogsPatternsQueryRequestAttributes Settings of the logs patterns query.
type LogsPatternsQueryRequestAttributes struct {
	// The search and filter query settings
	Filter *LogsQueryFilter `json:"filter,omitempty"`
	// Log attributes whose values split the patterns into separate groups.
	// Defaults to `["service", "status"]` when omitted. With an empty array, the patterns
	// are not grouped.
	GroupBy []string `json:"group_by,omitempty"`
	// Options that control how the patterns are computed.
	Options *LogsPatternsQueryOptions `json:"options,omitempty"`
	// Log attribute whose text is grouped into patterns.
	PatternField *string `json:"pattern_field,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLogsPatternsQueryRequestAttributes instantiates a new LogsPatternsQueryRequestAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLogsPatternsQueryRequestAttributes() *LogsPatternsQueryRequestAttributes {
	this := LogsPatternsQueryRequestAttributes{}
	var patternField string = "message"
	this.PatternField = &patternField
	return &this
}

// NewLogsPatternsQueryRequestAttributesWithDefaults instantiates a new LogsPatternsQueryRequestAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLogsPatternsQueryRequestAttributesWithDefaults() *LogsPatternsQueryRequestAttributes {
	this := LogsPatternsQueryRequestAttributes{}
	var patternField string = "message"
	this.PatternField = &patternField
	return &this
}

// GetFilter returns the Filter field value if set, zero value otherwise.
func (o *LogsPatternsQueryRequestAttributes) GetFilter() LogsQueryFilter {
	if o == nil || o.Filter == nil {
		var ret LogsQueryFilter
		return ret
	}
	return *o.Filter
}

// GetFilterOk returns a tuple with the Filter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryRequestAttributes) GetFilterOk() (*LogsQueryFilter, bool) {
	if o == nil || o.Filter == nil {
		return nil, false
	}
	return o.Filter, true
}

// HasFilter returns a boolean if a field has been set.
func (o *LogsPatternsQueryRequestAttributes) HasFilter() bool {
	return o != nil && o.Filter != nil
}

// SetFilter gets a reference to the given LogsQueryFilter and assigns it to the Filter field.
func (o *LogsPatternsQueryRequestAttributes) SetFilter(v LogsQueryFilter) {
	o.Filter = &v
}

// GetGroupBy returns the GroupBy field value if set, zero value otherwise.
func (o *LogsPatternsQueryRequestAttributes) GetGroupBy() []string {
	if o == nil || o.GroupBy == nil {
		var ret []string
		return ret
	}
	return o.GroupBy
}

// GetGroupByOk returns a tuple with the GroupBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryRequestAttributes) GetGroupByOk() (*[]string, bool) {
	if o == nil || o.GroupBy == nil {
		return nil, false
	}
	return &o.GroupBy, true
}

// HasGroupBy returns a boolean if a field has been set.
func (o *LogsPatternsQueryRequestAttributes) HasGroupBy() bool {
	return o != nil && o.GroupBy != nil
}

// SetGroupBy gets a reference to the given []string and assigns it to the GroupBy field.
func (o *LogsPatternsQueryRequestAttributes) SetGroupBy(v []string) {
	o.GroupBy = v
}

// GetOptions returns the Options field value if set, zero value otherwise.
func (o *LogsPatternsQueryRequestAttributes) GetOptions() LogsPatternsQueryOptions {
	if o == nil || o.Options == nil {
		var ret LogsPatternsQueryOptions
		return ret
	}
	return *o.Options
}

// GetOptionsOk returns a tuple with the Options field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryRequestAttributes) GetOptionsOk() (*LogsPatternsQueryOptions, bool) {
	if o == nil || o.Options == nil {
		return nil, false
	}
	return o.Options, true
}

// HasOptions returns a boolean if a field has been set.
func (o *LogsPatternsQueryRequestAttributes) HasOptions() bool {
	return o != nil && o.Options != nil
}

// SetOptions gets a reference to the given LogsPatternsQueryOptions and assigns it to the Options field.
func (o *LogsPatternsQueryRequestAttributes) SetOptions(v LogsPatternsQueryOptions) {
	o.Options = &v
}

// GetPatternField returns the PatternField field value if set, zero value otherwise.
func (o *LogsPatternsQueryRequestAttributes) GetPatternField() string {
	if o == nil || o.PatternField == nil {
		var ret string
		return ret
	}
	return *o.PatternField
}

// GetPatternFieldOk returns a tuple with the PatternField field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryRequestAttributes) GetPatternFieldOk() (*string, bool) {
	if o == nil || o.PatternField == nil {
		return nil, false
	}
	return o.PatternField, true
}

// HasPatternField returns a boolean if a field has been set.
func (o *LogsPatternsQueryRequestAttributes) HasPatternField() bool {
	return o != nil && o.PatternField != nil
}

// SetPatternField gets a reference to the given string and assigns it to the PatternField field.
func (o *LogsPatternsQueryRequestAttributes) SetPatternField(v string) {
	o.PatternField = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o LogsPatternsQueryRequestAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Filter != nil {
		toSerialize["filter"] = o.Filter
	}
	if o.GroupBy != nil {
		toSerialize["group_by"] = o.GroupBy
	}
	if o.Options != nil {
		toSerialize["options"] = o.Options
	}
	if o.PatternField != nil {
		toSerialize["pattern_field"] = o.PatternField
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LogsPatternsQueryRequestAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Filter       *LogsQueryFilter          `json:"filter,omitempty"`
		GroupBy      []string                  `json:"group_by,omitempty"`
		Options      *LogsPatternsQueryOptions `json:"options,omitempty"`
		PatternField *string                   `json:"pattern_field,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"filter", "group_by", "options", "pattern_field"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Filter != nil && all.Filter.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Filter = all.Filter
	o.GroupBy = all.GroupBy
	if all.Options != nil && all.Options.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Options = all.Options
	o.PatternField = all.PatternField

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
