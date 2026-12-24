// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GeomapBackendPointsRequestDataProjection Geomap Backend Points Request Data Projection.
type GeomapBackendPointsRequestDataProjection struct {
	// Conditional formatting rules.
	ConditionalFormats []ThresholdFormattingRule `json:"conditional_formats,omitempty"`
	// Limit.
	Limit *float64 `json:"limit,omitempty"`
	// Geomap Points Projection.
	Projection GeomapPointsProjection `json:"projection"`
	// Data Projection Query.
	Query DataProjectionQuery `json:"query"`
	// Data projection request type discriminator.
	RequestType DataProjectionRequestType `json:"request_type"`
	// Request Style.
	Style *RequestStyle `json:"style,omitempty"`
	// Text formats.
	TextFormats []TextFormattingRule `json:"text_formats,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewGeomapBackendPointsRequestDataProjection instantiates a new GeomapBackendPointsRequestDataProjection object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGeomapBackendPointsRequestDataProjection(projection GeomapPointsProjection, query DataProjectionQuery, requestType DataProjectionRequestType) *GeomapBackendPointsRequestDataProjection {
	this := GeomapBackendPointsRequestDataProjection{}
	this.Projection = projection
	this.Query = query
	this.RequestType = requestType
	return &this
}

// NewGeomapBackendPointsRequestDataProjectionWithDefaults instantiates a new GeomapBackendPointsRequestDataProjection object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGeomapBackendPointsRequestDataProjectionWithDefaults() *GeomapBackendPointsRequestDataProjection {
	this := GeomapBackendPointsRequestDataProjection{}
	return &this
}

// GetConditionalFormats returns the ConditionalFormats field value if set, zero value otherwise.
func (o *GeomapBackendPointsRequestDataProjection) GetConditionalFormats() []ThresholdFormattingRule {
	if o == nil || o.ConditionalFormats == nil {
		var ret []ThresholdFormattingRule
		return ret
	}
	return o.ConditionalFormats
}

// GetConditionalFormatsOk returns a tuple with the ConditionalFormats field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GeomapBackendPointsRequestDataProjection) GetConditionalFormatsOk() (*[]ThresholdFormattingRule, bool) {
	if o == nil || o.ConditionalFormats == nil {
		return nil, false
	}
	return &o.ConditionalFormats, true
}

// HasConditionalFormats returns a boolean if a field has been set.
func (o *GeomapBackendPointsRequestDataProjection) HasConditionalFormats() bool {
	return o != nil && o.ConditionalFormats != nil
}

// SetConditionalFormats gets a reference to the given []ThresholdFormattingRule and assigns it to the ConditionalFormats field.
func (o *GeomapBackendPointsRequestDataProjection) SetConditionalFormats(v []ThresholdFormattingRule) {
	o.ConditionalFormats = v
}

// GetLimit returns the Limit field value if set, zero value otherwise.
func (o *GeomapBackendPointsRequestDataProjection) GetLimit() float64 {
	if o == nil || o.Limit == nil {
		var ret float64
		return ret
	}
	return *o.Limit
}

// GetLimitOk returns a tuple with the Limit field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GeomapBackendPointsRequestDataProjection) GetLimitOk() (*float64, bool) {
	if o == nil || o.Limit == nil {
		return nil, false
	}
	return o.Limit, true
}

// HasLimit returns a boolean if a field has been set.
func (o *GeomapBackendPointsRequestDataProjection) HasLimit() bool {
	return o != nil && o.Limit != nil
}

// SetLimit gets a reference to the given float64 and assigns it to the Limit field.
func (o *GeomapBackendPointsRequestDataProjection) SetLimit(v float64) {
	o.Limit = &v
}

// GetProjection returns the Projection field value.
func (o *GeomapBackendPointsRequestDataProjection) GetProjection() GeomapPointsProjection {
	if o == nil {
		var ret GeomapPointsProjection
		return ret
	}
	return o.Projection
}

// GetProjectionOk returns a tuple with the Projection field value
// and a boolean to check if the value has been set.
func (o *GeomapBackendPointsRequestDataProjection) GetProjectionOk() (*GeomapPointsProjection, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Projection, true
}

// SetProjection sets field value.
func (o *GeomapBackendPointsRequestDataProjection) SetProjection(v GeomapPointsProjection) {
	o.Projection = v
}

// GetQuery returns the Query field value.
func (o *GeomapBackendPointsRequestDataProjection) GetQuery() DataProjectionQuery {
	if o == nil {
		var ret DataProjectionQuery
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *GeomapBackendPointsRequestDataProjection) GetQueryOk() (*DataProjectionQuery, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *GeomapBackendPointsRequestDataProjection) SetQuery(v DataProjectionQuery) {
	o.Query = v
}

// GetRequestType returns the RequestType field value.
func (o *GeomapBackendPointsRequestDataProjection) GetRequestType() DataProjectionRequestType {
	if o == nil {
		var ret DataProjectionRequestType
		return ret
	}
	return o.RequestType
}

// GetRequestTypeOk returns a tuple with the RequestType field value
// and a boolean to check if the value has been set.
func (o *GeomapBackendPointsRequestDataProjection) GetRequestTypeOk() (*DataProjectionRequestType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RequestType, true
}

// SetRequestType sets field value.
func (o *GeomapBackendPointsRequestDataProjection) SetRequestType(v DataProjectionRequestType) {
	o.RequestType = v
}

// GetStyle returns the Style field value if set, zero value otherwise.
func (o *GeomapBackendPointsRequestDataProjection) GetStyle() RequestStyle {
	if o == nil || o.Style == nil {
		var ret RequestStyle
		return ret
	}
	return *o.Style
}

// GetStyleOk returns a tuple with the Style field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GeomapBackendPointsRequestDataProjection) GetStyleOk() (*RequestStyle, bool) {
	if o == nil || o.Style == nil {
		return nil, false
	}
	return o.Style, true
}

// HasStyle returns a boolean if a field has been set.
func (o *GeomapBackendPointsRequestDataProjection) HasStyle() bool {
	return o != nil && o.Style != nil
}

// SetStyle gets a reference to the given RequestStyle and assigns it to the Style field.
func (o *GeomapBackendPointsRequestDataProjection) SetStyle(v RequestStyle) {
	o.Style = &v
}

// GetTextFormats returns the TextFormats field value if set, zero value otherwise.
func (o *GeomapBackendPointsRequestDataProjection) GetTextFormats() []TextFormattingRule {
	if o == nil || o.TextFormats == nil {
		var ret []TextFormattingRule
		return ret
	}
	return o.TextFormats
}

// GetTextFormatsOk returns a tuple with the TextFormats field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GeomapBackendPointsRequestDataProjection) GetTextFormatsOk() (*[]TextFormattingRule, bool) {
	if o == nil || o.TextFormats == nil {
		return nil, false
	}
	return &o.TextFormats, true
}

// HasTextFormats returns a boolean if a field has been set.
func (o *GeomapBackendPointsRequestDataProjection) HasTextFormats() bool {
	return o != nil && o.TextFormats != nil
}

// SetTextFormats gets a reference to the given []TextFormattingRule and assigns it to the TextFormats field.
func (o *GeomapBackendPointsRequestDataProjection) SetTextFormats(v []TextFormattingRule) {
	o.TextFormats = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GeomapBackendPointsRequestDataProjection) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ConditionalFormats != nil {
		toSerialize["conditional_formats"] = o.ConditionalFormats
	}
	if o.Limit != nil {
		toSerialize["limit"] = o.Limit
	}
	toSerialize["projection"] = o.Projection
	toSerialize["query"] = o.Query
	toSerialize["request_type"] = o.RequestType
	if o.Style != nil {
		toSerialize["style"] = o.Style
	}
	if o.TextFormats != nil {
		toSerialize["text_formats"] = o.TextFormats
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GeomapBackendPointsRequestDataProjection) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ConditionalFormats []ThresholdFormattingRule  `json:"conditional_formats,omitempty"`
		Limit              *float64                   `json:"limit,omitempty"`
		Projection         *GeomapPointsProjection    `json:"projection"`
		Query              *DataProjectionQuery       `json:"query"`
		RequestType        *DataProjectionRequestType `json:"request_type"`
		Style              *RequestStyle              `json:"style,omitempty"`
		TextFormats        []TextFormattingRule       `json:"text_formats,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Projection == nil {
		return fmt.Errorf("required field projection missing")
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if all.RequestType == nil {
		return fmt.Errorf("required field request_type missing")
	}

	hasInvalidField := false
	o.ConditionalFormats = all.ConditionalFormats
	o.Limit = all.Limit
	if all.Projection.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Projection = *all.Projection
	o.Query = *all.Query
	if !all.RequestType.IsValid() {
		hasInvalidField = true
	} else {
		o.RequestType = *all.RequestType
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
