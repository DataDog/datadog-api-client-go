// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CaseManagementIntegrationTemplateData Data object representing a Work Management integration template.
type CaseManagementIntegrationTemplateData struct {
	// Unique identifier of the integration template.
	Id string `json:"id"`
	// Integration templates resource type.
	Type CaseManagementIntegrationTemplateDataType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCaseManagementIntegrationTemplateData instantiates a new CaseManagementIntegrationTemplateData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCaseManagementIntegrationTemplateData(id string, typeVar CaseManagementIntegrationTemplateDataType) *CaseManagementIntegrationTemplateData {
	this := CaseManagementIntegrationTemplateData{}
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewCaseManagementIntegrationTemplateDataWithDefaults instantiates a new CaseManagementIntegrationTemplateData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCaseManagementIntegrationTemplateDataWithDefaults() *CaseManagementIntegrationTemplateData {
	this := CaseManagementIntegrationTemplateData{}
	var typeVar CaseManagementIntegrationTemplateDataType = CASEMANAGEMENTINTEGRATIONTEMPLATEDATATYPE_INTEGRATION_TEMPLATES
	this.Type = typeVar
	return &this
}

// GetId returns the Id field value.
func (o *CaseManagementIntegrationTemplateData) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *CaseManagementIntegrationTemplateData) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *CaseManagementIntegrationTemplateData) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *CaseManagementIntegrationTemplateData) GetType() CaseManagementIntegrationTemplateDataType {
	if o == nil {
		var ret CaseManagementIntegrationTemplateDataType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *CaseManagementIntegrationTemplateData) GetTypeOk() (*CaseManagementIntegrationTemplateDataType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *CaseManagementIntegrationTemplateData) SetType(v CaseManagementIntegrationTemplateDataType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CaseManagementIntegrationTemplateData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CaseManagementIntegrationTemplateData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id   *string                                    `json:"id"`
		Type *CaseManagementIntegrationTemplateDataType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"id", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Id = *all.Id
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
