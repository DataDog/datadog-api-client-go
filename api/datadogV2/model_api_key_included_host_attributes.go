// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// APIKeyIncludedHostAttributes Attributes of a host associated with an API key.
type APIKeyIncludedHostAttributes struct {
	// Name of the host.
	Hostname *string `json:"hostname,omitempty"`
	// IP address of the host.
	IpAddress *string `json:"ip_address,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAPIKeyIncludedHostAttributes instantiates a new APIKeyIncludedHostAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAPIKeyIncludedHostAttributes() *APIKeyIncludedHostAttributes {
	this := APIKeyIncludedHostAttributes{}
	return &this
}

// NewAPIKeyIncludedHostAttributesWithDefaults instantiates a new APIKeyIncludedHostAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAPIKeyIncludedHostAttributesWithDefaults() *APIKeyIncludedHostAttributes {
	this := APIKeyIncludedHostAttributes{}
	return &this
}

// GetHostname returns the Hostname field value if set, zero value otherwise.
func (o *APIKeyIncludedHostAttributes) GetHostname() string {
	if o == nil || o.Hostname == nil {
		var ret string
		return ret
	}
	return *o.Hostname
}

// GetHostnameOk returns a tuple with the Hostname field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *APIKeyIncludedHostAttributes) GetHostnameOk() (*string, bool) {
	if o == nil || o.Hostname == nil {
		return nil, false
	}
	return o.Hostname, true
}

// HasHostname returns a boolean if a field has been set.
func (o *APIKeyIncludedHostAttributes) HasHostname() bool {
	return o != nil && o.Hostname != nil
}

// SetHostname gets a reference to the given string and assigns it to the Hostname field.
func (o *APIKeyIncludedHostAttributes) SetHostname(v string) {
	o.Hostname = &v
}

// GetIpAddress returns the IpAddress field value if set, zero value otherwise.
func (o *APIKeyIncludedHostAttributes) GetIpAddress() string {
	if o == nil || o.IpAddress == nil {
		var ret string
		return ret
	}
	return *o.IpAddress
}

// GetIpAddressOk returns a tuple with the IpAddress field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *APIKeyIncludedHostAttributes) GetIpAddressOk() (*string, bool) {
	if o == nil || o.IpAddress == nil {
		return nil, false
	}
	return o.IpAddress, true
}

// HasIpAddress returns a boolean if a field has been set.
func (o *APIKeyIncludedHostAttributes) HasIpAddress() bool {
	return o != nil && o.IpAddress != nil
}

// SetIpAddress gets a reference to the given string and assigns it to the IpAddress field.
func (o *APIKeyIncludedHostAttributes) SetIpAddress(v string) {
	o.IpAddress = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o APIKeyIncludedHostAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Hostname != nil {
		toSerialize["hostname"] = o.Hostname
	}
	if o.IpAddress != nil {
		toSerialize["ip_address"] = o.IpAddress
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *APIKeyIncludedHostAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Hostname  *string `json:"hostname,omitempty"`
		IpAddress *string `json:"ip_address,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"hostname", "ip_address"})
	} else {
		return err
	}
	o.Hostname = all.Hostname
	o.IpAddress = all.IpAddress

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
