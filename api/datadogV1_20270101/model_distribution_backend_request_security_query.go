// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DistributionBackendRequestSecurityQuery Distribution Backend Request Security Query.
type DistributionBackendRequestSecurityQuery struct {
	// Log Query Definition.
	SecurityQuery LogQueryDefinition `json:"security_query"`
	// Request Style.
	Style *RequestStyle `json:"style,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewDistributionBackendRequestSecurityQuery instantiates a new DistributionBackendRequestSecurityQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDistributionBackendRequestSecurityQuery(securityQuery LogQueryDefinition) *DistributionBackendRequestSecurityQuery {
	this := DistributionBackendRequestSecurityQuery{}
	this.SecurityQuery = securityQuery
	return &this
}

// NewDistributionBackendRequestSecurityQueryWithDefaults instantiates a new DistributionBackendRequestSecurityQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDistributionBackendRequestSecurityQueryWithDefaults() *DistributionBackendRequestSecurityQuery {
	this := DistributionBackendRequestSecurityQuery{}
	return &this
}

// GetSecurityQuery returns the SecurityQuery field value.
func (o *DistributionBackendRequestSecurityQuery) GetSecurityQuery() LogQueryDefinition {
	if o == nil {
		var ret LogQueryDefinition
		return ret
	}
	return o.SecurityQuery
}

// GetSecurityQueryOk returns a tuple with the SecurityQuery field value
// and a boolean to check if the value has been set.
func (o *DistributionBackendRequestSecurityQuery) GetSecurityQueryOk() (*LogQueryDefinition, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SecurityQuery, true
}

// SetSecurityQuery sets field value.
func (o *DistributionBackendRequestSecurityQuery) SetSecurityQuery(v LogQueryDefinition) {
	o.SecurityQuery = v
}

// GetStyle returns the Style field value if set, zero value otherwise.
func (o *DistributionBackendRequestSecurityQuery) GetStyle() RequestStyle {
	if o == nil || o.Style == nil {
		var ret RequestStyle
		return ret
	}
	return *o.Style
}

// GetStyleOk returns a tuple with the Style field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DistributionBackendRequestSecurityQuery) GetStyleOk() (*RequestStyle, bool) {
	if o == nil || o.Style == nil {
		return nil, false
	}
	return o.Style, true
}

// HasStyle returns a boolean if a field has been set.
func (o *DistributionBackendRequestSecurityQuery) HasStyle() bool {
	return o != nil && o.Style != nil
}

// SetStyle gets a reference to the given RequestStyle and assigns it to the Style field.
func (o *DistributionBackendRequestSecurityQuery) SetStyle(v RequestStyle) {
	o.Style = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o DistributionBackendRequestSecurityQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["security_query"] = o.SecurityQuery
	if o.Style != nil {
		toSerialize["style"] = o.Style
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DistributionBackendRequestSecurityQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		SecurityQuery *LogQueryDefinition `json:"security_query"`
		Style         *RequestStyle       `json:"style,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.SecurityQuery == nil {
		return fmt.Errorf("required field security_query missing")
	}

	hasInvalidField := false
	if all.SecurityQuery.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.SecurityQuery = *all.SecurityQuery
	if all.Style != nil && all.Style.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Style = all.Style

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
