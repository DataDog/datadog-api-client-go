// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ApplicationSecurityWafCustomRuleActionParameters The parameters of the action. Required when the action is `block_request` or `redirect_request`.
type ApplicationSecurityWafCustomRuleActionParameters struct {
	// The gRPC status code to return when the WAF custom rule blocks a gRPC request. Used only with `block_request`.
	GrpcStatusCode *int64 `json:"grpc_status_code,omitempty"`
	// The location to redirect to when the WAF custom rule triggers. Used only with `redirect_request`,
	// where it is required. Must be a path starting with `/` or an `http` or `https` URL.
	Location *string `json:"location,omitempty"`
	// The status code to return when the WAF custom rule triggers.
	// With `redirect_request`, it must be 301, 302, 303, or 307.
	StatusCode *int64 `json:"status_code,omitempty"`
	// The type of the blocking response body. Used only with `block_request`. Tracers support `auto`,
	// `html`, and `json`.
	Type *string `json:"type,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityWafCustomRuleActionParameters instantiates a new ApplicationSecurityWafCustomRuleActionParameters object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityWafCustomRuleActionParameters() *ApplicationSecurityWafCustomRuleActionParameters {
	this := ApplicationSecurityWafCustomRuleActionParameters{}
	var statusCode int64 = 403
	this.StatusCode = &statusCode
	return &this
}

// NewApplicationSecurityWafCustomRuleActionParametersWithDefaults instantiates a new ApplicationSecurityWafCustomRuleActionParameters object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityWafCustomRuleActionParametersWithDefaults() *ApplicationSecurityWafCustomRuleActionParameters {
	this := ApplicationSecurityWafCustomRuleActionParameters{}
	var statusCode int64 = 403
	this.StatusCode = &statusCode
	return &this
}

// GetGrpcStatusCode returns the GrpcStatusCode field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleActionParameters) GetGrpcStatusCode() int64 {
	if o == nil || o.GrpcStatusCode == nil {
		var ret int64
		return ret
	}
	return *o.GrpcStatusCode
}

// GetGrpcStatusCodeOk returns a tuple with the GrpcStatusCode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleActionParameters) GetGrpcStatusCodeOk() (*int64, bool) {
	if o == nil || o.GrpcStatusCode == nil {
		return nil, false
	}
	return o.GrpcStatusCode, true
}

// HasGrpcStatusCode returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleActionParameters) HasGrpcStatusCode() bool {
	return o != nil && o.GrpcStatusCode != nil
}

// SetGrpcStatusCode gets a reference to the given int64 and assigns it to the GrpcStatusCode field.
func (o *ApplicationSecurityWafCustomRuleActionParameters) SetGrpcStatusCode(v int64) {
	o.GrpcStatusCode = &v
}

// GetLocation returns the Location field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleActionParameters) GetLocation() string {
	if o == nil || o.Location == nil {
		var ret string
		return ret
	}
	return *o.Location
}

// GetLocationOk returns a tuple with the Location field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleActionParameters) GetLocationOk() (*string, bool) {
	if o == nil || o.Location == nil {
		return nil, false
	}
	return o.Location, true
}

// HasLocation returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleActionParameters) HasLocation() bool {
	return o != nil && o.Location != nil
}

// SetLocation gets a reference to the given string and assigns it to the Location field.
func (o *ApplicationSecurityWafCustomRuleActionParameters) SetLocation(v string) {
	o.Location = &v
}

// GetStatusCode returns the StatusCode field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleActionParameters) GetStatusCode() int64 {
	if o == nil || o.StatusCode == nil {
		var ret int64
		return ret
	}
	return *o.StatusCode
}

// GetStatusCodeOk returns a tuple with the StatusCode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleActionParameters) GetStatusCodeOk() (*int64, bool) {
	if o == nil || o.StatusCode == nil {
		return nil, false
	}
	return o.StatusCode, true
}

// HasStatusCode returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleActionParameters) HasStatusCode() bool {
	return o != nil && o.StatusCode != nil
}

// SetStatusCode gets a reference to the given int64 and assigns it to the StatusCode field.
func (o *ApplicationSecurityWafCustomRuleActionParameters) SetStatusCode(v int64) {
	o.StatusCode = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleActionParameters) GetType() string {
	if o == nil || o.Type == nil {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleActionParameters) GetTypeOk() (*string, bool) {
	if o == nil || o.Type == nil {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleActionParameters) HasType() bool {
	return o != nil && o.Type != nil
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *ApplicationSecurityWafCustomRuleActionParameters) SetType(v string) {
	o.Type = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityWafCustomRuleActionParameters) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.GrpcStatusCode != nil {
		toSerialize["grpc_status_code"] = o.GrpcStatusCode
	}
	if o.Location != nil {
		toSerialize["location"] = o.Location
	}
	if o.StatusCode != nil {
		toSerialize["status_code"] = o.StatusCode
	}
	if o.Type != nil {
		toSerialize["type"] = o.Type
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ApplicationSecurityWafCustomRuleActionParameters) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		GrpcStatusCode *int64  `json:"grpc_status_code,omitempty"`
		Location       *string `json:"location,omitempty"`
		StatusCode     *int64  `json:"status_code,omitempty"`
		Type           *string `json:"type,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"grpc_status_code", "location", "status_code", "type"})
	} else {
		return err
	}
	o.GrpcStatusCode = all.GrpcStatusCode
	o.Location = all.Location
	o.StatusCode = all.StatusCode
	o.Type = all.Type

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
