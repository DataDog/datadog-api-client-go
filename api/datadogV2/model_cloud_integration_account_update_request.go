// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CloudIntegrationAccountUpdateRequest Request payload to update a cloud integration account. Every attribute is optional; only the attributes provided are changed.
type CloudIntegrationAccountUpdateRequest struct {
	// Data envelope for updating a cloud integration account.
	Data CloudIntegrationAccountUpdateData `json:"data"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCloudIntegrationAccountUpdateRequest instantiates a new CloudIntegrationAccountUpdateRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCloudIntegrationAccountUpdateRequest(data CloudIntegrationAccountUpdateData) *CloudIntegrationAccountUpdateRequest {
	this := CloudIntegrationAccountUpdateRequest{}
	this.Data = data
	return &this
}

// NewCloudIntegrationAccountUpdateRequestWithDefaults instantiates a new CloudIntegrationAccountUpdateRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCloudIntegrationAccountUpdateRequestWithDefaults() *CloudIntegrationAccountUpdateRequest {
	this := CloudIntegrationAccountUpdateRequest{}
	return &this
}

// GetData returns the Data field value.
func (o *CloudIntegrationAccountUpdateRequest) GetData() CloudIntegrationAccountUpdateData {
	if o == nil {
		var ret CloudIntegrationAccountUpdateData
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *CloudIntegrationAccountUpdateRequest) GetDataOk() (*CloudIntegrationAccountUpdateData, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Data, true
}

// SetData sets field value.
func (o *CloudIntegrationAccountUpdateRequest) SetData(v CloudIntegrationAccountUpdateData) {
	o.Data = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CloudIntegrationAccountUpdateRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data"] = o.Data

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CloudIntegrationAccountUpdateRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data *CloudIntegrationAccountUpdateData `json:"data"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Data == nil {
		return fmt.Errorf("required field data missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"data"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Data.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Data = *all.Data

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
