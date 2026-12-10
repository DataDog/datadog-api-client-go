// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkLocation Where runs execute. Part of the run definition.
type GpuBenchmarkLocation struct {
	// The cluster's ID in Datadog's Kubernetes orchestrator data. Required when the type is `cluster`, and not allowed otherwise.
	OrchClusterId *uuid.UUID `json:"orch_cluster_id,omitempty"`
	// Where runs execute: `datadog` sends traffic from Datadog's infrastructure to a public endpoint; `cluster` runs a Kubernetes Job in your cluster, through the Private Action Runner of its Cluster Agent.
	Type GpuBenchmarkLocationType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkLocation instantiates a new GpuBenchmarkLocation object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkLocation(typeVar GpuBenchmarkLocationType) *GpuBenchmarkLocation {
	this := GpuBenchmarkLocation{}
	this.Type = typeVar
	return &this
}

// NewGpuBenchmarkLocationWithDefaults instantiates a new GpuBenchmarkLocation object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkLocationWithDefaults() *GpuBenchmarkLocation {
	this := GpuBenchmarkLocation{}
	var typeVar GpuBenchmarkLocationType = GPUBENCHMARKLOCATIONTYPE_DATADOG
	this.Type = typeVar
	return &this
}

// GetOrchClusterId returns the OrchClusterId field value if set, zero value otherwise.
func (o *GpuBenchmarkLocation) GetOrchClusterId() uuid.UUID {
	if o == nil || o.OrchClusterId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.OrchClusterId
}

// GetOrchClusterIdOk returns a tuple with the OrchClusterId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkLocation) GetOrchClusterIdOk() (*uuid.UUID, bool) {
	if o == nil || o.OrchClusterId == nil {
		return nil, false
	}
	return o.OrchClusterId, true
}

// HasOrchClusterId returns a boolean if a field has been set.
func (o *GpuBenchmarkLocation) HasOrchClusterId() bool {
	return o != nil && o.OrchClusterId != nil
}

// SetOrchClusterId gets a reference to the given uuid.UUID and assigns it to the OrchClusterId field.
func (o *GpuBenchmarkLocation) SetOrchClusterId(v uuid.UUID) {
	o.OrchClusterId = &v
}

// GetType returns the Type field value.
func (o *GpuBenchmarkLocation) GetType() GpuBenchmarkLocationType {
	if o == nil {
		var ret GpuBenchmarkLocationType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkLocation) GetTypeOk() (*GpuBenchmarkLocationType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *GpuBenchmarkLocation) SetType(v GpuBenchmarkLocationType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkLocation) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.OrchClusterId != nil {
		toSerialize["orch_cluster_id"] = o.OrchClusterId
	}
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkLocation) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		OrchClusterId *uuid.UUID                `json:"orch_cluster_id,omitempty"`
		Type          *GpuBenchmarkLocationType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"orch_cluster_id", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.OrchClusterId = all.OrchClusterId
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
