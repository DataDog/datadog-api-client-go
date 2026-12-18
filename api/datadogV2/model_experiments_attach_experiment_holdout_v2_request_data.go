// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsAttachExperimentHoldoutV2RequestData Resource identifier of the holdout to attach.
type ExperimentsAttachExperimentHoldoutV2RequestData struct {
	// UUID of the holdout to attach.
	Id uuid.UUID `json:"id"`
	// Experiment holdout resource type.
	Type ExperimentsExperimentHoldoutV2DTODataType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExperimentsAttachExperimentHoldoutV2RequestData instantiates a new ExperimentsAttachExperimentHoldoutV2RequestData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsAttachExperimentHoldoutV2RequestData(id uuid.UUID, typeVar ExperimentsExperimentHoldoutV2DTODataType) *ExperimentsAttachExperimentHoldoutV2RequestData {
	this := ExperimentsAttachExperimentHoldoutV2RequestData{}
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewExperimentsAttachExperimentHoldoutV2RequestDataWithDefaults instantiates a new ExperimentsAttachExperimentHoldoutV2RequestData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsAttachExperimentHoldoutV2RequestDataWithDefaults() *ExperimentsAttachExperimentHoldoutV2RequestData {
	this := ExperimentsAttachExperimentHoldoutV2RequestData{}
	var typeVar ExperimentsExperimentHoldoutV2DTODataType = EXPERIMENTSEXPERIMENTHOLDOUTV2DTODATATYPE_EXPERIMENT_HOLDOUTS
	this.Type = typeVar
	return &this
}

// GetId returns the Id field value.
func (o *ExperimentsAttachExperimentHoldoutV2RequestData) GetId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ExperimentsAttachExperimentHoldoutV2RequestData) GetIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *ExperimentsAttachExperimentHoldoutV2RequestData) SetId(v uuid.UUID) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *ExperimentsAttachExperimentHoldoutV2RequestData) GetType() ExperimentsExperimentHoldoutV2DTODataType {
	if o == nil {
		var ret ExperimentsExperimentHoldoutV2DTODataType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ExperimentsAttachExperimentHoldoutV2RequestData) GetTypeOk() (*ExperimentsExperimentHoldoutV2DTODataType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ExperimentsAttachExperimentHoldoutV2RequestData) SetType(v ExperimentsExperimentHoldoutV2DTODataType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsAttachExperimentHoldoutV2RequestData) MarshalJSON() ([]byte, error) {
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
func (o *ExperimentsAttachExperimentHoldoutV2RequestData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id   *uuid.UUID                                 `json:"id"`
		Type *ExperimentsExperimentHoldoutV2DTODataType `json:"type"`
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
