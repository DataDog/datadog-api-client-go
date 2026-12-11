// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ErrorTrackingSkipReasonAttributes Attributes of an Error Tracking skip reason.
type ErrorTrackingSkipReasonAttributes struct {
	// Category of the skip reason.
	Category string `json:"category"`
	// Explanations for a skip reason, keyed by source.
	Explanations map[string]ErrorTrackingSkipReasonExplanation `json:"explanations"`
	// Error Tracking settings page where you manage the skip reason.
	ManagedIn *ErrorTrackingSkipReasonManagedIn `json:"managed_in,omitempty"`
	// Whether the skip reason indicates a problem to fix or expected behavior.
	Severity ErrorTrackingSkipReasonSeverity `json:"severity"`
	// Human-readable title of the skip reason.
	Title string `json:"title"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewErrorTrackingSkipReasonAttributes instantiates a new ErrorTrackingSkipReasonAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewErrorTrackingSkipReasonAttributes(category string, explanations map[string]ErrorTrackingSkipReasonExplanation, severity ErrorTrackingSkipReasonSeverity, title string) *ErrorTrackingSkipReasonAttributes {
	this := ErrorTrackingSkipReasonAttributes{}
	this.Category = category
	this.Explanations = explanations
	this.Severity = severity
	this.Title = title
	return &this
}

// NewErrorTrackingSkipReasonAttributesWithDefaults instantiates a new ErrorTrackingSkipReasonAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewErrorTrackingSkipReasonAttributesWithDefaults() *ErrorTrackingSkipReasonAttributes {
	this := ErrorTrackingSkipReasonAttributes{}
	return &this
}

// GetCategory returns the Category field value.
func (o *ErrorTrackingSkipReasonAttributes) GetCategory() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingSkipReasonAttributes) GetCategoryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *ErrorTrackingSkipReasonAttributes) SetCategory(v string) {
	o.Category = v
}

// GetExplanations returns the Explanations field value.
func (o *ErrorTrackingSkipReasonAttributes) GetExplanations() map[string]ErrorTrackingSkipReasonExplanation {
	if o == nil {
		var ret map[string]ErrorTrackingSkipReasonExplanation
		return ret
	}
	return o.Explanations
}

// GetExplanationsOk returns a tuple with the Explanations field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingSkipReasonAttributes) GetExplanationsOk() (*map[string]ErrorTrackingSkipReasonExplanation, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Explanations, true
}

// SetExplanations sets field value.
func (o *ErrorTrackingSkipReasonAttributes) SetExplanations(v map[string]ErrorTrackingSkipReasonExplanation) {
	o.Explanations = v
}

// GetManagedIn returns the ManagedIn field value if set, zero value otherwise.
func (o *ErrorTrackingSkipReasonAttributes) GetManagedIn() ErrorTrackingSkipReasonManagedIn {
	if o == nil || o.ManagedIn == nil {
		var ret ErrorTrackingSkipReasonManagedIn
		return ret
	}
	return *o.ManagedIn
}

// GetManagedInOk returns a tuple with the ManagedIn field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ErrorTrackingSkipReasonAttributes) GetManagedInOk() (*ErrorTrackingSkipReasonManagedIn, bool) {
	if o == nil || o.ManagedIn == nil {
		return nil, false
	}
	return o.ManagedIn, true
}

// HasManagedIn returns a boolean if a field has been set.
func (o *ErrorTrackingSkipReasonAttributes) HasManagedIn() bool {
	return o != nil && o.ManagedIn != nil
}

// SetManagedIn gets a reference to the given ErrorTrackingSkipReasonManagedIn and assigns it to the ManagedIn field.
func (o *ErrorTrackingSkipReasonAttributes) SetManagedIn(v ErrorTrackingSkipReasonManagedIn) {
	o.ManagedIn = &v
}

// GetSeverity returns the Severity field value.
func (o *ErrorTrackingSkipReasonAttributes) GetSeverity() ErrorTrackingSkipReasonSeverity {
	if o == nil {
		var ret ErrorTrackingSkipReasonSeverity
		return ret
	}
	return o.Severity
}

// GetSeverityOk returns a tuple with the Severity field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingSkipReasonAttributes) GetSeverityOk() (*ErrorTrackingSkipReasonSeverity, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Severity, true
}

// SetSeverity sets field value.
func (o *ErrorTrackingSkipReasonAttributes) SetSeverity(v ErrorTrackingSkipReasonSeverity) {
	o.Severity = v
}

// GetTitle returns the Title field value.
func (o *ErrorTrackingSkipReasonAttributes) GetTitle() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Title
}

// GetTitleOk returns a tuple with the Title field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingSkipReasonAttributes) GetTitleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Title, true
}

// SetTitle sets field value.
func (o *ErrorTrackingSkipReasonAttributes) SetTitle(v string) {
	o.Title = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ErrorTrackingSkipReasonAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["category"] = o.Category
	toSerialize["explanations"] = o.Explanations
	if o.ManagedIn != nil {
		toSerialize["managed_in"] = o.ManagedIn
	}
	toSerialize["severity"] = o.Severity
	toSerialize["title"] = o.Title

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ErrorTrackingSkipReasonAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category     *string                                        `json:"category"`
		Explanations *map[string]ErrorTrackingSkipReasonExplanation `json:"explanations"`
		ManagedIn    *ErrorTrackingSkipReasonManagedIn              `json:"managed_in,omitempty"`
		Severity     *ErrorTrackingSkipReasonSeverity               `json:"severity"`
		Title        *string                                        `json:"title"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Category == nil {
		return fmt.Errorf("required field category missing")
	}
	if all.Explanations == nil {
		return fmt.Errorf("required field explanations missing")
	}
	if all.Severity == nil {
		return fmt.Errorf("required field severity missing")
	}
	if all.Title == nil {
		return fmt.Errorf("required field title missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "explanations", "managed_in", "severity", "title"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Category = *all.Category
	o.Explanations = *all.Explanations
	if all.ManagedIn != nil && !all.ManagedIn.IsValid() {
		hasInvalidField = true
	} else {
		o.ManagedIn = all.ManagedIn
	}
	if !all.Severity.IsValid() {
		hasInvalidField = true
	} else {
		o.Severity = *all.Severity
	}
	o.Title = *all.Title

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
