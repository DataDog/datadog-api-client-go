// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformSavedActionSnippet Reusable action configuration.
type ActionPlatformSavedActionSnippet struct {
	// Action inputs.
	ActionInputs []ActionPlatformSavedActionInput `json:"actionInputs,omitempty"`
	// Completion condition and retry strategy.
	CompletionGate map[string]interface{} `json:"completionGate,omitempty"`
	// Connection identifier.
	ConnectionId *string `json:"connectionId,omitempty"`
	// Integration enum value.
	ConnectionIntegration *int64 `json:"connectionIntegration,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewActionPlatformSavedActionSnippet instantiates a new ActionPlatformSavedActionSnippet object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewActionPlatformSavedActionSnippet() *ActionPlatformSavedActionSnippet {
	this := ActionPlatformSavedActionSnippet{}
	return &this
}

// NewActionPlatformSavedActionSnippetWithDefaults instantiates a new ActionPlatformSavedActionSnippet object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewActionPlatformSavedActionSnippetWithDefaults() *ActionPlatformSavedActionSnippet {
	this := ActionPlatformSavedActionSnippet{}
	return &this
}

// GetActionInputs returns the ActionInputs field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionSnippet) GetActionInputs() []ActionPlatformSavedActionInput {
	if o == nil || o.ActionInputs == nil {
		var ret []ActionPlatformSavedActionInput
		return ret
	}
	return o.ActionInputs
}

// GetActionInputsOk returns a tuple with the ActionInputs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionSnippet) GetActionInputsOk() (*[]ActionPlatformSavedActionInput, bool) {
	if o == nil || o.ActionInputs == nil {
		return nil, false
	}
	return &o.ActionInputs, true
}

// HasActionInputs returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionSnippet) HasActionInputs() bool {
	return o != nil && o.ActionInputs != nil
}

// SetActionInputs gets a reference to the given []ActionPlatformSavedActionInput and assigns it to the ActionInputs field.
func (o *ActionPlatformSavedActionSnippet) SetActionInputs(v []ActionPlatformSavedActionInput) {
	o.ActionInputs = v
}

// GetCompletionGate returns the CompletionGate field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionSnippet) GetCompletionGate() map[string]interface{} {
	if o == nil || o.CompletionGate == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.CompletionGate
}

// GetCompletionGateOk returns a tuple with the CompletionGate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionSnippet) GetCompletionGateOk() (*map[string]interface{}, bool) {
	if o == nil || o.CompletionGate == nil {
		return nil, false
	}
	return &o.CompletionGate, true
}

// HasCompletionGate returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionSnippet) HasCompletionGate() bool {
	return o != nil && o.CompletionGate != nil
}

// SetCompletionGate gets a reference to the given map[string]interface{} and assigns it to the CompletionGate field.
func (o *ActionPlatformSavedActionSnippet) SetCompletionGate(v map[string]interface{}) {
	o.CompletionGate = v
}

// GetConnectionId returns the ConnectionId field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionSnippet) GetConnectionId() string {
	if o == nil || o.ConnectionId == nil {
		var ret string
		return ret
	}
	return *o.ConnectionId
}

// GetConnectionIdOk returns a tuple with the ConnectionId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionSnippet) GetConnectionIdOk() (*string, bool) {
	if o == nil || o.ConnectionId == nil {
		return nil, false
	}
	return o.ConnectionId, true
}

// HasConnectionId returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionSnippet) HasConnectionId() bool {
	return o != nil && o.ConnectionId != nil
}

// SetConnectionId gets a reference to the given string and assigns it to the ConnectionId field.
func (o *ActionPlatformSavedActionSnippet) SetConnectionId(v string) {
	o.ConnectionId = &v
}

// GetConnectionIntegration returns the ConnectionIntegration field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionSnippet) GetConnectionIntegration() int64 {
	if o == nil || o.ConnectionIntegration == nil {
		var ret int64
		return ret
	}
	return *o.ConnectionIntegration
}

// GetConnectionIntegrationOk returns a tuple with the ConnectionIntegration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionSnippet) GetConnectionIntegrationOk() (*int64, bool) {
	if o == nil || o.ConnectionIntegration == nil {
		return nil, false
	}
	return o.ConnectionIntegration, true
}

// HasConnectionIntegration returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionSnippet) HasConnectionIntegration() bool {
	return o != nil && o.ConnectionIntegration != nil
}

// SetConnectionIntegration gets a reference to the given int64 and assigns it to the ConnectionIntegration field.
func (o *ActionPlatformSavedActionSnippet) SetConnectionIntegration(v int64) {
	o.ConnectionIntegration = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ActionPlatformSavedActionSnippet) MarshalJSON() ([]byte, error) {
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
	if o.ConnectionIntegration != nil {
		toSerialize["connectionIntegration"] = o.ConnectionIntegration
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ActionPlatformSavedActionSnippet) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ActionInputs          []ActionPlatformSavedActionInput `json:"actionInputs,omitempty"`
		CompletionGate        map[string]interface{}           `json:"completionGate,omitempty"`
		ConnectionId          *string                          `json:"connectionId,omitempty"`
		ConnectionIntegration *int64                           `json:"connectionIntegration,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"actionInputs", "completionGate", "connectionId", "connectionIntegration"})
	} else {
		return err
	}
	o.ActionInputs = all.ActionInputs
	o.CompletionGate = all.CompletionGate
	o.ConnectionId = all.ConnectionId
	o.ConnectionIntegration = all.ConnectionIntegration

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
