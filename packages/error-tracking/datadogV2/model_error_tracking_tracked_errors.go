// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ErrorTrackingTrackedErrors Tracked error counts for one source.
type ErrorTrackingTrackedErrors struct {
	// Number of tracked errors for this source.
	Count int64 `json:"count"`
	// Event search query that finds these tracked errors on the source.
	Query string `json:"query"`
	// Error Tracking ingestion source.
	Source ErrorTrackingIngestionSource `json:"source"`
	// Top breakdown of where errors come from.
	Top ErrorTrackingIngestionTop `json:"top"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewErrorTrackingTrackedErrors instantiates a new ErrorTrackingTrackedErrors object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewErrorTrackingTrackedErrors(count int64, query string, source ErrorTrackingIngestionSource, top ErrorTrackingIngestionTop) *ErrorTrackingTrackedErrors {
	this := ErrorTrackingTrackedErrors{}
	this.Count = count
	this.Query = query
	this.Source = source
	this.Top = top
	return &this
}

// NewErrorTrackingTrackedErrorsWithDefaults instantiates a new ErrorTrackingTrackedErrors object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewErrorTrackingTrackedErrorsWithDefaults() *ErrorTrackingTrackedErrors {
	this := ErrorTrackingTrackedErrors{}
	return &this
}

// GetCount returns the Count field value.
func (o *ErrorTrackingTrackedErrors) GetCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Count
}

// GetCountOk returns a tuple with the Count field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingTrackedErrors) GetCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Count, true
}

// SetCount sets field value.
func (o *ErrorTrackingTrackedErrors) SetCount(v int64) {
	o.Count = v
}

// GetQuery returns the Query field value.
func (o *ErrorTrackingTrackedErrors) GetQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingTrackedErrors) GetQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *ErrorTrackingTrackedErrors) SetQuery(v string) {
	o.Query = v
}

// GetSource returns the Source field value.
func (o *ErrorTrackingTrackedErrors) GetSource() ErrorTrackingIngestionSource {
	if o == nil {
		var ret ErrorTrackingIngestionSource
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingTrackedErrors) GetSourceOk() (*ErrorTrackingIngestionSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *ErrorTrackingTrackedErrors) SetSource(v ErrorTrackingIngestionSource) {
	o.Source = v
}

// GetTop returns the Top field value.
func (o *ErrorTrackingTrackedErrors) GetTop() ErrorTrackingIngestionTop {
	if o == nil {
		var ret ErrorTrackingIngestionTop
		return ret
	}
	return o.Top
}

// GetTopOk returns a tuple with the Top field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingTrackedErrors) GetTopOk() (*ErrorTrackingIngestionTop, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Top, true
}

// SetTop sets field value.
func (o *ErrorTrackingTrackedErrors) SetTop(v ErrorTrackingIngestionTop) {
	o.Top = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ErrorTrackingTrackedErrors) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["count"] = o.Count
	toSerialize["query"] = o.Query
	toSerialize["source"] = o.Source
	toSerialize["top"] = o.Top

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ErrorTrackingTrackedErrors) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Count  *int64                        `json:"count"`
		Query  *string                       `json:"query"`
		Source *ErrorTrackingIngestionSource `json:"source"`
		Top    *ErrorTrackingIngestionTop    `json:"top"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Count == nil {
		return fmt.Errorf("required field count missing")
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if all.Source == nil {
		return fmt.Errorf("required field source missing")
	}
	if all.Top == nil {
		return fmt.Errorf("required field top missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"count", "query", "source", "top"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Count = *all.Count
	o.Query = *all.Query
	if !all.Source.IsValid() {
		hasInvalidField = true
	} else {
		o.Source = *all.Source
	}
	if all.Top.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Top = *all.Top

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
