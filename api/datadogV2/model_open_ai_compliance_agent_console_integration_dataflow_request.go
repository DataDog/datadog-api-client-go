// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OpenAIComplianceAgentConsoleIntegrationDataflowRequest ChatGPT conversation messages, shown in Agent Console. Requires the `chatgpt.enterprise.compliance_logs_platform.conversation_message.read` scope on the API key. Without it, this dataflow collects no data.
type OpenAIComplianceAgentConsoleIntegrationDataflowRequest struct {
	// Whether Datadog collects this data. Defaults to `false`. Set to `true` to start collection.
	Enabled bool `json:"enabled"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewOpenAIComplianceAgentConsoleIntegrationDataflowRequest instantiates a new OpenAIComplianceAgentConsoleIntegrationDataflowRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOpenAIComplianceAgentConsoleIntegrationDataflowRequest(enabled bool) *OpenAIComplianceAgentConsoleIntegrationDataflowRequest {
	this := OpenAIComplianceAgentConsoleIntegrationDataflowRequest{}
	this.Enabled = enabled
	return &this
}

// NewOpenAIComplianceAgentConsoleIntegrationDataflowRequestWithDefaults instantiates a new OpenAIComplianceAgentConsoleIntegrationDataflowRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOpenAIComplianceAgentConsoleIntegrationDataflowRequestWithDefaults() *OpenAIComplianceAgentConsoleIntegrationDataflowRequest {
	this := OpenAIComplianceAgentConsoleIntegrationDataflowRequest{}
	return &this
}

// GetEnabled returns the Enabled field value.
func (o *OpenAIComplianceAgentConsoleIntegrationDataflowRequest) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceAgentConsoleIntegrationDataflowRequest) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *OpenAIComplianceAgentConsoleIntegrationDataflowRequest) SetEnabled(v bool) {
	o.Enabled = v
}

// MarshalJSON serializes the struct using spec logic.
func (o OpenAIComplianceAgentConsoleIntegrationDataflowRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["enabled"] = o.Enabled
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OpenAIComplianceAgentConsoleIntegrationDataflowRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Enabled *bool `json:"enabled"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	o.Enabled = *all.Enabled

	return nil
}
