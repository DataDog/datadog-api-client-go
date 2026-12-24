// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GeomapBackendPointsRequestNetworkDevicesGeomap Geomap Backend Points Request Network Devices Geomap.
type GeomapBackendPointsRequestNetworkDevicesGeomap struct {
	// Geomap Backend Points Request Network Devices Geomap Query.
	Query GeomapBackendPointsRequestNetworkDevicesGeomapQuery `json:"query"`
	// Request type discriminator.
	RequestType GeomapBackendPointsRequestNetworkDevicesGeomapRequestType `json:"request_type"`
	// Response format for the request.
	ResponseFormat GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat `json:"response_format"`
	// Geomap Request Style.
	Style *GeomapRequestStyle `json:"style,omitempty"`
	// Text formats.
	TextFormats []TextFormattingRule `json:"text_formats,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewGeomapBackendPointsRequestNetworkDevicesGeomap instantiates a new GeomapBackendPointsRequestNetworkDevicesGeomap object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGeomapBackendPointsRequestNetworkDevicesGeomap(query GeomapBackendPointsRequestNetworkDevicesGeomapQuery, requestType GeomapBackendPointsRequestNetworkDevicesGeomapRequestType, responseFormat GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat) *GeomapBackendPointsRequestNetworkDevicesGeomap {
	this := GeomapBackendPointsRequestNetworkDevicesGeomap{}
	this.Query = query
	this.RequestType = requestType
	this.ResponseFormat = responseFormat
	return &this
}

// NewGeomapBackendPointsRequestNetworkDevicesGeomapWithDefaults instantiates a new GeomapBackendPointsRequestNetworkDevicesGeomap object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGeomapBackendPointsRequestNetworkDevicesGeomapWithDefaults() *GeomapBackendPointsRequestNetworkDevicesGeomap {
	this := GeomapBackendPointsRequestNetworkDevicesGeomap{}
	return &this
}

// GetQuery returns the Query field value.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) GetQuery() GeomapBackendPointsRequestNetworkDevicesGeomapQuery {
	if o == nil {
		var ret GeomapBackendPointsRequestNetworkDevicesGeomapQuery
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) GetQueryOk() (*GeomapBackendPointsRequestNetworkDevicesGeomapQuery, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) SetQuery(v GeomapBackendPointsRequestNetworkDevicesGeomapQuery) {
	o.Query = v
}

// GetRequestType returns the RequestType field value.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) GetRequestType() GeomapBackendPointsRequestNetworkDevicesGeomapRequestType {
	if o == nil {
		var ret GeomapBackendPointsRequestNetworkDevicesGeomapRequestType
		return ret
	}
	return o.RequestType
}

// GetRequestTypeOk returns a tuple with the RequestType field value
// and a boolean to check if the value has been set.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) GetRequestTypeOk() (*GeomapBackendPointsRequestNetworkDevicesGeomapRequestType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RequestType, true
}

// SetRequestType sets field value.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) SetRequestType(v GeomapBackendPointsRequestNetworkDevicesGeomapRequestType) {
	o.RequestType = v
}

// GetResponseFormat returns the ResponseFormat field value.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) GetResponseFormat() GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat {
	if o == nil {
		var ret GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat
		return ret
	}
	return o.ResponseFormat
}

// GetResponseFormatOk returns a tuple with the ResponseFormat field value
// and a boolean to check if the value has been set.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) GetResponseFormatOk() (*GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResponseFormat, true
}

// SetResponseFormat sets field value.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) SetResponseFormat(v GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat) {
	o.ResponseFormat = v
}

// GetStyle returns the Style field value if set, zero value otherwise.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) GetStyle() GeomapRequestStyle {
	if o == nil || o.Style == nil {
		var ret GeomapRequestStyle
		return ret
	}
	return *o.Style
}

// GetStyleOk returns a tuple with the Style field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) GetStyleOk() (*GeomapRequestStyle, bool) {
	if o == nil || o.Style == nil {
		return nil, false
	}
	return o.Style, true
}

// HasStyle returns a boolean if a field has been set.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) HasStyle() bool {
	return o != nil && o.Style != nil
}

// SetStyle gets a reference to the given GeomapRequestStyle and assigns it to the Style field.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) SetStyle(v GeomapRequestStyle) {
	o.Style = &v
}

// GetTextFormats returns the TextFormats field value if set, zero value otherwise.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) GetTextFormats() []TextFormattingRule {
	if o == nil || o.TextFormats == nil {
		var ret []TextFormattingRule
		return ret
	}
	return o.TextFormats
}

// GetTextFormatsOk returns a tuple with the TextFormats field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) GetTextFormatsOk() (*[]TextFormattingRule, bool) {
	if o == nil || o.TextFormats == nil {
		return nil, false
	}
	return &o.TextFormats, true
}

// HasTextFormats returns a boolean if a field has been set.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) HasTextFormats() bool {
	return o != nil && o.TextFormats != nil
}

// SetTextFormats gets a reference to the given []TextFormattingRule and assigns it to the TextFormats field.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) SetTextFormats(v []TextFormattingRule) {
	o.TextFormats = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GeomapBackendPointsRequestNetworkDevicesGeomap) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["query"] = o.Query
	toSerialize["request_type"] = o.RequestType
	toSerialize["response_format"] = o.ResponseFormat
	if o.Style != nil {
		toSerialize["style"] = o.Style
	}
	if o.TextFormats != nil {
		toSerialize["text_formats"] = o.TextFormats
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GeomapBackendPointsRequestNetworkDevicesGeomap) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Query          *GeomapBackendPointsRequestNetworkDevicesGeomapQuery          `json:"query"`
		RequestType    *GeomapBackendPointsRequestNetworkDevicesGeomapRequestType    `json:"request_type"`
		ResponseFormat *GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat `json:"response_format"`
		Style          *GeomapRequestStyle                                           `json:"style,omitempty"`
		TextFormats    []TextFormattingRule                                          `json:"text_formats,omitempty"`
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
	if all.ResponseFormat == nil {
		return fmt.Errorf("required field response_format missing")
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
	if !all.ResponseFormat.IsValid() {
		hasInvalidField = true
	} else {
		o.ResponseFormat = *all.ResponseFormat
	}
	if all.Style != nil && all.Style.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Style = all.Style
	o.TextFormats = all.TextFormats

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
