// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineOrderAttributes Attributes of the event pipeline order.
type EventPipelineOrderAttributes struct {
	// Ordered list of pipeline IDs. The order of the IDs defines the order in which event pipelines run.
	// The list must contain the ID of every event pipeline in the organization, including read-only
	// integration pipelines, each exactly once.
	PipelineIds []string `json:"pipeline_ids"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEventPipelineOrderAttributes instantiates a new EventPipelineOrderAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEventPipelineOrderAttributes(pipelineIds []string) *EventPipelineOrderAttributes {
	this := EventPipelineOrderAttributes{}
	this.PipelineIds = pipelineIds
	return &this
}

// NewEventPipelineOrderAttributesWithDefaults instantiates a new EventPipelineOrderAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEventPipelineOrderAttributesWithDefaults() *EventPipelineOrderAttributes {
	this := EventPipelineOrderAttributes{}
	return &this
}

// GetPipelineIds returns the PipelineIds field value.
func (o *EventPipelineOrderAttributes) GetPipelineIds() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.PipelineIds
}

// GetPipelineIdsOk returns a tuple with the PipelineIds field value
// and a boolean to check if the value has been set.
func (o *EventPipelineOrderAttributes) GetPipelineIdsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PipelineIds, true
}

// SetPipelineIds sets field value.
func (o *EventPipelineOrderAttributes) SetPipelineIds(v []string) {
	o.PipelineIds = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EventPipelineOrderAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["pipeline_ids"] = o.PipelineIds

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EventPipelineOrderAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		PipelineIds *[]string `json:"pipeline_ids"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.PipelineIds == nil {
		return fmt.Errorf("required field pipeline_ids missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"pipeline_ids"})
	} else {
		return err
	}
	o.PipelineIds = *all.PipelineIds

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
