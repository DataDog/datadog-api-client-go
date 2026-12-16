// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FleetConfigPolicyV2TargetPackage A target APM package and version managed by a configuration policy.
type FleetConfigPolicyV2TargetPackage struct {
	// Package name starting with the case-sensitive prefix `datadog-apm`.
	Name string `json:"name"`
	// Target package version or major/minor version alias.
	Version string `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFleetConfigPolicyV2TargetPackage instantiates a new FleetConfigPolicyV2TargetPackage object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFleetConfigPolicyV2TargetPackage(name string, version string) *FleetConfigPolicyV2TargetPackage {
	this := FleetConfigPolicyV2TargetPackage{}
	this.Name = name
	this.Version = version
	return &this
}

// NewFleetConfigPolicyV2TargetPackageWithDefaults instantiates a new FleetConfigPolicyV2TargetPackage object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFleetConfigPolicyV2TargetPackageWithDefaults() *FleetConfigPolicyV2TargetPackage {
	this := FleetConfigPolicyV2TargetPackage{}
	return &this
}

// GetName returns the Name field value.
func (o *FleetConfigPolicyV2TargetPackage) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2TargetPackage) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *FleetConfigPolicyV2TargetPackage) SetName(v string) {
	o.Name = v
}

// GetVersion returns the Version field value.
func (o *FleetConfigPolicyV2TargetPackage) GetVersion() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2TargetPackage) GetVersionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *FleetConfigPolicyV2TargetPackage) SetVersion(v string) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FleetConfigPolicyV2TargetPackage) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["name"] = o.Name
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FleetConfigPolicyV2TargetPackage) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Name    *string `json:"name"`
		Version *string `json:"version"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"name", "version"})
	} else {
		return err
	}
	o.Name = *all.Name
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
