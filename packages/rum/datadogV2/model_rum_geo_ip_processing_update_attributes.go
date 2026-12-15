// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMGeoIPProcessingUpdateAttributes The GeoIP processing attributes to change. Omitted attributes are left unchanged.
type RUMGeoIPProcessingUpdateAttributes struct {
	// If `true`, the geolocation attributes derived from the client IP are dropped from collected events.
	RemoveGeo *bool `json:"remove_geo,omitempty"`
	// If `true`, the client IP is dropped from collected events.
	RemoveIp *bool `json:"remove_ip,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRUMGeoIPProcessingUpdateAttributes instantiates a new RUMGeoIPProcessingUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRUMGeoIPProcessingUpdateAttributes() *RUMGeoIPProcessingUpdateAttributes {
	this := RUMGeoIPProcessingUpdateAttributes{}
	return &this
}

// NewRUMGeoIPProcessingUpdateAttributesWithDefaults instantiates a new RUMGeoIPProcessingUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRUMGeoIPProcessingUpdateAttributesWithDefaults() *RUMGeoIPProcessingUpdateAttributes {
	this := RUMGeoIPProcessingUpdateAttributes{}
	return &this
}

// GetRemoveGeo returns the RemoveGeo field value if set, zero value otherwise.
func (o *RUMGeoIPProcessingUpdateAttributes) GetRemoveGeo() bool {
	if o == nil || o.RemoveGeo == nil {
		var ret bool
		return ret
	}
	return *o.RemoveGeo
}

// GetRemoveGeoOk returns a tuple with the RemoveGeo field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMGeoIPProcessingUpdateAttributes) GetRemoveGeoOk() (*bool, bool) {
	if o == nil || o.RemoveGeo == nil {
		return nil, false
	}
	return o.RemoveGeo, true
}

// HasRemoveGeo returns a boolean if a field has been set.
func (o *RUMGeoIPProcessingUpdateAttributes) HasRemoveGeo() bool {
	return o != nil && o.RemoveGeo != nil
}

// SetRemoveGeo gets a reference to the given bool and assigns it to the RemoveGeo field.
func (o *RUMGeoIPProcessingUpdateAttributes) SetRemoveGeo(v bool) {
	o.RemoveGeo = &v
}

// GetRemoveIp returns the RemoveIp field value if set, zero value otherwise.
func (o *RUMGeoIPProcessingUpdateAttributes) GetRemoveIp() bool {
	if o == nil || o.RemoveIp == nil {
		var ret bool
		return ret
	}
	return *o.RemoveIp
}

// GetRemoveIpOk returns a tuple with the RemoveIp field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RUMGeoIPProcessingUpdateAttributes) GetRemoveIpOk() (*bool, bool) {
	if o == nil || o.RemoveIp == nil {
		return nil, false
	}
	return o.RemoveIp, true
}

// HasRemoveIp returns a boolean if a field has been set.
func (o *RUMGeoIPProcessingUpdateAttributes) HasRemoveIp() bool {
	return o != nil && o.RemoveIp != nil
}

// SetRemoveIp gets a reference to the given bool and assigns it to the RemoveIp field.
func (o *RUMGeoIPProcessingUpdateAttributes) SetRemoveIp(v bool) {
	o.RemoveIp = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RUMGeoIPProcessingUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.RemoveGeo != nil {
		toSerialize["remove_geo"] = o.RemoveGeo
	}
	if o.RemoveIp != nil {
		toSerialize["remove_ip"] = o.RemoveIp
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RUMGeoIPProcessingUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		RemoveGeo *bool `json:"remove_geo,omitempty"`
		RemoveIp  *bool `json:"remove_ip,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"remove_geo", "remove_ip"})
	} else {
		return err
	}
	o.RemoveGeo = all.RemoveGeo
	o.RemoveIp = all.RemoveIp

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
