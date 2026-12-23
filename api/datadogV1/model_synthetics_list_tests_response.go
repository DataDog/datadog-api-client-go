// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SyntheticsListTestsResponse Synthetic test configurations.
// Search responses also include `total` (matches before per-test access filtering) and `facets` (value counts).
// `total` can report 10,000 even when more tests match. Do not treat that value as an exact total.
// In TypeScript, these are available as `response.additionalProperties?.total` and
// `response.additionalProperties?.facets`.
type SyntheticsListTestsResponse struct {
	// Metadata for paginated responses from the Get the list of all Synthetic tests endpoint.
	// The Search Synthetic tests with filters endpoint does not return this metadata.
	Meta *SyntheticsListTestsResponseMeta `json:"meta,omitempty"`
	// Array of Synthetic tests configuration.
	Tests []SyntheticsTestDetailsWithoutSteps `json:"tests,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSyntheticsListTestsResponse instantiates a new SyntheticsListTestsResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSyntheticsListTestsResponse() *SyntheticsListTestsResponse {
	this := SyntheticsListTestsResponse{}
	return &this
}

// NewSyntheticsListTestsResponseWithDefaults instantiates a new SyntheticsListTestsResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSyntheticsListTestsResponseWithDefaults() *SyntheticsListTestsResponse {
	this := SyntheticsListTestsResponse{}
	return &this
}

// GetMeta returns the Meta field value if set, zero value otherwise.
func (o *SyntheticsListTestsResponse) GetMeta() SyntheticsListTestsResponseMeta {
	if o == nil || o.Meta == nil {
		var ret SyntheticsListTestsResponseMeta
		return ret
	}
	return *o.Meta
}

// GetMetaOk returns a tuple with the Meta field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SyntheticsListTestsResponse) GetMetaOk() (*SyntheticsListTestsResponseMeta, bool) {
	if o == nil || o.Meta == nil {
		return nil, false
	}
	return o.Meta, true
}

// HasMeta returns a boolean if a field has been set.
func (o *SyntheticsListTestsResponse) HasMeta() bool {
	return o != nil && o.Meta != nil
}

// SetMeta gets a reference to the given SyntheticsListTestsResponseMeta and assigns it to the Meta field.
func (o *SyntheticsListTestsResponse) SetMeta(v SyntheticsListTestsResponseMeta) {
	o.Meta = &v
}

// GetTests returns the Tests field value if set, zero value otherwise.
func (o *SyntheticsListTestsResponse) GetTests() []SyntheticsTestDetailsWithoutSteps {
	if o == nil || o.Tests == nil {
		var ret []SyntheticsTestDetailsWithoutSteps
		return ret
	}
	return o.Tests
}

// GetTestsOk returns a tuple with the Tests field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SyntheticsListTestsResponse) GetTestsOk() (*[]SyntheticsTestDetailsWithoutSteps, bool) {
	if o == nil || o.Tests == nil {
		return nil, false
	}
	return &o.Tests, true
}

// HasTests returns a boolean if a field has been set.
func (o *SyntheticsListTestsResponse) HasTests() bool {
	return o != nil && o.Tests != nil
}

// SetTests gets a reference to the given []SyntheticsTestDetailsWithoutSteps and assigns it to the Tests field.
func (o *SyntheticsListTestsResponse) SetTests(v []SyntheticsTestDetailsWithoutSteps) {
	o.Tests = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SyntheticsListTestsResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Meta != nil {
		toSerialize["meta"] = o.Meta
	}
	if o.Tests != nil {
		toSerialize["tests"] = o.Tests
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SyntheticsListTestsResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Meta  *SyntheticsListTestsResponseMeta    `json:"meta,omitempty"`
		Tests []SyntheticsTestDetailsWithoutSteps `json:"tests,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"meta", "tests"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Meta != nil && all.Meta.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Meta = all.Meta
	o.Tests = all.Tests

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
