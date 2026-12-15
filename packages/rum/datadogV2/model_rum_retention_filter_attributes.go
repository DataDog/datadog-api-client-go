// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMRetentionFilterAttributes The object describing attributes of a RUM retention filter.
type RUMRetentionFilterAttributes struct {
	// The configuration for cross-product retention filters.
	CrossProductSampling *RUMCrossProductSampling `json:"cross_product_sampling,omitempty"`
	// Whether the retention filter is enabled.
	Enabled *bool `json:"enabled,omitempty"`
	// The type of RUM events to filter on.
	EventType *RUMRetentionFilterEventType `json:"event_type,omitempty"`
	// The name of a RUM retention filter.
	Name *string `json:"name,omitempty"`
	// The query string for a RUM retention filter.
	Query *string `json:"query,omitempty"`
	// The sample rate for a RUM retention filter, between 0.1 and 100. Values are truncated to one decimal place.
	SampleRate *float64 `json:"sample_rate,omitempty"`
	// The product whose events the retention filter applies to.
	Track *RUMRetentionFilterTrack `json:"track,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRUMRetentionFilterAttributes instantiates a new RUMRetentionFilterAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRUMRetentionFilterAttributes() *RUMRetentionFilterAttributes {
	this := RUMRetentionFilterAttributes{}
	return &this
}

// NewRUMRetentionFilterAttributesWithDefaults instantiates a new RUMRetentionFilterAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRUMRetentionFilterAttributesWithDefaults() *RUMRetentionFilterAttributes {
	this := RUMRetentionFilterAttributes{}
	return &this
}

// GetCrossProductSampling returns the CrossProductSampling field value if set, zero value otherwise.
func (o *RUMRetentionFilterAttributes) GetCrossProductSampling() RUMCrossProductSampling {
	if o == nil || o.CrossProductSampling == nil {
		var ret RUMCrossProductSampling
		return ret
	}
	return *o.CrossProductSampling
}

// GetCrossProductSamplingOk returns a tuple with the CrossProductSampling field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterAttributes) GetCrossProductSamplingOk() (*RUMCrossProductSampling, bool) {
	if o == nil || o.CrossProductSampling == nil {
		return nil, false
	}
	return o.CrossProductSampling, true
}

// HasCrossProductSampling returns a boolean if a field has been set.
func (o *RUMRetentionFilterAttributes) HasCrossProductSampling() bool {
	return o != nil && o.CrossProductSampling != nil
}

// SetCrossProductSampling gets a reference to the given RUMCrossProductSampling and assigns it to the CrossProductSampling field.
func (o *RUMRetentionFilterAttributes) SetCrossProductSampling(v RUMCrossProductSampling) {
	o.CrossProductSampling = &v
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *RUMRetentionFilterAttributes) GetEnabled() bool {
	if o == nil || o.Enabled == nil {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil || o.Enabled == nil {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *RUMRetentionFilterAttributes) HasEnabled() bool {
	return o != nil && o.Enabled != nil
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *RUMRetentionFilterAttributes) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetEventType returns the EventType field value if set, zero value otherwise.
func (o *RUMRetentionFilterAttributes) GetEventType() RUMRetentionFilterEventType {
	if o == nil || o.EventType == nil {
		var ret RUMRetentionFilterEventType
		return ret
	}
	return *o.EventType
}

// GetEventTypeOk returns a tuple with the EventType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterAttributes) GetEventTypeOk() (*RUMRetentionFilterEventType, bool) {
	if o == nil || o.EventType == nil {
		return nil, false
	}
	return o.EventType, true
}

// HasEventType returns a boolean if a field has been set.
func (o *RUMRetentionFilterAttributes) HasEventType() bool {
	return o != nil && o.EventType != nil
}

// SetEventType gets a reference to the given RUMRetentionFilterEventType and assigns it to the EventType field.
func (o *RUMRetentionFilterAttributes) SetEventType(v RUMRetentionFilterEventType) {
	o.EventType = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *RUMRetentionFilterAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *RUMRetentionFilterAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *RUMRetentionFilterAttributes) SetName(v string) {
	o.Name = &v
}

// GetQuery returns the Query field value if set, zero value otherwise.
func (o *RUMRetentionFilterAttributes) GetQuery() string {
	if o == nil || o.Query == nil {
		var ret string
		return ret
	}
	return *o.Query
}

// GetQueryOk returns a tuple with the Query field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterAttributes) GetQueryOk() (*string, bool) {
	if o == nil || o.Query == nil {
		return nil, false
	}
	return o.Query, true
}

// HasQuery returns a boolean if a field has been set.
func (o *RUMRetentionFilterAttributes) HasQuery() bool {
	return o != nil && o.Query != nil
}

// SetQuery gets a reference to the given string and assigns it to the Query field.
func (o *RUMRetentionFilterAttributes) SetQuery(v string) {
	o.Query = &v
}

// GetSampleRate returns the SampleRate field value if set, zero value otherwise.
func (o *RUMRetentionFilterAttributes) GetSampleRate() float64 {
	if o == nil || o.SampleRate == nil {
		var ret float64
		return ret
	}
	return *o.SampleRate
}

// GetSampleRateOk returns a tuple with the SampleRate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterAttributes) GetSampleRateOk() (*float64, bool) {
	if o == nil || o.SampleRate == nil {
		return nil, false
	}
	return o.SampleRate, true
}

// HasSampleRate returns a boolean if a field has been set.
func (o *RUMRetentionFilterAttributes) HasSampleRate() bool {
	return o != nil && o.SampleRate != nil
}

// SetSampleRate gets a reference to the given float64 and assigns it to the SampleRate field.
func (o *RUMRetentionFilterAttributes) SetSampleRate(v float64) {
	o.SampleRate = &v
}

// GetTrack returns the Track field value if set, zero value otherwise.
func (o *RUMRetentionFilterAttributes) GetTrack() RUMRetentionFilterTrack {
	if o == nil || o.Track == nil {
		var ret RUMRetentionFilterTrack
		return ret
	}
	return *o.Track
}

// GetTrackOk returns a tuple with the Track field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterAttributes) GetTrackOk() (*RUMRetentionFilterTrack, bool) {
	if o == nil || o.Track == nil {
		return nil, false
	}
	return o.Track, true
}

// HasTrack returns a boolean if a field has been set.
func (o *RUMRetentionFilterAttributes) HasTrack() bool {
	return o != nil && o.Track != nil
}

// SetTrack gets a reference to the given RUMRetentionFilterTrack and assigns it to the Track field.
func (o *RUMRetentionFilterAttributes) SetTrack(v RUMRetentionFilterTrack) {
	o.Track = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RUMRetentionFilterAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CrossProductSampling != nil {
		toSerialize["cross_product_sampling"] = o.CrossProductSampling
	}
	if o.Enabled != nil {
		toSerialize["enabled"] = o.Enabled
	}
	if o.EventType != nil {
		toSerialize["event_type"] = o.EventType
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Query != nil {
		toSerialize["query"] = o.Query
	}
	if o.SampleRate != nil {
		toSerialize["sample_rate"] = o.SampleRate
	}
	if o.Track != nil {
		toSerialize["track"] = o.Track
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RUMRetentionFilterAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CrossProductSampling *RUMCrossProductSampling     `json:"cross_product_sampling,omitempty"`
		Enabled              *bool                        `json:"enabled,omitempty"`
		EventType            *RUMRetentionFilterEventType `json:"event_type,omitempty"`
		Name                 *string                      `json:"name,omitempty"`
		Query                *string                      `json:"query,omitempty"`
		SampleRate           *float64                     `json:"sample_rate,omitempty"`
		Track                *RUMRetentionFilterTrack     `json:"track,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cross_product_sampling", "enabled", "event_type", "name", "query", "sample_rate", "track"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.CrossProductSampling != nil && all.CrossProductSampling.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.CrossProductSampling = all.CrossProductSampling
	o.Enabled = all.Enabled
	if all.EventType != nil && !all.EventType.IsValid() {
		hasInvalidField = true
	} else {
		o.EventType = all.EventType
	}
	o.Name = all.Name
	o.Query = all.Query
	o.SampleRate = all.SampleRate
	if all.Track != nil && !all.Track.IsValid() {
		hasInvalidField = true
	} else {
		o.Track = all.Track
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
