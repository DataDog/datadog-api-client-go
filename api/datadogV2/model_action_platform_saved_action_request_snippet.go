// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformSavedActionRequestSnippet Saved action configuration supplied on write. The integration is computed by the server.
type ActionPlatformSavedActionRequestSnippet struct {
	// Action inputs.
	ActionInputs []ActionPlatformSavedActionInput `json:"actionInputs,omitempty"`
	// Completion condition and retry strategy.
	CompletionGate map[string]interface{} `json:"completionGate,omitempty"`
	// Connection identifier.
	ConnectionId *string `json:"connectionId,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewActionPlatformSavedActionRequestSnippet instantiates a new ActionPlatformSavedActionRequestSnippet object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewActionPlatformSavedActionRequestSnippet() *ActionPlatformSavedActionRequestSnippet {
	this := ActionPlatformSavedActionRequestSnippet{}
	return &this
}

// NewActionPlatformSavedActionRequestSnippetWithDefaults instantiates a new ActionPlatformSavedActionRequestSnippet object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewActionPlatformSavedActionRequestSnippetWithDefaults() *ActionPlatformSavedActionRequestSnippet {
	this := ActionPlatformSavedActionRequestSnippet{}
	return &this
}

// GetActionInputs returns the ActionInputs field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionRequestSnippet) GetActionInputs() []ActionPlatformSavedActionInput {
	if o == nil || o.ActionInputs == nil {
		var ret []ActionPlatformSavedActionInput
		return ret
	}
	return o.ActionInputs
}

// GetActionInputsOk returns a tuple with the ActionInputs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionRequestSnippet) GetActionInputsOk() (*[]ActionPlatformSavedActionInput, bool) {
	if o == nil || o.ActionInputs == nil {
		return nil, false
	}
	return &o.ActionInputs, true
}

// HasActionInputs returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionRequestSnippet) HasActionInputs() bool {
	return o != nil && o.ActionInputs != nil
}

// SetActionInputs gets a reference to the given []ActionPlatformSavedActionInput and assigns it to the ActionInputs field.
func (o *ActionPlatformSavedActionRequestSnippet) SetActionInputs(v []ActionPlatformSavedActionInput) {
	o.ActionInputs = v
}

// GetCompletionGate returns the CompletionGate field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionRequestSnippet) GetCompletionGate() map[string]interface{} {
	if o == nil || o.CompletionGate == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.CompletionGate
}

// GetCompletionGateOk returns a tuple with the CompletionGate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionRequestSnippet) GetCompletionGateOk() (*map[string]interface{}, bool) {
	if o == nil || o.CompletionGate == nil {
		return nil, false
	}
	return &o.CompletionGate, true
}

// HasCompletionGate returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionRequestSnippet) HasCompletionGate() bool {
	return o != nil && o.CompletionGate != nil
}

// SetCompletionGate gets a reference to the given map[string]interface{} and assigns it to the CompletionGate field.
func (o *ActionPlatformSavedActionRequestSnippet) SetCompletionGate(v map[string]interface{}) {
	o.CompletionGate = v
}

// GetConnectionId returns the ConnectionId field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionRequestSnippet) GetConnectionId() string {
	if o == nil || o.ConnectionId == nil {
		var ret string
		return ret
	}
	return *o.ConnectionId
}

// GetConnectionIdOk returns a tuple with the ConnectionId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionRequestSnippet) GetConnectionIdOk() (*string, bool) {
	if o == nil || o.ConnectionId == nil {
		return nil, false
	}
	return o.ConnectionId, true
}

// HasConnectionId returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionRequestSnippet) HasConnectionId() bool {
	return o != nil && o.ConnectionId != nil
}

// SetConnectionId gets a reference to the given string and assigns it to the ConnectionId field.
func (o *ActionPlatformSavedActionRequestSnippet) SetConnectionId(v string) {
	o.ConnectionId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ActionPlatformSavedActionRequestSnippet) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ActionInputs != nil {
		toSerialize["actionInputs"] = o.ActionInputs
	}
	if o.CompletionGate != nil {
		toSerialize["completionGate"] = o.CompletionGate
	}
	if o.ConnectionId != nil {
		toSerialize["connectionId"] = o.ConnectionId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ActionPlatformSavedActionRequestSnippet) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ActionInputs   []ActionPlatformSavedActionInput `json:"actionInputs,omitempty"`
		CompletionGate map[string]interface{}           `json:"completionGate,omitempty"`
		ConnectionId   *string                          `json:"connectionId,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"actionInputs", "completionGate", "connectionId"})
	} else {
		return err
	}
	o.ActionInputs = all.ActionInputs
	o.CompletionGate = all.CompletionGate
	o.ConnectionId = all.ConnectionId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
