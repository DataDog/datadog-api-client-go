// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OpenAIAuditLogsIntegrationDataflowsResponse Data Datadog collects from OpenAI Audit Logs, keyed by dataflow ID.
type OpenAIAuditLogsIntegrationDataflowsResponse struct {
	// Audit logs from the OpenAI API Platform, covering API key, project, service account, user, invite, and login activity, along with role assignments, groups, SSO and SCIM, IP allowlist, certificate, and rate limit changes. Use them to investigate administrative activity in [Log Management](https://docs.datadoghq.com/logs/) and build detections in [Cloud SIEM](https://docs.datadoghq.com/security/cloud_siem/). Requires audit logging to be enabled in the OpenAI organization. Without it, this dataflow collects no data.
	OpenaiAuditLogs *OpenAIAuditLogsAuditLogsIntegrationDataflowResponse `json:"openai-audit-logs,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewOpenAIAuditLogsIntegrationDataflowsResponse instantiates a new OpenAIAuditLogsIntegrationDataflowsResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOpenAIAuditLogsIntegrationDataflowsResponse() *OpenAIAuditLogsIntegrationDataflowsResponse {
	this := OpenAIAuditLogsIntegrationDataflowsResponse{}
	return &this
}

// NewOpenAIAuditLogsIntegrationDataflowsResponseWithDefaults instantiates a new OpenAIAuditLogsIntegrationDataflowsResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOpenAIAuditLogsIntegrationDataflowsResponseWithDefaults() *OpenAIAuditLogsIntegrationDataflowsResponse {
	this := OpenAIAuditLogsIntegrationDataflowsResponse{}
	return &this
}

// GetOpenaiAuditLogs returns the OpenaiAuditLogs field value if set, zero value otherwise.
func (o *OpenAIAuditLogsIntegrationDataflowsResponse) GetOpenaiAuditLogs() OpenAIAuditLogsAuditLogsIntegrationDataflowResponse {
	if o == nil || o.OpenaiAuditLogs == nil {
		var ret OpenAIAuditLogsAuditLogsIntegrationDataflowResponse
		return ret
	}
	return *o.OpenaiAuditLogs
}

// GetOpenaiAuditLogsOk returns a tuple with the OpenaiAuditLogs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIAuditLogsIntegrationDataflowsResponse) GetOpenaiAuditLogsOk() (*OpenAIAuditLogsAuditLogsIntegrationDataflowResponse, bool) {
	if o == nil || o.OpenaiAuditLogs == nil {
		return nil, false
	}
	return o.OpenaiAuditLogs, true
}

// HasOpenaiAuditLogs returns a boolean if a field has been set.
func (o *OpenAIAuditLogsIntegrationDataflowsResponse) HasOpenaiAuditLogs() bool {
	return o != nil && o.OpenaiAuditLogs != nil
}

// SetOpenaiAuditLogs gets a reference to the given OpenAIAuditLogsAuditLogsIntegrationDataflowResponse and assigns it to the OpenaiAuditLogs field.
func (o *OpenAIAuditLogsIntegrationDataflowsResponse) SetOpenaiAuditLogs(v OpenAIAuditLogsAuditLogsIntegrationDataflowResponse) {
	o.OpenaiAuditLogs = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o OpenAIAuditLogsIntegrationDataflowsResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.OpenaiAuditLogs != nil {
		toSerialize["openai-audit-logs"] = o.OpenaiAuditLogs
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OpenAIAuditLogsIntegrationDataflowsResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		OpenaiAuditLogs *OpenAIAuditLogsAuditLogsIntegrationDataflowResponse `json:"openai-audit-logs,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"openai-audit-logs"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.OpenaiAuditLogs != nil && all.OpenaiAuditLogs.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.OpenaiAuditLogs = all.OpenaiAuditLogs

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
