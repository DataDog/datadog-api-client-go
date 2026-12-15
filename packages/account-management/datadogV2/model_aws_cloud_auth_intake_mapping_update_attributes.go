// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AWSCloudAuthIntakeMappingUpdateAttributes Attributes to update on an AWS cloud authentication intake mapping. At least one attribute must be provided.
type AWSCloudAuthIntakeMappingUpdateAttributes struct {
	// AWS caller ARN pattern allowed to authenticate for telemetry submission. ARN syntax and AWS integration membership are validated by the server. For an assumed role, use the STS assumed-role ARN with a trailing /* wildcard to match its sessions.
	ArnPattern *string `json:"arn_pattern,omitempty"`
	// Workload capabilities enabled on the intake mapping. Supported values are `par_enrollment` (Private Action Runner enrollment; adding or removing it requires the `on_prem_runner_write` permission in addition to the permission to edit the mapping) and `remote_config` (ordinary Agent Remote Configuration, distinct from Remote Configuration Secrets; adding or removing it requires the permission to edit the mapping only). Private Action Runner requires Remote Configuration, so include `remote_config` when enabling `par_enrollment`. Removing a capability stops new workload token issuance for that capability once observed, while already-issued workload tokens for that capability remain valid until expiry (up to 5 minutes). If you omit this field when you create a mapping, no capabilities are enabled. The API rejects unknown and duplicate values.
	Capabilities []string `json:"capabilities,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewAWSCloudAuthIntakeMappingUpdateAttributes instantiates a new AWSCloudAuthIntakeMappingUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAWSCloudAuthIntakeMappingUpdateAttributes() *AWSCloudAuthIntakeMappingUpdateAttributes {
	this := AWSCloudAuthIntakeMappingUpdateAttributes{}
	return &this
}

// NewAWSCloudAuthIntakeMappingUpdateAttributesWithDefaults instantiates a new AWSCloudAuthIntakeMappingUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAWSCloudAuthIntakeMappingUpdateAttributesWithDefaults() *AWSCloudAuthIntakeMappingUpdateAttributes {
	this := AWSCloudAuthIntakeMappingUpdateAttributes{}
	return &this
}

// GetArnPattern returns the ArnPattern field value if set, zero value otherwise.
func (o *AWSCloudAuthIntakeMappingUpdateAttributes) GetArnPattern() string {
	if o == nil || o.ArnPattern == nil {
		var ret string
		return ret
	}
	return *o.ArnPattern
}

// GetArnPatternOk returns a tuple with the ArnPattern field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AWSCloudAuthIntakeMappingUpdateAttributes) GetArnPatternOk() (*string, bool) {
	if o == nil || o.ArnPattern == nil {
		return nil, false
	}
	return o.ArnPattern, true
}

// HasArnPattern returns a boolean if a field has been set.
func (o *AWSCloudAuthIntakeMappingUpdateAttributes) HasArnPattern() bool {
	return o != nil && o.ArnPattern != nil
}

// SetArnPattern gets a reference to the given string and assigns it to the ArnPattern field.
func (o *AWSCloudAuthIntakeMappingUpdateAttributes) SetArnPattern(v string) {
	o.ArnPattern = &v
}

// GetCapabilities returns the Capabilities field value if set, zero value otherwise.
func (o *AWSCloudAuthIntakeMappingUpdateAttributes) GetCapabilities() []string {
	if o == nil || o.Capabilities == nil {
		var ret []string
		return ret
	}
	return o.Capabilities
}

// GetCapabilitiesOk returns a tuple with the Capabilities field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AWSCloudAuthIntakeMappingUpdateAttributes) GetCapabilitiesOk() (*[]string, bool) {
	if o == nil || o.Capabilities == nil {
		return nil, false
	}
	return &o.Capabilities, true
}

// HasCapabilities returns a boolean if a field has been set.
func (o *AWSCloudAuthIntakeMappingUpdateAttributes) HasCapabilities() bool {
	return o != nil && o.Capabilities != nil
}

// SetCapabilities gets a reference to the given []string and assigns it to the Capabilities field.
func (o *AWSCloudAuthIntakeMappingUpdateAttributes) SetCapabilities(v []string) {
	o.Capabilities = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AWSCloudAuthIntakeMappingUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ArnPattern != nil {
		toSerialize["arn_pattern"] = o.ArnPattern
	}
	if o.Capabilities != nil {
		toSerialize["capabilities"] = o.Capabilities
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AWSCloudAuthIntakeMappingUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ArnPattern   *string  `json:"arn_pattern,omitempty"`
		Capabilities []string `json:"capabilities,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	o.ArnPattern = all.ArnPattern
	o.Capabilities = all.Capabilities

	return nil
}
