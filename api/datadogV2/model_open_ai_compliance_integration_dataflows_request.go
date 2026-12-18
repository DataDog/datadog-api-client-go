// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OpenAIComplianceIntegrationDataflowsRequest Data Datadog collects from OpenAI Compliance, keyed by dataflow ID. Each dataflow turns on a distinct type of collection. Set `enabled` to start or stop a dataflow. Every dataflow defaults to `false` when the account is created. On update, omitted fields keep their current values. Every dataflow requires a ChatGPT Enterprise or Edu workspace. If the workspace's Compliance API IP allowlist has entries, it must include the Datadog Webhooks IP ranges. If you enable a dataflow without these, Datadog stores the setting but collects no data. Logs older than 18 hours are not imported.
type OpenAIComplianceIntegrationDataflowsRequest struct {
	// ChatGPT conversation messages, shown in Agent Console. Requires the `chatgpt.enterprise.compliance_logs_platform.conversation_message.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceAgentConsole *OpenAIComplianceAgentConsoleIntegrationDataflowRequest `json:"openai-compliance-agent-console,omitempty"`
	// Connector linking and unlinking activity, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Logs appear only when the corresponding activity occurs in the workspace. Requires the `chatgpt.enterprise.compliance_logs_platform.app_auth_log.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceAppAuthLogs *OpenAIComplianceAppAuthLogsIntegrationDataflowRequest `json:"openai-compliance-app-auth-logs,omitempty"`
	// Requests and responses for apps used in ChatGPT, such as MCP connectors, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Logs appear only when the corresponding activity occurs in the workspace. Requires the `chatgpt.enterprise.compliance_logs_platform.app_log.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceAppLogs *OpenAIComplianceAppLogsIntegrationDataflowRequest `json:"openai-compliance-app-logs,omitempty"`
	// Workspace administration and configuration activity, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Requires the `chatgpt.enterprise.compliance_logs_platform.audit_log.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceAuditLogs *OpenAIComplianceAuditLogsIntegrationDataflowRequest `json:"openai-compliance-audit-logs,omitempty"`
	// User sign-in and authentication activity, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Requires the `chatgpt.enterprise.compliance_logs_platform.auth_log.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceAuthLogs *OpenAIComplianceAuthLogsIntegrationDataflowRequest `json:"openai-compliance-auth-logs,omitempty"`
	// Codex activity, including prompts, model responses, and tool and MCP calls, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Logs appear only when the corresponding activity occurs in the workspace. Requires the `chatgpt.enterprise.compliance_logs_platform.codex_log.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceCodexLogs *OpenAIComplianceCodexLogsIntegrationDataflowRequest `json:"openai-compliance-codex-logs,omitempty"`
	// Findings from Codex code scanning, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Produces data only for workspaces that run Codex code scanning. Requires the `chatgpt.enterprise.compliance_logs_platform.codex_security_log.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceCodexSecurityLogs *OpenAIComplianceCodexSecurityLogsIntegrationDataflowRequest `json:"openai-compliance-codex-security-logs,omitempty"`
	// User and assistant messages in ChatGPT conversations, including message content, collected into [Log Management](https://docs.datadoghq.com/logs/) with the source `openai-compliance`. Requires the `chatgpt.enterprise.compliance_logs_platform.conversation_message.read` scope on the API key. Without it, this dataflow collects no data.
	OpenaiComplianceConversationMessages *OpenAIComplianceConversationMessagesIntegrationDataflowRequest `json:"openai-compliance-conversation-messages,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewOpenAIComplianceIntegrationDataflowsRequest instantiates a new OpenAIComplianceIntegrationDataflowsRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOpenAIComplianceIntegrationDataflowsRequest() *OpenAIComplianceIntegrationDataflowsRequest {
	this := OpenAIComplianceIntegrationDataflowsRequest{}
	return &this
}

// NewOpenAIComplianceIntegrationDataflowsRequestWithDefaults instantiates a new OpenAIComplianceIntegrationDataflowsRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOpenAIComplianceIntegrationDataflowsRequestWithDefaults() *OpenAIComplianceIntegrationDataflowsRequest {
	this := OpenAIComplianceIntegrationDataflowsRequest{}
	return &this
}

// GetOpenaiComplianceAgentConsole returns the OpenaiComplianceAgentConsole field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceAgentConsole() OpenAIComplianceAgentConsoleIntegrationDataflowRequest {
	if o == nil || o.OpenaiComplianceAgentConsole == nil {
		var ret OpenAIComplianceAgentConsoleIntegrationDataflowRequest
		return ret
	}
	return *o.OpenaiComplianceAgentConsole
}

// GetOpenaiComplianceAgentConsoleOk returns a tuple with the OpenaiComplianceAgentConsole field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceAgentConsoleOk() (*OpenAIComplianceAgentConsoleIntegrationDataflowRequest, bool) {
	if o == nil || o.OpenaiComplianceAgentConsole == nil {
		return nil, false
	}
	return o.OpenaiComplianceAgentConsole, true
}

// HasOpenaiComplianceAgentConsole returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) HasOpenaiComplianceAgentConsole() bool {
	return o != nil && o.OpenaiComplianceAgentConsole != nil
}

// SetOpenaiComplianceAgentConsole gets a reference to the given OpenAIComplianceAgentConsoleIntegrationDataflowRequest and assigns it to the OpenaiComplianceAgentConsole field.
func (o *OpenAIComplianceIntegrationDataflowsRequest) SetOpenaiComplianceAgentConsole(v OpenAIComplianceAgentConsoleIntegrationDataflowRequest) {
	o.OpenaiComplianceAgentConsole = &v
}

// GetOpenaiComplianceAppAuthLogs returns the OpenaiComplianceAppAuthLogs field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceAppAuthLogs() OpenAIComplianceAppAuthLogsIntegrationDataflowRequest {
	if o == nil || o.OpenaiComplianceAppAuthLogs == nil {
		var ret OpenAIComplianceAppAuthLogsIntegrationDataflowRequest
		return ret
	}
	return *o.OpenaiComplianceAppAuthLogs
}

// GetOpenaiComplianceAppAuthLogsOk returns a tuple with the OpenaiComplianceAppAuthLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceAppAuthLogsOk() (*OpenAIComplianceAppAuthLogsIntegrationDataflowRequest, bool) {
	if o == nil || o.OpenaiComplianceAppAuthLogs == nil {
		return nil, false
	}
	return o.OpenaiComplianceAppAuthLogs, true
}

// HasOpenaiComplianceAppAuthLogs returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) HasOpenaiComplianceAppAuthLogs() bool {
	return o != nil && o.OpenaiComplianceAppAuthLogs != nil
}

// SetOpenaiComplianceAppAuthLogs gets a reference to the given OpenAIComplianceAppAuthLogsIntegrationDataflowRequest and assigns it to the OpenaiComplianceAppAuthLogs field.
func (o *OpenAIComplianceIntegrationDataflowsRequest) SetOpenaiComplianceAppAuthLogs(v OpenAIComplianceAppAuthLogsIntegrationDataflowRequest) {
	o.OpenaiComplianceAppAuthLogs = &v
}

// GetOpenaiComplianceAppLogs returns the OpenaiComplianceAppLogs field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceAppLogs() OpenAIComplianceAppLogsIntegrationDataflowRequest {
	if o == nil || o.OpenaiComplianceAppLogs == nil {
		var ret OpenAIComplianceAppLogsIntegrationDataflowRequest
		return ret
	}
	return *o.OpenaiComplianceAppLogs
}

// GetOpenaiComplianceAppLogsOk returns a tuple with the OpenaiComplianceAppLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceAppLogsOk() (*OpenAIComplianceAppLogsIntegrationDataflowRequest, bool) {
	if o == nil || o.OpenaiComplianceAppLogs == nil {
		return nil, false
	}
	return o.OpenaiComplianceAppLogs, true
}

// HasOpenaiComplianceAppLogs returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) HasOpenaiComplianceAppLogs() bool {
	return o != nil && o.OpenaiComplianceAppLogs != nil
}

// SetOpenaiComplianceAppLogs gets a reference to the given OpenAIComplianceAppLogsIntegrationDataflowRequest and assigns it to the OpenaiComplianceAppLogs field.
func (o *OpenAIComplianceIntegrationDataflowsRequest) SetOpenaiComplianceAppLogs(v OpenAIComplianceAppLogsIntegrationDataflowRequest) {
	o.OpenaiComplianceAppLogs = &v
}

// GetOpenaiComplianceAuditLogs returns the OpenaiComplianceAuditLogs field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceAuditLogs() OpenAIComplianceAuditLogsIntegrationDataflowRequest {
	if o == nil || o.OpenaiComplianceAuditLogs == nil {
		var ret OpenAIComplianceAuditLogsIntegrationDataflowRequest
		return ret
	}
	return *o.OpenaiComplianceAuditLogs
}

// GetOpenaiComplianceAuditLogsOk returns a tuple with the OpenaiComplianceAuditLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceAuditLogsOk() (*OpenAIComplianceAuditLogsIntegrationDataflowRequest, bool) {
	if o == nil || o.OpenaiComplianceAuditLogs == nil {
		return nil, false
	}
	return o.OpenaiComplianceAuditLogs, true
}

// HasOpenaiComplianceAuditLogs returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) HasOpenaiComplianceAuditLogs() bool {
	return o != nil && o.OpenaiComplianceAuditLogs != nil
}

// SetOpenaiComplianceAuditLogs gets a reference to the given OpenAIComplianceAuditLogsIntegrationDataflowRequest and assigns it to the OpenaiComplianceAuditLogs field.
func (o *OpenAIComplianceIntegrationDataflowsRequest) SetOpenaiComplianceAuditLogs(v OpenAIComplianceAuditLogsIntegrationDataflowRequest) {
	o.OpenaiComplianceAuditLogs = &v
}

// GetOpenaiComplianceAuthLogs returns the OpenaiComplianceAuthLogs field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceAuthLogs() OpenAIComplianceAuthLogsIntegrationDataflowRequest {
	if o == nil || o.OpenaiComplianceAuthLogs == nil {
		var ret OpenAIComplianceAuthLogsIntegrationDataflowRequest
		return ret
	}
	return *o.OpenaiComplianceAuthLogs
}

// GetOpenaiComplianceAuthLogsOk returns a tuple with the OpenaiComplianceAuthLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceAuthLogsOk() (*OpenAIComplianceAuthLogsIntegrationDataflowRequest, bool) {
	if o == nil || o.OpenaiComplianceAuthLogs == nil {
		return nil, false
	}
	return o.OpenaiComplianceAuthLogs, true
}

// HasOpenaiComplianceAuthLogs returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) HasOpenaiComplianceAuthLogs() bool {
	return o != nil && o.OpenaiComplianceAuthLogs != nil
}

// SetOpenaiComplianceAuthLogs gets a reference to the given OpenAIComplianceAuthLogsIntegrationDataflowRequest and assigns it to the OpenaiComplianceAuthLogs field.
func (o *OpenAIComplianceIntegrationDataflowsRequest) SetOpenaiComplianceAuthLogs(v OpenAIComplianceAuthLogsIntegrationDataflowRequest) {
	o.OpenaiComplianceAuthLogs = &v
}

// GetOpenaiComplianceCodexLogs returns the OpenaiComplianceCodexLogs field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceCodexLogs() OpenAIComplianceCodexLogsIntegrationDataflowRequest {
	if o == nil || o.OpenaiComplianceCodexLogs == nil {
		var ret OpenAIComplianceCodexLogsIntegrationDataflowRequest
		return ret
	}
	return *o.OpenaiComplianceCodexLogs
}

// GetOpenaiComplianceCodexLogsOk returns a tuple with the OpenaiComplianceCodexLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceCodexLogsOk() (*OpenAIComplianceCodexLogsIntegrationDataflowRequest, bool) {
	if o == nil || o.OpenaiComplianceCodexLogs == nil {
		return nil, false
	}
	return o.OpenaiComplianceCodexLogs, true
}

// HasOpenaiComplianceCodexLogs returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) HasOpenaiComplianceCodexLogs() bool {
	return o != nil && o.OpenaiComplianceCodexLogs != nil
}

// SetOpenaiComplianceCodexLogs gets a reference to the given OpenAIComplianceCodexLogsIntegrationDataflowRequest and assigns it to the OpenaiComplianceCodexLogs field.
func (o *OpenAIComplianceIntegrationDataflowsRequest) SetOpenaiComplianceCodexLogs(v OpenAIComplianceCodexLogsIntegrationDataflowRequest) {
	o.OpenaiComplianceCodexLogs = &v
}

// GetOpenaiComplianceCodexSecurityLogs returns the OpenaiComplianceCodexSecurityLogs field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceCodexSecurityLogs() OpenAIComplianceCodexSecurityLogsIntegrationDataflowRequest {
	if o == nil || o.OpenaiComplianceCodexSecurityLogs == nil {
		var ret OpenAIComplianceCodexSecurityLogsIntegrationDataflowRequest
		return ret
	}
	return *o.OpenaiComplianceCodexSecurityLogs
}

// GetOpenaiComplianceCodexSecurityLogsOk returns a tuple with the OpenaiComplianceCodexSecurityLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceCodexSecurityLogsOk() (*OpenAIComplianceCodexSecurityLogsIntegrationDataflowRequest, bool) {
	if o == nil || o.OpenaiComplianceCodexSecurityLogs == nil {
		return nil, false
	}
	return o.OpenaiComplianceCodexSecurityLogs, true
}

// HasOpenaiComplianceCodexSecurityLogs returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) HasOpenaiComplianceCodexSecurityLogs() bool {
	return o != nil && o.OpenaiComplianceCodexSecurityLogs != nil
}

// SetOpenaiComplianceCodexSecurityLogs gets a reference to the given OpenAIComplianceCodexSecurityLogsIntegrationDataflowRequest and assigns it to the OpenaiComplianceCodexSecurityLogs field.
func (o *OpenAIComplianceIntegrationDataflowsRequest) SetOpenaiComplianceCodexSecurityLogs(v OpenAIComplianceCodexSecurityLogsIntegrationDataflowRequest) {
	o.OpenaiComplianceCodexSecurityLogs = &v
}

// GetOpenaiComplianceConversationMessages returns the OpenaiComplianceConversationMessages field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceConversationMessages() OpenAIComplianceConversationMessagesIntegrationDataflowRequest {
	if o == nil || o.OpenaiComplianceConversationMessages == nil {
		var ret OpenAIComplianceConversationMessagesIntegrationDataflowRequest
		return ret
	}
	return *o.OpenaiComplianceConversationMessages
}

// GetOpenaiComplianceConversationMessagesOk returns a tuple with the OpenaiComplianceConversationMessages field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) GetOpenaiComplianceConversationMessagesOk() (*OpenAIComplianceConversationMessagesIntegrationDataflowRequest, bool) {
	if o == nil || o.OpenaiComplianceConversationMessages == nil {
		return nil, false
	}
	return o.OpenaiComplianceConversationMessages, true
}

// HasOpenaiComplianceConversationMessages returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationDataflowsRequest) HasOpenaiComplianceConversationMessages() bool {
	return o != nil && o.OpenaiComplianceConversationMessages != nil
}

// SetOpenaiComplianceConversationMessages gets a reference to the given OpenAIComplianceConversationMessagesIntegrationDataflowRequest and assigns it to the OpenaiComplianceConversationMessages field.
func (o *OpenAIComplianceIntegrationDataflowsRequest) SetOpenaiComplianceConversationMessages(v OpenAIComplianceConversationMessagesIntegrationDataflowRequest) {
	o.OpenaiComplianceConversationMessages = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o OpenAIComplianceIntegrationDataflowsRequest) MarshalJSON() ([]byte, error) {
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
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OpenAIComplianceIntegrationDataflowsRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		OpenaiComplianceAgentConsole         *OpenAIComplianceAgentConsoleIntegrationDataflowRequest         `json:"openai-compliance-agent-console,omitempty"`
		OpenaiComplianceAppAuthLogs          *OpenAIComplianceAppAuthLogsIntegrationDataflowRequest          `json:"openai-compliance-app-auth-logs,omitempty"`
		OpenaiComplianceAppLogs              *OpenAIComplianceAppLogsIntegrationDataflowRequest              `json:"openai-compliance-app-logs,omitempty"`
		OpenaiComplianceAuditLogs            *OpenAIComplianceAuditLogsIntegrationDataflowRequest            `json:"openai-compliance-audit-logs,omitempty"`
		OpenaiComplianceAuthLogs             *OpenAIComplianceAuthLogsIntegrationDataflowRequest             `json:"openai-compliance-auth-logs,omitempty"`
		OpenaiComplianceCodexLogs            *OpenAIComplianceCodexLogsIntegrationDataflowRequest            `json:"openai-compliance-codex-logs,omitempty"`
		OpenaiComplianceCodexSecurityLogs    *OpenAIComplianceCodexSecurityLogsIntegrationDataflowRequest    `json:"openai-compliance-codex-security-logs,omitempty"`
		OpenaiComplianceConversationMessages *OpenAIComplianceConversationMessagesIntegrationDataflowRequest `json:"openai-compliance-conversation-messages,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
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

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
