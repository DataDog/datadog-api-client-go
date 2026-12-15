// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OpenAIAuditLogsIntegrationDataflowsRequest Data Datadog collects from OpenAI Audit Logs, keyed by dataflow ID. Set `enabled` to start or stop a dataflow. Creating an account requires `openai-audit-logs` with `enabled` set explicitly. On update, omitted fields keep their current values. Every dataflow requires audit logging to be enabled in your OpenAI organization. If you enable a dataflow without it, Datadog stores the setting but collects no data.
type OpenAIAuditLogsIntegrationDataflowsRequest struct {
	// Audit logs from the OpenAI API Platform, covering API key, project, service account, user, invite, and login activity, along with role assignments, groups, SSO and SCIM, IP allowlist, certificate, and rate limit changes. Use them to investigate administrative activity in [Log Management](https://docs.datadoghq.com/logs/) and build detections in [Cloud SIEM](https://docs.datadoghq.com/security/cloud_siem/). Requires audit logging to be enabled in the OpenAI organization. Without it, this dataflow collects no data. Events older than 18 hours are not imported.
	OpenaiAuditLogs OpenAIAuditLogsAuditLogsIntegrationDataflowRequest `json:"openai-audit-logs"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewOpenAIAuditLogsIntegrationDataflowsRequest instantiates a new OpenAIAuditLogsIntegrationDataflowsRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOpenAIAuditLogsIntegrationDataflowsRequest(openaiAuditLogs OpenAIAuditLogsAuditLogsIntegrationDataflowRequest) *OpenAIAuditLogsIntegrationDataflowsRequest {
	this := OpenAIAuditLogsIntegrationDataflowsRequest{}
	this.OpenaiAuditLogs = openaiAuditLogs
	return &this
}

// NewOpenAIAuditLogsIntegrationDataflowsRequestWithDefaults instantiates a new OpenAIAuditLogsIntegrationDataflowsRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOpenAIAuditLogsIntegrationDataflowsRequestWithDefaults() *OpenAIAuditLogsIntegrationDataflowsRequest {
	this := OpenAIAuditLogsIntegrationDataflowsRequest{}
	return &this
}

// GetOpenaiAuditLogs returns the OpenaiAuditLogs field value.
func (o *OpenAIAuditLogsIntegrationDataflowsRequest) GetOpenaiAuditLogs() OpenAIAuditLogsAuditLogsIntegrationDataflowRequest {
	if o == nil {
		var ret OpenAIAuditLogsAuditLogsIntegrationDataflowRequest
		return ret
	}
	return o.OpenaiAuditLogs
}

// GetOpenaiAuditLogsOk returns a tuple with the OpenaiAuditLogs field value
// and a boolean to check if the value has been set.
func (o *OpenAIAuditLogsIntegrationDataflowsRequest) GetOpenaiAuditLogsOk() (*OpenAIAuditLogsAuditLogsIntegrationDataflowRequest, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OpenaiAuditLogs, true
}

// SetOpenaiAuditLogs sets field value.
func (o *OpenAIAuditLogsIntegrationDataflowsRequest) SetOpenaiAuditLogs(v OpenAIAuditLogsAuditLogsIntegrationDataflowRequest) {
	o.OpenaiAuditLogs = v
}

// MarshalJSON serializes the struct using spec logic.
func (o OpenAIAuditLogsIntegrationDataflowsRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["openai-audit-logs"] = o.OpenaiAuditLogs
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OpenAIAuditLogsIntegrationDataflowsRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		OpenaiAuditLogs *OpenAIAuditLogsAuditLogsIntegrationDataflowRequest `json:"openai-audit-logs"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.OpenaiAuditLogs == nil {
		return fmt.Errorf("required field openai-audit-logs missing")
	}

	hasInvalidField := false
	if all.OpenaiAuditLogs.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.OpenaiAuditLogs = *all.OpenaiAuditLogs

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
