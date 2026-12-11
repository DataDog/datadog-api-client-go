// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineClientIdentityWithInlineAllowlist Client identity checks against an allowlist defined in the pipeline.
type ObservabilityPipelineClientIdentityWithInlineAllowlist struct {
	// An allowlist of client identities. A client is allowed when any rule matches.
	Allowlist ObservabilityPipelineClientIdentityAllowlist `json:"allowlist"`
	// What happens to a client that no rule allows. `enforce` rejects the TLS handshake. `audit` accepts the client and reports that it would have been rejected.
	Mode *ObservabilityPipelineClientIdentityMode `json:"mode,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewObservabilityPipelineClientIdentityWithInlineAllowlist instantiates a new ObservabilityPipelineClientIdentityWithInlineAllowlist object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewObservabilityPipelineClientIdentityWithInlineAllowlist(allowlist ObservabilityPipelineClientIdentityAllowlist) *ObservabilityPipelineClientIdentityWithInlineAllowlist {
	this := ObservabilityPipelineClientIdentityWithInlineAllowlist{}
	this.Allowlist = allowlist
	var mode ObservabilityPipelineClientIdentityMode = OBSERVABILITYPIPELINECLIENTIDENTITYMODE_ENFORCE
	this.Mode = &mode
	return &this
}

// NewObservabilityPipelineClientIdentityWithInlineAllowlistWithDefaults instantiates a new ObservabilityPipelineClientIdentityWithInlineAllowlist object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewObservabilityPipelineClientIdentityWithInlineAllowlistWithDefaults() *ObservabilityPipelineClientIdentityWithInlineAllowlist {
	this := ObservabilityPipelineClientIdentityWithInlineAllowlist{}
	var mode ObservabilityPipelineClientIdentityMode = OBSERVABILITYPIPELINECLIENTIDENTITYMODE_ENFORCE
	this.Mode = &mode
	return &this
}

// GetAllowlist returns the Allowlist field value.
func (o *ObservabilityPipelineClientIdentityWithInlineAllowlist) GetAllowlist() ObservabilityPipelineClientIdentityAllowlist {
	if o == nil {
		var ret ObservabilityPipelineClientIdentityAllowlist
		return ret
	}
	return o.Allowlist
}

// GetAllowlistOk returns a tuple with the Allowlist field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineClientIdentityWithInlineAllowlist) GetAllowlistOk() (*ObservabilityPipelineClientIdentityAllowlist, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Allowlist, true
}

// SetAllowlist sets field value.
func (o *ObservabilityPipelineClientIdentityWithInlineAllowlist) SetAllowlist(v ObservabilityPipelineClientIdentityAllowlist) {
	o.Allowlist = v
}

// GetMode returns the Mode field value if set, zero value otherwise.
func (o *ObservabilityPipelineClientIdentityWithInlineAllowlist) GetMode() ObservabilityPipelineClientIdentityMode {
	if o == nil || o.Mode == nil {
		var ret ObservabilityPipelineClientIdentityMode
		return ret
	}
	return *o.Mode
}

// GetModeOk returns a tuple with the Mode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineClientIdentityWithInlineAllowlist) GetModeOk() (*ObservabilityPipelineClientIdentityMode, bool) {
	if o == nil || o.Mode == nil {
		return nil, false
	}
	return o.Mode, true
}

// HasMode returns a boolean if a field has been set.
func (o *ObservabilityPipelineClientIdentityWithInlineAllowlist) HasMode() bool {
	return o != nil && o.Mode != nil
}

// SetMode gets a reference to the given ObservabilityPipelineClientIdentityMode and assigns it to the Mode field.
func (o *ObservabilityPipelineClientIdentityWithInlineAllowlist) SetMode(v ObservabilityPipelineClientIdentityMode) {
	o.Mode = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ObservabilityPipelineClientIdentityWithInlineAllowlist) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["allowlist"] = o.Allowlist
	if o.Mode != nil {
		toSerialize["mode"] = o.Mode
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ObservabilityPipelineClientIdentityWithInlineAllowlist) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Allowlist *ObservabilityPipelineClientIdentityAllowlist `json:"allowlist"`
		Mode      *ObservabilityPipelineClientIdentityMode      `json:"mode,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Allowlist == nil {
		return fmt.Errorf("required field allowlist missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"allowlist", "mode"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Allowlist.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Allowlist = *all.Allowlist
	if all.Mode != nil && !all.Mode.IsValid() {
		hasInvalidField = true
	} else {
		o.Mode = all.Mode
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
