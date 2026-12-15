// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ErrorTrackingIngestionSummaryAttributes Attributes of an Error Tracking ingestion summary.
type ErrorTrackingIngestionSummaryAttributes struct {
	// Skipped error counts per source and skip reason.
	SkippedErrors []ErrorTrackingSkippedErrors `json:"skipped_errors"`
	// Tracked error counts per source.
	TrackedErrors []ErrorTrackingTrackedErrors `json:"tracked_errors"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewErrorTrackingIngestionSummaryAttributes instantiates a new ErrorTrackingIngestionSummaryAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewErrorTrackingIngestionSummaryAttributes(skippedErrors []ErrorTrackingSkippedErrors, trackedErrors []ErrorTrackingTrackedErrors) *ErrorTrackingIngestionSummaryAttributes {
	this := ErrorTrackingIngestionSummaryAttributes{}
	this.SkippedErrors = skippedErrors
	this.TrackedErrors = trackedErrors
	return &this
}

// NewErrorTrackingIngestionSummaryAttributesWithDefaults instantiates a new ErrorTrackingIngestionSummaryAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewErrorTrackingIngestionSummaryAttributesWithDefaults() *ErrorTrackingIngestionSummaryAttributes {
	this := ErrorTrackingIngestionSummaryAttributes{}
	return &this
}

// GetSkippedErrors returns the SkippedErrors field value.
func (o *ErrorTrackingIngestionSummaryAttributes) GetSkippedErrors() []ErrorTrackingSkippedErrors {
	if o == nil {
		var ret []ErrorTrackingSkippedErrors
		return ret
	}
	return o.SkippedErrors
}

// GetSkippedErrorsOk returns a tuple with the SkippedErrors field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingIngestionSummaryAttributes) GetSkippedErrorsOk() (*[]ErrorTrackingSkippedErrors, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SkippedErrors, true
}

// SetSkippedErrors sets field value.
func (o *ErrorTrackingIngestionSummaryAttributes) SetSkippedErrors(v []ErrorTrackingSkippedErrors) {
	o.SkippedErrors = v
}

// GetTrackedErrors returns the TrackedErrors field value.
func (o *ErrorTrackingIngestionSummaryAttributes) GetTrackedErrors() []ErrorTrackingTrackedErrors {
	if o == nil {
		var ret []ErrorTrackingTrackedErrors
		return ret
	}
	return o.TrackedErrors
}

// GetTrackedErrorsOk returns a tuple with the TrackedErrors field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingIngestionSummaryAttributes) GetTrackedErrorsOk() (*[]ErrorTrackingTrackedErrors, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TrackedErrors, true
}

// SetTrackedErrors sets field value.
func (o *ErrorTrackingIngestionSummaryAttributes) SetTrackedErrors(v []ErrorTrackingTrackedErrors) {
	o.TrackedErrors = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ErrorTrackingIngestionSummaryAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["skipped_errors"] = o.SkippedErrors
	toSerialize["tracked_errors"] = o.TrackedErrors

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ErrorTrackingIngestionSummaryAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		SkippedErrors *[]ErrorTrackingSkippedErrors `json:"skipped_errors"`
		TrackedErrors *[]ErrorTrackingTrackedErrors `json:"tracked_errors"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.SkippedErrors == nil {
		return fmt.Errorf("required field skipped_errors missing")
	}
	if all.TrackedErrors == nil {
		return fmt.Errorf("required field tracked_errors missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"skipped_errors", "tracked_errors"})
	} else {
		return err
	}
	o.SkippedErrors = *all.SkippedErrors
	o.TrackedErrors = *all.TrackedErrors

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
