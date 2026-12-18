// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes Complete ordered list of active managed selective holdout UUIDs.
type ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes struct {
	// Non-empty ordered list of distinct managed selective holdout UUIDs.
	HoldoutIds []uuid.UUID `json:"holdout_ids"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes instantiates a new ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes(holdoutIds []uuid.UUID) *ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes {
	this := ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes{}
	this.HoldoutIds = holdoutIds
	return &this
}

// NewExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributesWithDefaults instantiates a new ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributesWithDefaults() *ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes {
	this := ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes{}
	return &this
}

// GetHoldoutIds returns the HoldoutIds field value.
func (o *ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes) GetHoldoutIds() []uuid.UUID {
	if o == nil {
		var ret []uuid.UUID
		return ret
	}
	return o.HoldoutIds
}

// GetHoldoutIdsOk returns a tuple with the HoldoutIds field value
// and a boolean to check if the value has been set.
func (o *ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes) GetHoldoutIdsOk() (*[]uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.HoldoutIds, true
}

// SetHoldoutIds sets field value.
func (o *ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes) SetHoldoutIds(v []uuid.UUID) {
	o.HoldoutIds = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["holdout_ids"] = o.HoldoutIds

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ExperimentsUpdateExperimentHoldoutOrderV2RequestDataAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		HoldoutIds *[]uuid.UUID `json:"holdout_ids"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.HoldoutIds == nil {
		return fmt.Errorf("required field holdout_ids missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"holdout_ids"})
	} else {
		return err
	}
	o.HoldoutIds = *all.HoldoutIds

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
