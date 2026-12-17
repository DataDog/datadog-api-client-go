// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineClientIdentityWithAllowlistFile Client identity checks against an allowlist file.
type ObservabilityPipelineClientIdentityWithAllowlistFile struct {
	// Path to an allowlist file, relative to the `config` subdirectory of the Worker's data directory. The Worker reloads the file when it changes. Must not contain parent directory (`..`) references.
	AllowlistFile string `json:"allowlist_file"`
	// What happens to a client that no rule allows. `enforce` rejects the TLS handshake. `audit` accepts the client and reports that it would have been rejected.
	Mode *ObservabilityPipelineClientIdentityMode `json:"mode,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewObservabilityPipelineClientIdentityWithAllowlistFile instantiates a new ObservabilityPipelineClientIdentityWithAllowlistFile object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewObservabilityPipelineClientIdentityWithAllowlistFile(allowlistFile string) *ObservabilityPipelineClientIdentityWithAllowlistFile {
	this := ObservabilityPipelineClientIdentityWithAllowlistFile{}
	this.AllowlistFile = allowlistFile
	var mode ObservabilityPipelineClientIdentityMode = OBSERVABILITYPIPELINECLIENTIDENTITYMODE_ENFORCE
	this.Mode = &mode
	return &this
}

// NewObservabilityPipelineClientIdentityWithAllowlistFileWithDefaults instantiates a new ObservabilityPipelineClientIdentityWithAllowlistFile object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewObservabilityPipelineClientIdentityWithAllowlistFileWithDefaults() *ObservabilityPipelineClientIdentityWithAllowlistFile {
	this := ObservabilityPipelineClientIdentityWithAllowlistFile{}
	var mode ObservabilityPipelineClientIdentityMode = OBSERVABILITYPIPELINECLIENTIDENTITYMODE_ENFORCE
	this.Mode = &mode
	return &this
}

// GetAllowlistFile returns the AllowlistFile field value.
func (o *ObservabilityPipelineClientIdentityWithAllowlistFile) GetAllowlistFile() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.AllowlistFile
}

// GetAllowlistFileOk returns a tuple with the AllowlistFile field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineClientIdentityWithAllowlistFile) GetAllowlistFileOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AllowlistFile, true
}

// SetAllowlistFile sets field value.
func (o *ObservabilityPipelineClientIdentityWithAllowlistFile) SetAllowlistFile(v string) {
	o.AllowlistFile = v
}

// GetMode returns the Mode field value if set, zero value otherwise.
func (o *ObservabilityPipelineClientIdentityWithAllowlistFile) GetMode() ObservabilityPipelineClientIdentityMode {
	if o == nil || o.Mode == nil {
		var ret ObservabilityPipelineClientIdentityMode
		return ret
	}
	return *o.Mode
}

// GetModeOk returns a tuple with the Mode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineClientIdentityWithAllowlistFile) GetModeOk() (*ObservabilityPipelineClientIdentityMode, bool) {
	if o == nil || o.Mode == nil {
		return nil, false
	}
	return o.Mode, true
}

// HasMode returns a boolean if a field has been set.
func (o *ObservabilityPipelineClientIdentityWithAllowlistFile) HasMode() bool {
	return o != nil && o.Mode != nil
}

// SetMode gets a reference to the given ObservabilityPipelineClientIdentityMode and assigns it to the Mode field.
func (o *ObservabilityPipelineClientIdentityWithAllowlistFile) SetMode(v ObservabilityPipelineClientIdentityMode) {
	o.Mode = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ObservabilityPipelineClientIdentityWithAllowlistFile) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["allowlist_file"] = o.AllowlistFile
	if o.Mode != nil {
		toSerialize["mode"] = o.Mode
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ObservabilityPipelineClientIdentityWithAllowlistFile) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AllowlistFile *string                                  `json:"allowlist_file"`
		Mode          *ObservabilityPipelineClientIdentityMode `json:"mode,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.AllowlistFile == nil {
		return fmt.Errorf("required field allowlist_file missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"allowlist_file", "mode"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AllowlistFile = *all.AllowlistFile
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
