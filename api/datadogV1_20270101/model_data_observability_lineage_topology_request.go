// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DataObservabilityLineageTopologyRequest Data Observability Lineage Topology Request.
type DataObservabilityLineageTopologyRequest struct {
	// Topology Map Data Observability Lineage Query.
	Query TopologyMapDataObservabilityLineageQuery `json:"query"`
	// Request type discriminator.
	RequestType DataObservabilityLineageTopologyRequestRequestType `json:"request_type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewDataObservabilityLineageTopologyRequest instantiates a new DataObservabilityLineageTopologyRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDataObservabilityLineageTopologyRequest(query TopologyMapDataObservabilityLineageQuery, requestType DataObservabilityLineageTopologyRequestRequestType) *DataObservabilityLineageTopologyRequest {
	this := DataObservabilityLineageTopologyRequest{}
	this.Query = query
	this.RequestType = requestType
	return &this
}

// NewDataObservabilityLineageTopologyRequestWithDefaults instantiates a new DataObservabilityLineageTopologyRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDataObservabilityLineageTopologyRequestWithDefaults() *DataObservabilityLineageTopologyRequest {
	this := DataObservabilityLineageTopologyRequest{}
	return &this
}

// GetQuery returns the Query field value.
func (o *DataObservabilityLineageTopologyRequest) GetQuery() TopologyMapDataObservabilityLineageQuery {
	if o == nil {
		var ret TopologyMapDataObservabilityLineageQuery
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *DataObservabilityLineageTopologyRequest) GetQueryOk() (*TopologyMapDataObservabilityLineageQuery, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *DataObservabilityLineageTopologyRequest) SetQuery(v TopologyMapDataObservabilityLineageQuery) {
	o.Query = v
}

// GetRequestType returns the RequestType field value.
func (o *DataObservabilityLineageTopologyRequest) GetRequestType() DataObservabilityLineageTopologyRequestRequestType {
	if o == nil {
		var ret DataObservabilityLineageTopologyRequestRequestType
		return ret
	}
	return o.RequestType
}

// GetRequestTypeOk returns a tuple with the RequestType field value
// and a boolean to check if the value has been set.
func (o *DataObservabilityLineageTopologyRequest) GetRequestTypeOk() (*DataObservabilityLineageTopologyRequestRequestType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RequestType, true
}

// SetRequestType sets field value.
func (o *DataObservabilityLineageTopologyRequest) SetRequestType(v DataObservabilityLineageTopologyRequestRequestType) {
	o.RequestType = v
}

// MarshalJSON serializes the struct using spec logic.
func (o DataObservabilityLineageTopologyRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["query"] = o.Query
	toSerialize["request_type"] = o.RequestType
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DataObservabilityLineageTopologyRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Query       *TopologyMapDataObservabilityLineageQuery           `json:"query"`
		RequestType *DataObservabilityLineageTopologyRequestRequestType `json:"request_type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if all.RequestType == nil {
		return fmt.Errorf("required field request_type missing")
	}

	hasInvalidField := false
	if all.Query.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Query = *all.Query
	if !all.RequestType.IsValid() {
		hasInvalidField = true
	} else {
		o.RequestType = *all.RequestType
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
