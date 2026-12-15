// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// LinearIssue Linear issue attached to work item.
type LinearIssue struct {
	// Error message returned when Linear rejected the issue creation request.
	ErrorMessage *string `json:"error_message,omitempty"`
	// Linear issue information.
	Result *LinearIssueResult `json:"result,omitempty"`
	// Status of the workflow that created the Linear issue, for example `IN_PROGRESS`, `COMPLETED` or `FAILED`. A plain string, so new values do not break SDK parsing.
	Status *string `json:"status,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLinearIssue instantiates a new LinearIssue object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLinearIssue() *LinearIssue {
	this := LinearIssue{}
	return &this
}

// NewLinearIssueWithDefaults instantiates a new LinearIssue object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLinearIssueWithDefaults() *LinearIssue {
	this := LinearIssue{}
	return &this
}

// GetErrorMessage returns the ErrorMessage field value if set, zero value otherwise.
func (o *LinearIssue) GetErrorMessage() string {
	if o == nil || o.ErrorMessage == nil {
		var ret string
		return ret
	}
	return *o.ErrorMessage
}

// GetErrorMessageOk returns a tuple with the ErrorMessage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LinearIssue) GetErrorMessageOk() (*string, bool) {
	if o == nil || o.ErrorMessage == nil {
		return nil, false
	}
	return o.ErrorMessage, true
}

// HasErrorMessage returns a boolean if a field has been set.
func (o *LinearIssue) HasErrorMessage() bool {
	return o != nil && o.ErrorMessage != nil
}

// SetErrorMessage gets a reference to the given string and assigns it to the ErrorMessage field.
func (o *LinearIssue) SetErrorMessage(v string) {
	o.ErrorMessage = &v
}

// GetResult returns the Result field value if set, zero value otherwise.
func (o *LinearIssue) GetResult() LinearIssueResult {
	if o == nil || o.Result == nil {
		var ret LinearIssueResult
		return ret
	}
	return *o.Result
}

// GetResultOk returns a tuple with the Result field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LinearIssue) GetResultOk() (*LinearIssueResult, bool) {
	if o == nil || o.Result == nil {
		return nil, false
	}
	return o.Result, true
}

// HasResult returns a boolean if a field has been set.
func (o *LinearIssue) HasResult() bool {
	return o != nil && o.Result != nil
}

// SetResult gets a reference to the given LinearIssueResult and assigns it to the Result field.
func (o *LinearIssue) SetResult(v LinearIssueResult) {
	o.Result = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *LinearIssue) GetStatus() string {
	if o == nil || o.Status == nil {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LinearIssue) GetStatusOk() (*string, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *LinearIssue) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *LinearIssue) SetStatus(v string) {
	o.Status = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o LinearIssue) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ErrorMessage != nil {
		toSerialize["error_message"] = o.ErrorMessage
	}
	if o.Result != nil {
		toSerialize["result"] = o.Result
	}
	if o.Status != nil {
		toSerialize["status"] = o.Status
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LinearIssue) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ErrorMessage *string            `json:"error_message,omitempty"`
		Result       *LinearIssueResult `json:"result,omitempty"`
		Status       *string            `json:"status,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"error_message", "result", "status"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ErrorMessage = all.ErrorMessage
	if all.Result != nil && all.Result.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Result = all.Result
	o.Status = all.Status

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}

// NullableLinearIssue handles when a null is used for LinearIssue.
type NullableLinearIssue struct {
	value *LinearIssue
	isSet bool
}

// Get returns the associated value.
func (v NullableLinearIssue) Get() *LinearIssue {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableLinearIssue) Set(val *LinearIssue) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableLinearIssue) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag/
func (v *NullableLinearIssue) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableLinearIssue initializes the struct as if Set has been called.
func NewNullableLinearIssue(val *LinearIssue) *NullableLinearIssue {
	return &NullableLinearIssue{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableLinearIssue) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableLinearIssue) UnmarshalJSON(src []byte) error {
	v.isSet = true

	// this object is nullable so check if the payload is null or empty string
	if string(src) == "" || string(src) == "{}" {
		return nil
	}

	return datadog.Unmarshal(src, &v.value)
}
