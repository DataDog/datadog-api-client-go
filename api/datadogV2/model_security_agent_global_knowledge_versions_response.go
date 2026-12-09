// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGlobalKnowledgeVersionsResponse Paginated list of global knowledge versions.
type SecurityAgentGlobalKnowledgeVersionsResponse struct {
	// List of global knowledge version entries ordered newest first.
	Data []SecurityAgentGlobalKnowledgeVersionData `json:"data"`
	// Response metadata for listing global knowledge versions.
	Meta SecurityAgentGlobalKnowledgeVersionsMeta `json:"meta"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentGlobalKnowledgeVersionsResponse instantiates a new SecurityAgentGlobalKnowledgeVersionsResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentGlobalKnowledgeVersionsResponse(data []SecurityAgentGlobalKnowledgeVersionData, meta SecurityAgentGlobalKnowledgeVersionsMeta) *SecurityAgentGlobalKnowledgeVersionsResponse {
	this := SecurityAgentGlobalKnowledgeVersionsResponse{}
	this.Data = data
	this.Meta = meta
	return &this
}

// NewSecurityAgentGlobalKnowledgeVersionsResponseWithDefaults instantiates a new SecurityAgentGlobalKnowledgeVersionsResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentGlobalKnowledgeVersionsResponseWithDefaults() *SecurityAgentGlobalKnowledgeVersionsResponse {
	this := SecurityAgentGlobalKnowledgeVersionsResponse{}
	return &this
}

// GetData returns the Data field value.
func (o *SecurityAgentGlobalKnowledgeVersionsResponse) GetData() []SecurityAgentGlobalKnowledgeVersionData {
	if o == nil {
		var ret []SecurityAgentGlobalKnowledgeVersionData
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGlobalKnowledgeVersionsResponse) GetDataOk() (*[]SecurityAgentGlobalKnowledgeVersionData, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Data, true
}

// SetData sets field value.
func (o *SecurityAgentGlobalKnowledgeVersionsResponse) SetData(v []SecurityAgentGlobalKnowledgeVersionData) {
	o.Data = v
}

// GetMeta returns the Meta field value.
func (o *SecurityAgentGlobalKnowledgeVersionsResponse) GetMeta() SecurityAgentGlobalKnowledgeVersionsMeta {
	if o == nil {
		var ret SecurityAgentGlobalKnowledgeVersionsMeta
		return ret
	}
	return o.Meta
}

// GetMetaOk returns a tuple with the Meta field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGlobalKnowledgeVersionsResponse) GetMetaOk() (*SecurityAgentGlobalKnowledgeVersionsMeta, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Meta, true
}

// SetMeta sets field value.
func (o *SecurityAgentGlobalKnowledgeVersionsResponse) SetMeta(v SecurityAgentGlobalKnowledgeVersionsMeta) {
	o.Meta = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentGlobalKnowledgeVersionsResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data"] = o.Data
	toSerialize["meta"] = o.Meta

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentGlobalKnowledgeVersionsResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data *[]SecurityAgentGlobalKnowledgeVersionData `json:"data"`
		Meta *SecurityAgentGlobalKnowledgeVersionsMeta  `json:"meta"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Data == nil {
		return fmt.Errorf("required field data missing")
	}
	if all.Meta == nil {
		return fmt.Errorf("required field meta missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"data", "meta"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Data = *all.Data
	if all.Meta.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Meta = *all.Meta

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
