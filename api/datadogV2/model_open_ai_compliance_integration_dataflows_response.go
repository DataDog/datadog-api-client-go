// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OpenAIComplianceIntegrationDataflowsResponse Data Datadog collects from OpenAI Compliance, keyed by dataflow ID.
type OpenAIComplianceIntegrationDataflowsResponse struct {
	// ChatGPT conversation messages, shown in Agent Console. Requires the `chatgpt.enterprise.compliance_logs_platform.conversation_message.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceAgentConsole *OpenAIComplianceAgentConsoleIntegrationDataflowResponse `json:"openai-compliance-agent-console,omitempty"`
	// Connector linking and unlinking activity, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Logs appear only when the corresponding activity occurs in the workspace. Requires the `chatgpt.enterprise.compliance_logs_platform.app_auth_log.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceAppAuthLogs *OpenAIComplianceAppAuthLogsIntegrationDataflowResponse `json:"openai-compliance-app-auth-logs,omitempty"`
	// Requests and responses for apps used in ChatGPT, such as MCP connectors, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Logs appear only when the corresponding activity occurs in the workspace. Requires the `chatgpt.enterprise.compliance_logs_platform.app_log.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceAppLogs *OpenAIComplianceAppLogsIntegrationDataflowResponse `json:"openai-compliance-app-logs,omitempty"`
	// Workspace administration and configuration activity, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Requires the `chatgpt.enterprise.compliance_logs_platform.audit_log.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceAuditLogs *OpenAIComplianceAuditLogsIntegrationDataflowResponse `json:"openai-compliance-audit-logs,omitempty"`
	// User sign-in and authentication activity, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Requires the `chatgpt.enterprise.compliance_logs_platform.auth_log.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceAuthLogs *OpenAIComplianceAuthLogsIntegrationDataflowResponse `json:"openai-compliance-auth-logs,omitempty"`
	// Codex activity, including prompts, model responses, and tool and MCP calls, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Logs appear only when the corresponding activity occurs in the workspace. Requires the `chatgpt.enterprise.compliance_logs_platform.codex_log.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceCodexLogs *OpenAIComplianceCodexLogsIntegrationDataflowResponse `json:"openai-compliance-codex-logs,omitempty"`
	// Findings from Codex code scanning, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Produces data only for workspaces that run Codex code scanning. Requires the `chatgpt.enterprise.compliance_logs_platform.codex_security_log.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceCodexSecurityLogs *OpenAIComplianceCodexSecurityLogsIntegrationDataflowResponse `json:"openai-compliance-codex-security-logs,omitempty"`
	// User and assistant messages in ChatGPT conversations, including message content, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Requires the `chatgpt.enterprise.compliance_logs_platform.conversation_message.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceConversationMessages *OpenAIComplianceConversationMessagesIntegrationDataflowResponse `json:"openai-compliance-conversation-messages,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewOpenAIComplianceIntegrationDataflowsResponse instantiates a new OpenAIComplianceIntegrationDataflowsResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOpenAIComplianceIntegrationDataflowsResponse() *OpenAIComplianceIntegrationDataflowsResponse {
	this := OpenAIComplianceIntegrationDataflowsResponse{}
	return &this
}

// NewOpenAIComplianceIntegrationDataflowsResponseWithDefaults instantiates a new OpenAIComplianceIntegrationDataflowsResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOpenAIComplianceIntegrationDataflowsResponseWithDefaults() *OpenAIComplianceIntegrationDataflowsResponse {
	this := OpenAIComplianceIntegrationDataflowsResponse{}
	return &this
}

// GetOpenaiComplianceAgentConsole returns the OpenaiComplianceAgentConsole field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceAgentConsole() OpenAIComplianceAgentConsoleIntegrationDataflowResponse {
	if o == nil || o.OpenaiComplianceAgentConsole == nil {
		var ret OpenAIComplianceAgentConsoleIntegrationDataflowResponse
		return ret
	}
	return *o.OpenaiComplianceAgentConsole
}

// GetOpenaiComplianceAgentConsoleOk returns a tuple with the OpenaiComplianceAgentConsole field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceAgentConsoleOk() (*OpenAIComplianceAgentConsoleIntegrationDataflowResponse, bool) {
	if o == nil || o.OpenaiComplianceAgentConsole == nil {
		return nil, false
	}
	return o.OpenaiComplianceAgentConsole, true
}

// HasOpenaiComplianceAgentConsole returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) HasOpenaiComplianceAgentConsole() bool {
	return o != nil && o.OpenaiComplianceAgentConsole != nil
}

// SetOpenaiComplianceAgentConsole gets a reference to the given OpenAIComplianceAgentConsoleIntegrationDataflowResponse and assigns it to the OpenaiComplianceAgentConsole field.
func (o *OpenAIComplianceIntegrationDataflowsResponse) SetOpenaiComplianceAgentConsole(v OpenAIComplianceAgentConsoleIntegrationDataflowResponse) {
	o.OpenaiComplianceAgentConsole = &v
}

// GetOpenaiComplianceAppAuthLogs returns the OpenaiComplianceAppAuthLogs field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceAppAuthLogs() OpenAIComplianceAppAuthLogsIntegrationDataflowResponse {
	if o == nil || o.OpenaiComplianceAppAuthLogs == nil {
		var ret OpenAIComplianceAppAuthLogsIntegrationDataflowResponse
		return ret
	}
	return *o.OpenaiComplianceAppAuthLogs
}

// GetOpenaiComplianceAppAuthLogsOk returns a tuple with the OpenaiComplianceAppAuthLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceAppAuthLogsOk() (*OpenAIComplianceAppAuthLogsIntegrationDataflowResponse, bool) {
	if o == nil || o.OpenaiComplianceAppAuthLogs == nil {
		return nil, false
	}
	return o.OpenaiComplianceAppAuthLogs, true
}

// HasOpenaiComplianceAppAuthLogs returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) HasOpenaiComplianceAppAuthLogs() bool {
	return o != nil && o.OpenaiComplianceAppAuthLogs != nil
}

// SetOpenaiComplianceAppAuthLogs gets a reference to the given OpenAIComplianceAppAuthLogsIntegrationDataflowResponse and assigns it to the OpenaiComplianceAppAuthLogs field.
func (o *OpenAIComplianceIntegrationDataflowsResponse) SetOpenaiComplianceAppAuthLogs(v OpenAIComplianceAppAuthLogsIntegrationDataflowResponse) {
	o.OpenaiComplianceAppAuthLogs = &v
}

// GetOpenaiComplianceAppLogs returns the OpenaiComplianceAppLogs field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceAppLogs() OpenAIComplianceAppLogsIntegrationDataflowResponse {
	if o == nil || o.OpenaiComplianceAppLogs == nil {
		var ret OpenAIComplianceAppLogsIntegrationDataflowResponse
		return ret
	}
	return *o.OpenaiComplianceAppLogs
}

// GetOpenaiComplianceAppLogsOk returns a tuple with the OpenaiComplianceAppLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceAppLogsOk() (*OpenAIComplianceAppLogsIntegrationDataflowResponse, bool) {
	if o == nil || o.OpenaiComplianceAppLogs == nil {
		return nil, false
	}
	return o.OpenaiComplianceAppLogs, true
}

// HasOpenaiComplianceAppLogs returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) HasOpenaiComplianceAppLogs() bool {
	return o != nil && o.OpenaiComplianceAppLogs != nil
}

// SetOpenaiComplianceAppLogs gets a reference to the given OpenAIComplianceAppLogsIntegrationDataflowResponse and assigns it to the OpenaiComplianceAppLogs field.
func (o *OpenAIComplianceIntegrationDataflowsResponse) SetOpenaiComplianceAppLogs(v OpenAIComplianceAppLogsIntegrationDataflowResponse) {
	o.OpenaiComplianceAppLogs = &v
}

// GetOpenaiComplianceAuditLogs returns the OpenaiComplianceAuditLogs field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceAuditLogs() OpenAIComplianceAuditLogsIntegrationDataflowResponse {
	if o == nil || o.OpenaiComplianceAuditLogs == nil {
		var ret OpenAIComplianceAuditLogsIntegrationDataflowResponse
		return ret
	}
	return *o.OpenaiComplianceAuditLogs
}

// GetOpenaiComplianceAuditLogsOk returns a tuple with the OpenaiComplianceAuditLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceAuditLogsOk() (*OpenAIComplianceAuditLogsIntegrationDataflowResponse, bool) {
	if o == nil || o.OpenaiComplianceAuditLogs == nil {
		return nil, false
	}
	return o.OpenaiComplianceAuditLogs, true
}

// HasOpenaiComplianceAuditLogs returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) HasOpenaiComplianceAuditLogs() bool {
	return o != nil && o.OpenaiComplianceAuditLogs != nil
}

// SetOpenaiComplianceAuditLogs gets a reference to the given OpenAIComplianceAuditLogsIntegrationDataflowResponse and assigns it to the OpenaiComplianceAuditLogs field.
func (o *OpenAIComplianceIntegrationDataflowsResponse) SetOpenaiComplianceAuditLogs(v OpenAIComplianceAuditLogsIntegrationDataflowResponse) {
	o.OpenaiComplianceAuditLogs = &v
}

// GetOpenaiComplianceAuthLogs returns the OpenaiComplianceAuthLogs field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceAuthLogs() OpenAIComplianceAuthLogsIntegrationDataflowResponse {
	if o == nil || o.OpenaiComplianceAuthLogs == nil {
		var ret OpenAIComplianceAuthLogsIntegrationDataflowResponse
		return ret
	}
	return *o.OpenaiComplianceAuthLogs
}

// GetOpenaiComplianceAuthLogsOk returns a tuple with the OpenaiComplianceAuthLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceAuthLogsOk() (*OpenAIComplianceAuthLogsIntegrationDataflowResponse, bool) {
	if o == nil || o.OpenaiComplianceAuthLogs == nil {
		return nil, false
	}
	return o.OpenaiComplianceAuthLogs, true
}

// HasOpenaiComplianceAuthLogs returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) HasOpenaiComplianceAuthLogs() bool {
	return o != nil && o.OpenaiComplianceAuthLogs != nil
}

// SetOpenaiComplianceAuthLogs gets a reference to the given OpenAIComplianceAuthLogsIntegrationDataflowResponse and assigns it to the OpenaiComplianceAuthLogs field.
func (o *OpenAIComplianceIntegrationDataflowsResponse) SetOpenaiComplianceAuthLogs(v OpenAIComplianceAuthLogsIntegrationDataflowResponse) {
	o.OpenaiComplianceAuthLogs = &v
}

// GetOpenaiComplianceCodexLogs returns the OpenaiComplianceCodexLogs field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceCodexLogs() OpenAIComplianceCodexLogsIntegrationDataflowResponse {
	if o == nil || o.OpenaiComplianceCodexLogs == nil {
		var ret OpenAIComplianceCodexLogsIntegrationDataflowResponse
		return ret
	}
	return *o.OpenaiComplianceCodexLogs
}

// GetOpenaiComplianceCodexLogsOk returns a tuple with the OpenaiComplianceCodexLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceCodexLogsOk() (*OpenAIComplianceCodexLogsIntegrationDataflowResponse, bool) {
	if o == nil || o.OpenaiComplianceCodexLogs == nil {
		return nil, false
	}
	return o.OpenaiComplianceCodexLogs, true
}

// HasOpenaiComplianceCodexLogs returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) HasOpenaiComplianceCodexLogs() bool {
	return o != nil && o.OpenaiComplianceCodexLogs != nil
}

// SetOpenaiComplianceCodexLogs gets a reference to the given OpenAIComplianceCodexLogsIntegrationDataflowResponse and assigns it to the OpenaiComplianceCodexLogs field.
func (o *OpenAIComplianceIntegrationDataflowsResponse) SetOpenaiComplianceCodexLogs(v OpenAIComplianceCodexLogsIntegrationDataflowResponse) {
	o.OpenaiComplianceCodexLogs = &v
}

// GetOpenaiComplianceCodexSecurityLogs returns the OpenaiComplianceCodexSecurityLogs field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceCodexSecurityLogs() OpenAIComplianceCodexSecurityLogsIntegrationDataflowResponse {
	if o == nil || o.OpenaiComplianceCodexSecurityLogs == nil {
		var ret OpenAIComplianceCodexSecurityLogsIntegrationDataflowResponse
		return ret
	}
	return *o.OpenaiComplianceCodexSecurityLogs
}

// GetOpenaiComplianceCodexSecurityLogsOk returns a tuple with the OpenaiComplianceCodexSecurityLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceCodexSecurityLogsOk() (*OpenAIComplianceCodexSecurityLogsIntegrationDataflowResponse, bool) {
	if o == nil || o.OpenaiComplianceCodexSecurityLogs == nil {
		return nil, false
	}
	return o.OpenaiComplianceCodexSecurityLogs, true
}

// HasOpenaiComplianceCodexSecurityLogs returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) HasOpenaiComplianceCodexSecurityLogs() bool {
	return o != nil && o.OpenaiComplianceCodexSecurityLogs != nil
}

// SetOpenaiComplianceCodexSecurityLogs gets a reference to the given OpenAIComplianceCodexSecurityLogsIntegrationDataflowResponse and assigns it to the OpenaiComplianceCodexSecurityLogs field.
func (o *OpenAIComplianceIntegrationDataflowsResponse) SetOpenaiComplianceCodexSecurityLogs(v OpenAIComplianceCodexSecurityLogsIntegrationDataflowResponse) {
	o.OpenaiComplianceCodexSecurityLogs = &v
}

// GetOpenaiComplianceConversationMessages returns the OpenaiComplianceConversationMessages field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceConversationMessages() OpenAIComplianceConversationMessagesIntegrationDataflowResponse {
	if o == nil || o.OpenaiComplianceConversationMessages == nil {
		var ret OpenAIComplianceConversationMessagesIntegrationDataflowResponse
		return ret
	}
	return *o.OpenaiComplianceConversationMessages
}

// GetOpenaiComplianceConversationMessagesOk returns a tuple with the OpenaiComplianceConversationMessages field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) GetOpenaiComplianceConversationMessagesOk() (*OpenAIComplianceConversationMessagesIntegrationDataflowResponse, bool) {
	if o == nil || o.OpenaiComplianceConversationMessages == nil {
		return nil, false
	}
	return o.OpenaiComplianceConversationMessages, true
}

// HasOpenaiComplianceConversationMessages returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsResponse) HasOpenaiComplianceConversationMessages() bool {
	return o != nil && o.OpenaiComplianceConversationMessages != nil
}

// SetOpenaiComplianceConversationMessages gets a reference to the given OpenAIComplianceConversationMessagesIntegrationDataflowResponse and assigns it to the OpenaiComplianceConversationMessages field.
func (o *OpenAIComplianceIntegrationDataflowsResponse) SetOpenaiComplianceConversationMessages(v OpenAIComplianceConversationMessagesIntegrationDataflowResponse) {
	o.OpenaiComplianceConversationMessages = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o OpenAIComplianceIntegrationDataflowsResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.OpenaiComplianceAgentConsole != nil {
		toSerialize["openai-compliance-agent-console"] = o.OpenaiComplianceAgentConsole
	}
	if o.OpenaiComplianceAppAuthLogs != nil {
		toSerialize["openai-compliance-app-auth-logs"] = o.OpenaiComplianceAppAuthLogs
	}
	if o.OpenaiComplianceAppLogs != nil {
		toSerialize["openai-compliance-app-logs"] = o.OpenaiComplianceAppLogs
	}
	if o.OpenaiComplianceAuditLogs != nil {
		toSerialize["openai-compliance-audit-logs"] = o.OpenaiComplianceAuditLogs
	}
	if o.OpenaiComplianceAuthLogs != nil {
		toSerialize["openai-compliance-auth-logs"] = o.OpenaiComplianceAuthLogs
	}
	if o.OpenaiComplianceCodexLogs != nil {
		toSerialize["openai-compliance-codex-logs"] = o.OpenaiComplianceCodexLogs
	}
	if o.OpenaiComplianceCodexSecurityLogs != nil {
		toSerialize["openai-compliance-codex-security-logs"] = o.OpenaiComplianceCodexSecurityLogs
	}
	if o.OpenaiComplianceConversationMessages != nil {
		toSerialize["openai-compliance-conversation-messages"] = o.OpenaiComplianceConversationMessages
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OpenAIComplianceIntegrationDataflowsResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		OpenaiComplianceAgentConsole         *OpenAIComplianceAgentConsoleIntegrationDataflowResponse         `json:"openai-compliance-agent-console,omitempty"`
		OpenaiComplianceAppAuthLogs          *OpenAIComplianceAppAuthLogsIntegrationDataflowResponse          `json:"openai-compliance-app-auth-logs,omitempty"`
		OpenaiComplianceAppLogs              *OpenAIComplianceAppLogsIntegrationDataflowResponse              `json:"openai-compliance-app-logs,omitempty"`
		OpenaiComplianceAuditLogs            *OpenAIComplianceAuditLogsIntegrationDataflowResponse            `json:"openai-compliance-audit-logs,omitempty"`
		OpenaiComplianceAuthLogs             *OpenAIComplianceAuthLogsIntegrationDataflowResponse             `json:"openai-compliance-auth-logs,omitempty"`
		OpenaiComplianceCodexLogs            *OpenAIComplianceCodexLogsIntegrationDataflowResponse            `json:"openai-compliance-codex-logs,omitempty"`
		OpenaiComplianceCodexSecurityLogs    *OpenAIComplianceCodexSecurityLogsIntegrationDataflowResponse    `json:"openai-compliance-codex-security-logs,omitempty"`
		OpenaiComplianceConversationMessages *OpenAIComplianceConversationMessagesIntegrationDataflowResponse `json:"openai-compliance-conversation-messages,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"openai-compliance-agent-console", "openai-compliance-app-auth-logs", "openai-compliance-app-logs", "openai-compliance-audit-logs", "openai-compliance-auth-logs", "openai-compliance-codex-logs", "openai-compliance-codex-security-logs", "openai-compliance-conversation-messages"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.OpenaiComplianceAgentConsole != nil && all.OpenaiComplianceAgentConsole.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.OpenaiComplianceAgentConsole = all.OpenaiComplianceAgentConsole
	if all.OpenaiComplianceAppAuthLogs != nil && all.OpenaiComplianceAppAuthLogs.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.OpenaiComplianceAppAuthLogs = all.OpenaiComplianceAppAuthLogs
	if all.OpenaiComplianceAppLogs != nil && all.OpenaiComplianceAppLogs.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.OpenaiComplianceAppLogs = all.OpenaiComplianceAppLogs
	if all.OpenaiComplianceAuditLogs != nil && all.OpenaiComplianceAuditLogs.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.OpenaiComplianceAuditLogs = all.OpenaiComplianceAuditLogs
	if all.OpenaiComplianceAuthLogs != nil && all.OpenaiComplianceAuthLogs.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.OpenaiComplianceAuthLogs = all.OpenaiComplianceAuthLogs
	if all.OpenaiComplianceCodexLogs != nil && all.OpenaiComplianceCodexLogs.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.OpenaiComplianceCodexLogs = all.OpenaiComplianceCodexLogs
	if all.OpenaiComplianceCodexSecurityLogs != nil && all.OpenaiComplianceCodexSecurityLogs.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.OpenaiComplianceCodexSecurityLogs = all.OpenaiComplianceCodexSecurityLogs
	if all.OpenaiComplianceConversationMessages != nil && all.OpenaiComplianceConversationMessages.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.OpenaiComplianceConversationMessages = all.OpenaiComplianceConversationMessages

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
