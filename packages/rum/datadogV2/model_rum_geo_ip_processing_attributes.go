// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMGeoIPProcessingAttributes The GeoIP processing configuration of a RUM application.
type RUMGeoIPProcessingAttributes struct {
	// If `true`, the geolocation attributes derived from the client IP are dropped from collected events.
	RemoveGeo bool `json:"remove_geo"`
	// If `true`, the client IP is dropped from collected events.
	RemoveIp bool `json:"remove_ip"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRUMGeoIPProcessingAttributes instantiates a new RUMGeoIPProcessingAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRUMGeoIPProcessingAttributes(removeGeo bool, removeIp bool) *RUMGeoIPProcessingAttributes {
	this := RUMGeoIPProcessingAttributes{}
	this.RemoveGeo = removeGeo
	this.RemoveIp = removeIp
	return &this
}

// NewRUMGeoIPProcessingAttributesWithDefaults instantiates a new RUMGeoIPProcessingAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRUMGeoIPProcessingAttributesWithDefaults() *RUMGeoIPProcessingAttributes {
	this := RUMGeoIPProcessingAttributes{}
	return &this
}

// GetRemoveGeo returns the RemoveGeo field value.
func (o *RUMGeoIPProcessingAttributes) GetRemoveGeo() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.RemoveGeo
}

// GetRemoveGeoOk returns a tuple with the RemoveGeo field value
// and a boolean to check if the value has been set.
func (o *RUMGeoIPProcessingAttributes) GetRemoveGeoOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RemoveGeo, true
}

// SetRemoveGeo sets field value.
func (o *RUMGeoIPProcessingAttributes) SetRemoveGeo(v bool) {
	o.RemoveGeo = v
}

// GetRemoveIp returns the RemoveIp field value.
func (o *RUMGeoIPProcessingAttributes) GetRemoveIp() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.RemoveIp
}

// GetRemoveIpOk returns a tuple with the RemoveIp field value
// and a boolean to check if the value has been set.
func (o *RUMGeoIPProcessingAttributes) GetRemoveIpOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RemoveIp, true
}

// SetRemoveIp sets field value.
func (o *RUMGeoIPProcessingAttributes) SetRemoveIp(v bool) {
	o.RemoveIp = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RUMGeoIPProcessingAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["remove_geo"] = o.RemoveGeo
	toSerialize["remove_ip"] = o.RemoveIp

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RUMGeoIPProcessingAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		RemoveGeo *bool `json:"remove_geo"`
		RemoveIp  *bool `json:"remove_ip"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.RemoveGeo == nil {
		return fmt.Errorf("required field remove_geo missing")
	}
	if all.RemoveIp == nil {
		return fmt.Errorf("required field remove_ip missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"remove_geo", "remove_ip"})
	} else {
		return err
	}
	o.RemoveGeo = *all.RemoveGeo
	o.RemoveIp = *all.RemoveIp

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
