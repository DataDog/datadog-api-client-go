// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGroupingSettings Signal grouping configuration for Bits Security Analyst investigations.
type SecurityAgentGroupingSettings struct {
	// Ordered list of selected Cloud SIEM signal grouping strategies (at most 1).
	Strategies []SecurityAgentGroupingStrategy `json:"strategies"`
	// Schema version for grouping settings.
	Version SecurityAgentGroupingSettingsVersion `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentGroupingSettings instantiates a new SecurityAgentGroupingSettings object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentGroupingSettings(strategies []SecurityAgentGroupingStrategy, version SecurityAgentGroupingSettingsVersion) *SecurityAgentGroupingSettings {
	this := SecurityAgentGroupingSettings{}
	this.Strategies = strategies
	this.Version = version
	return &this
}

// NewSecurityAgentGroupingSettingsWithDefaults instantiates a new SecurityAgentGroupingSettings object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentGroupingSettingsWithDefaults() *SecurityAgentGroupingSettings {
	this := SecurityAgentGroupingSettings{}
	return &this
}

// GetStrategies returns the Strategies field value.
func (o *SecurityAgentGroupingSettings) GetStrategies() []SecurityAgentGroupingStrategy {
	if o == nil {
		var ret []SecurityAgentGroupingStrategy
		return ret
	}
	return o.Strategies
}

// GetStrategiesOk returns a tuple with the Strategies field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGroupingSettings) GetStrategiesOk() (*[]SecurityAgentGroupingStrategy, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Strategies, true
}

// SetStrategies sets field value.
func (o *SecurityAgentGroupingSettings) SetStrategies(v []SecurityAgentGroupingStrategy) {
	o.Strategies = v
}

// GetVersion returns the Version field value.
func (o *SecurityAgentGroupingSettings) GetVersion() SecurityAgentGroupingSettingsVersion {
	if o == nil {
		var ret SecurityAgentGroupingSettingsVersion
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGroupingSettings) GetVersionOk() (*SecurityAgentGroupingSettingsVersion, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SecurityAgentGroupingSettings) SetVersion(v SecurityAgentGroupingSettingsVersion) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentGroupingSettings) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["strategies"] = o.Strategies
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentGroupingSettings) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Strategies *[]SecurityAgentGroupingStrategy      `json:"strategies"`
		Version    *SecurityAgentGroupingSettingsVersion `json:"version"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Strategies == nil {
		return fmt.Errorf("required field strategies missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"strategies", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Strategies = *all.Strategies
	if !all.Version.IsValid() {
		hasInvalidField = true
	} else {
		o.Version = *all.Version
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
