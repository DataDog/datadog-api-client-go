// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TopologyMapNetworkPathQueryTestIdsItem Topology Map Network Path Query Test Ids Item.
type TopologyMapNetworkPathQueryTestIdsItem struct {
	// Topology Map Network Path Query Test Ids Item Id Type.
	IdType TopologyMapNetworkPathQueryTestIdsItemIdType `json:"id_type"`
	// Value.
	Value string `json:"value"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewTopologyMapNetworkPathQueryTestIdsItem instantiates a new TopologyMapNetworkPathQueryTestIdsItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTopologyMapNetworkPathQueryTestIdsItem(idType TopologyMapNetworkPathQueryTestIdsItemIdType, value string) *TopologyMapNetworkPathQueryTestIdsItem {
	this := TopologyMapNetworkPathQueryTestIdsItem{}
	this.IdType = idType
	this.Value = value
	return &this
}

// NewTopologyMapNetworkPathQueryTestIdsItemWithDefaults instantiates a new TopologyMapNetworkPathQueryTestIdsItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTopologyMapNetworkPathQueryTestIdsItemWithDefaults() *TopologyMapNetworkPathQueryTestIdsItem {
	this := TopologyMapNetworkPathQueryTestIdsItem{}
	return &this
}

// GetIdType returns the IdType field value.
func (o *TopologyMapNetworkPathQueryTestIdsItem) GetIdType() TopologyMapNetworkPathQueryTestIdsItemIdType {
	if o == nil {
		var ret TopologyMapNetworkPathQueryTestIdsItemIdType
		return ret
	}
	return o.IdType
}

// GetIdTypeOk returns a tuple with the IdType field value
// and a boolean to check if the value has been set.
func (o *TopologyMapNetworkPathQueryTestIdsItem) GetIdTypeOk() (*TopologyMapNetworkPathQueryTestIdsItemIdType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IdType, true
}

// SetIdType sets field value.
func (o *TopologyMapNetworkPathQueryTestIdsItem) SetIdType(v TopologyMapNetworkPathQueryTestIdsItemIdType) {
	o.IdType = v
}

// GetValue returns the Value field value.
func (o *TopologyMapNetworkPathQueryTestIdsItem) GetValue() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *TopologyMapNetworkPathQueryTestIdsItem) GetValueOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value.
func (o *TopologyMapNetworkPathQueryTestIdsItem) SetValue(v string) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TopologyMapNetworkPathQueryTestIdsItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["id_type"] = o.IdType
	toSerialize["value"] = o.Value
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TopologyMapNetworkPathQueryTestIdsItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		IdType *TopologyMapNetworkPathQueryTestIdsItemIdType `json:"id_type"`
		Value  *string                                       `json:"value"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.IdType == nil {
		return fmt.Errorf("required field id_type missing")
	}
	if all.Value == nil {
		return fmt.Errorf("required field value missing")
	}

	hasInvalidField := false
	if !all.IdType.IsValid() {
		hasInvalidField = true
	} else {
		o.IdType = *all.IdType
	}
	o.Value = *all.Value

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
