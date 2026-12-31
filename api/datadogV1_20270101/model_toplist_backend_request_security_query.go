// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ToplistBackendRequestSecurityQuery Toplist Backend Request Security Query.
type ToplistBackendRequestSecurityQuery struct {
	// Conditional formatting rules.
	ConditionalFormats []ThresholdFormattingRule `json:"conditional_formats,omitempty"`
	// Log Query Definition.
	SecurityQuery LogQueryDefinition `json:"security_query"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewToplistBackendRequestSecurityQuery instantiates a new ToplistBackendRequestSecurityQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewToplistBackendRequestSecurityQuery(securityQuery LogQueryDefinition) *ToplistBackendRequestSecurityQuery {
	this := ToplistBackendRequestSecurityQuery{}
	this.SecurityQuery = securityQuery
	return &this
}

// NewToplistBackendRequestSecurityQueryWithDefaults instantiates a new ToplistBackendRequestSecurityQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewToplistBackendRequestSecurityQueryWithDefaults() *ToplistBackendRequestSecurityQuery {
	this := ToplistBackendRequestSecurityQuery{}
	return &this
}

// GetConditionalFormats returns the ConditionalFormats field value if set, zero value otherwise.
func (o *ToplistBackendRequestSecurityQuery) GetConditionalFormats() []ThresholdFormattingRule {
	if o == nil || o.ConditionalFormats == nil {
		var ret []ThresholdFormattingRule
		return ret
	}
	return o.ConditionalFormats
}

// GetConditionalFormatsOk returns a tuple with the ConditionalFormats field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ToplistBackendRequestSecurityQuery) GetConditionalFormatsOk() (*[]ThresholdFormattingRule, bool) {
	if o == nil || o.ConditionalFormats == nil {
		return nil, false
	}
	return &o.ConditionalFormats, true
}

// HasConditionalFormats returns a boolean if a field has been set.
func (o *ToplistBackendRequestSecurityQuery) HasConditionalFormats() bool {
	return o != nil && o.ConditionalFormats != nil
}

// SetConditionalFormats gets a reference to the given []ThresholdFormattingRule and assigns it to the ConditionalFormats field.
func (o *ToplistBackendRequestSecurityQuery) SetConditionalFormats(v []ThresholdFormattingRule) {
	o.ConditionalFormats = v
}

// GetSecurityQuery returns the SecurityQuery field value.
func (o *ToplistBackendRequestSecurityQuery) GetSecurityQuery() LogQueryDefinition {
	if o == nil {
		var ret LogQueryDefinition
		return ret
	}
	return o.SecurityQuery
}

// GetSecurityQueryOk returns a tuple with the SecurityQuery field value
// and a boolean to check if the value has been set.
func (o *ToplistBackendRequestSecurityQuery) GetSecurityQueryOk() (*LogQueryDefinition, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SecurityQuery, true
}

// SetSecurityQuery sets field value.
func (o *ToplistBackendRequestSecurityQuery) SetSecurityQuery(v LogQueryDefinition) {
	o.SecurityQuery = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ToplistBackendRequestSecurityQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ConditionalFormats != nil {
		toSerialize["conditional_formats"] = o.ConditionalFormats
	}
	toSerialize["security_query"] = o.SecurityQuery
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ToplistBackendRequestSecurityQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ConditionalFormats []ThresholdFormattingRule `json:"conditional_formats,omitempty"`
		SecurityQuery      *LogQueryDefinition       `json:"security_query"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.SecurityQuery == nil {
		return fmt.Errorf("required field security_query missing")
	}

	hasInvalidField := false
	o.ConditionalFormats = all.ConditionalFormats
	if all.SecurityQuery.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.SecurityQuery = *all.SecurityQuery

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
