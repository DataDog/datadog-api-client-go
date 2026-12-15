// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ErrorTrackingSkipReasonExplanation Source-specific explanation of a skip reason.
type ErrorTrackingSkipReasonExplanation struct {
	// Link to a settings page or documentation for a skip reason.
	Link *ErrorTrackingSkipReasonLink `json:"link,omitempty"`
	// Explanation of why errors were skipped for this reason.
	Meaning string `json:"meaning"`
	// Steps to get these errors tracked, if a resolution is available.
	Resolution *string `json:"resolution,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewErrorTrackingSkipReasonExplanation instantiates a new ErrorTrackingSkipReasonExplanation object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewErrorTrackingSkipReasonExplanation(meaning string) *ErrorTrackingSkipReasonExplanation {
	this := ErrorTrackingSkipReasonExplanation{}
	this.Meaning = meaning
	return &this
}

// NewErrorTrackingSkipReasonExplanationWithDefaults instantiates a new ErrorTrackingSkipReasonExplanation object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewErrorTrackingSkipReasonExplanationWithDefaults() *ErrorTrackingSkipReasonExplanation {
	this := ErrorTrackingSkipReasonExplanation{}
	return &this
}

// GetLink returns the Link field value if set, zero value otherwise.
func (o *ErrorTrackingSkipReasonExplanation) GetLink() ErrorTrackingSkipReasonLink {
	if o == nil || o.Link == nil {
		var ret ErrorTrackingSkipReasonLink
		return ret
	}
	return *o.Link
}

// GetLinkOk returns a tuple with the Link field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ErrorTrackingSkipReasonExplanation) GetLinkOk() (*ErrorTrackingSkipReasonLink, bool) {
	if o == nil || o.Link == nil {
		return nil, false
	}
	return o.Link, true
}

// HasLink returns a boolean if a field has been set.
func (o *ErrorTrackingSkipReasonExplanation) HasLink() bool {
	return o != nil && o.Link != nil
}

// SetLink gets a reference to the given ErrorTrackingSkipReasonLink and assigns it to the Link field.
func (o *ErrorTrackingSkipReasonExplanation) SetLink(v ErrorTrackingSkipReasonLink) {
	o.Link = &v
}

// GetMeaning returns the Meaning field value.
func (o *ErrorTrackingSkipReasonExplanation) GetMeaning() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Meaning
}

// GetMeaningOk returns a tuple with the Meaning field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingSkipReasonExplanation) GetMeaningOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Meaning, true
}

// SetMeaning sets field value.
func (o *ErrorTrackingSkipReasonExplanation) SetMeaning(v string) {
	o.Meaning = v
}

// GetResolution returns the Resolution field value if set, zero value otherwise.
func (o *ErrorTrackingSkipReasonExplanation) GetResolution() string {
	if o == nil || o.Resolution == nil {
		var ret string
		return ret
	}
	return *o.Resolution
}

// GetResolutionOk returns a tuple with the Resolution field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ErrorTrackingSkipReasonExplanation) GetResolutionOk() (*string, bool) {
	if o == nil || o.Resolution == nil {
		return nil, false
	}
	return o.Resolution, true
}

// HasResolution returns a boolean if a field has been set.
func (o *ErrorTrackingSkipReasonExplanation) HasResolution() bool {
	return o != nil && o.Resolution != nil
}

// SetResolution gets a reference to the given string and assigns it to the Resolution field.
func (o *ErrorTrackingSkipReasonExplanation) SetResolution(v string) {
	o.Resolution = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ErrorTrackingSkipReasonExplanation) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Link != nil {
		toSerialize["link"] = o.Link
	}
	toSerialize["meaning"] = o.Meaning
	if o.Resolution != nil {
		toSerialize["resolution"] = o.Resolution
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ErrorTrackingSkipReasonExplanation) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Link       *ErrorTrackingSkipReasonLink `json:"link,omitempty"`
		Meaning    *string                      `json:"meaning"`
		Resolution *string                      `json:"resolution,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Meaning == nil {
		return fmt.Errorf("required field meaning missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"link", "meaning", "resolution"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Link != nil && all.Link.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Link = all.Link
	o.Meaning = *all.Meaning
	o.Resolution = all.Resolution

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
