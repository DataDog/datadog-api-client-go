// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FleetConfigPolicyV2UpdateAttributes Full set of mutable attributes for replacing a configuration policy. Omitted optional fields
// reset to their defaults.
type FleetConfigPolicyV2UpdateAttributes struct {
	// JSON string encoding a non-empty array of installer file operations (`delete`,
	// `merge-patch` with an object `patch`, or `jq` with an object `arguments` and a
	// canonical add-tag, delete-tag, or replace-tag `transform`). Retain `SEC[uuid]`
	// references from the current policy version at their secret fields, or supply new plain
	// text values to extract. Foreign, stale, or misplaced references and `RES[...]` restore
	// placeholders return `400`; external `ENC[...]` handles are preserved.
	ConfigOperations string `json:"config_operations"`
	// Policy description. Omitting this field clears the stored description.
	Description *string `json:"description,omitempty"`
	// Non-empty, non-whitespace human-readable name for the configuration policy.
	Name string `json:"name"`
	// Fleet host filter query. Omitting this field resets the query to match all hosts.
	Query *string `json:"query,omitempty"`
	// Lifecycle status of a configuration policy.
	Status *FleetConfigPolicyV2Status `json:"status,omitempty"`
	// Policy metadata tags, separate from agent configuration tags. Omitted or `null` values
	// clear the stored tags.
	Tags datadog.NullableList[string] `json:"tags,omitempty"`
	// APM packages with names starting with the case-sensitive prefix `datadog-apm`. Omitted
	// or `null` values clear the stored list. Non-injector packages require a version
	// available in the organization's catalog; library major/minor aliases are preserved.
	// Explicit `datadog-apm-inject` entries are stripped, and the latest available injector is
	// selected automatically when an APM library is present.
	TargetPackages []FleetConfigPolicyV2TargetPackage `json:"target_packages,omitempty"`
	// Optional positive integer optimistic concurrency precondition. A stale value returns
	// `409` before reading secrets or saving. Omit for unconditional replacement.
	Version *int64 `json:"version,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFleetConfigPolicyV2UpdateAttributes instantiates a new FleetConfigPolicyV2UpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFleetConfigPolicyV2UpdateAttributes(configOperations string, name string) *FleetConfigPolicyV2UpdateAttributes {
	this := FleetConfigPolicyV2UpdateAttributes{}
	this.ConfigOperations = configOperations
	this.Name = name
	var status FleetConfigPolicyV2Status = FLEETCONFIGPOLICYV2STATUS_ACTIVE
	this.Status = &status
	return &this
}

// NewFleetConfigPolicyV2UpdateAttributesWithDefaults instantiates a new FleetConfigPolicyV2UpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFleetConfigPolicyV2UpdateAttributesWithDefaults() *FleetConfigPolicyV2UpdateAttributes {
	this := FleetConfigPolicyV2UpdateAttributes{}
	var status FleetConfigPolicyV2Status = FLEETCONFIGPOLICYV2STATUS_ACTIVE
	this.Status = &status
	return &this
}

// GetConfigOperations returns the ConfigOperations field value.
func (o *FleetConfigPolicyV2UpdateAttributes) GetConfigOperations() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ConfigOperations
}

// GetConfigOperationsOk returns a tuple with the ConfigOperations field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2UpdateAttributes) GetConfigOperationsOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ConfigOperations, true
}

// SetConfigOperations sets field value.
func (o *FleetConfigPolicyV2UpdateAttributes) SetConfigOperations(v string) {
	o.ConfigOperations = v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *FleetConfigPolicyV2UpdateAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2UpdateAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *FleetConfigPolicyV2UpdateAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *FleetConfigPolicyV2UpdateAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetName returns the Name field value.
func (o *FleetConfigPolicyV2UpdateAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2UpdateAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *FleetConfigPolicyV2UpdateAttributes) SetName(v string) {
	o.Name = v
}

// GetQuery returns the Query field value if set, zero value otherwise.
func (o *FleetConfigPolicyV2UpdateAttributes) GetQuery() string {
	if o == nil || o.Query == nil {
		var ret string
		return ret
	}
	return *o.Query
}

// GetQueryOk returns a tuple with the Query field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2UpdateAttributes) GetQueryOk() (*string, bool) {
	if o == nil || o.Query == nil {
		return nil, false
	}
	return o.Query, true
}

// HasQuery returns a boolean if a field has been set.
func (o *FleetConfigPolicyV2UpdateAttributes) HasQuery() bool {
	return o != nil && o.Query != nil
}

// SetQuery gets a reference to the given string and assigns it to the Query field.
func (o *FleetConfigPolicyV2UpdateAttributes) SetQuery(v string) {
	o.Query = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *FleetConfigPolicyV2UpdateAttributes) GetStatus() FleetConfigPolicyV2Status {
	if o == nil || o.Status == nil {
		var ret FleetConfigPolicyV2Status
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2UpdateAttributes) GetStatusOk() (*FleetConfigPolicyV2Status, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *FleetConfigPolicyV2UpdateAttributes) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given FleetConfigPolicyV2Status and assigns it to the Status field.
func (o *FleetConfigPolicyV2UpdateAttributes) SetStatus(v FleetConfigPolicyV2Status) {
	o.Status = &v
}

// GetTags returns the Tags field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *FleetConfigPolicyV2UpdateAttributes) GetTags() []string {
	if o == nil || o.Tags.Get() == nil {
		var ret []string
		return ret
	}
	return *o.Tags.Get()
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FleetConfigPolicyV2UpdateAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Tags.Get(), o.Tags.IsSet()
}

// HasTags returns a boolean if a field has been set.
func (o *FleetConfigPolicyV2UpdateAttributes) HasTags() bool {
	return o != nil && o.Tags.IsSet()
}

// SetTags gets a reference to the given datadog.NullableList[string] and assigns it to the Tags field.
func (o *FleetConfigPolicyV2UpdateAttributes) SetTags(v []string) {
	o.Tags.Set(&v)
}

// SetTagsNil sets the value for Tags to be an explicit nil.
func (o *FleetConfigPolicyV2UpdateAttributes) SetTagsNil() {
	o.Tags.Set(nil)
}

// UnsetTags ensures that no value is present for Tags, not even an explicit nil.
func (o *FleetConfigPolicyV2UpdateAttributes) UnsetTags() {
	o.Tags.Unset()
}

// GetTargetPackages returns the TargetPackages field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *FleetConfigPolicyV2UpdateAttributes) GetTargetPackages() []FleetConfigPolicyV2TargetPackage {
	if o == nil {
		var ret []FleetConfigPolicyV2TargetPackage
		return ret
	}
	return o.TargetPackages
}

// GetTargetPackagesOk returns a tuple with the TargetPackages field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FleetConfigPolicyV2UpdateAttributes) GetTargetPackagesOk() (*[]FleetConfigPolicyV2TargetPackage, bool) {
	if o == nil || o.TargetPackages == nil {
		return nil, false
	}
	return &o.TargetPackages, true
}

// HasTargetPackages returns a boolean if a field has been set.
func (o *FleetConfigPolicyV2UpdateAttributes) HasTargetPackages() bool {
	return o != nil && o.TargetPackages != nil
}

// SetTargetPackages gets a reference to the given []FleetConfigPolicyV2TargetPackage and assigns it to the TargetPackages field.
func (o *FleetConfigPolicyV2UpdateAttributes) SetTargetPackages(v []FleetConfigPolicyV2TargetPackage) {
	o.TargetPackages = v
}

// GetVersion returns the Version field value if set, zero value otherwise.
func (o *FleetConfigPolicyV2UpdateAttributes) GetVersion() int64 {
	if o == nil || o.Version == nil {
		var ret int64
		return ret
	}
	return *o.Version
}

// GetVersionOk returns a tuple with the Version field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2UpdateAttributes) GetVersionOk() (*int64, bool) {
	if o == nil || o.Version == nil {
		return nil, false
	}
	return o.Version, true
}

// HasVersion returns a boolean if a field has been set.
func (o *FleetConfigPolicyV2UpdateAttributes) HasVersion() bool {
	return o != nil && o.Version != nil
}

// SetVersion gets a reference to the given int64 and assigns it to the Version field.
func (o *FleetConfigPolicyV2UpdateAttributes) SetVersion(v int64) {
	o.Version = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o FleetConfigPolicyV2UpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["config_operations"] = o.ConfigOperations
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	toSerialize["name"] = o.Name
	if o.Query != nil {
		toSerialize["query"] = o.Query
	}
	if o.Status != nil {
		toSerialize["status"] = o.Status
	}
	if o.Tags.IsSet() {
		toSerialize["tags"] = o.Tags.Get()
	}
	if o.TargetPackages != nil {
		toSerialize["target_packages"] = o.TargetPackages
	}
	if o.Version != nil {
		toSerialize["version"] = o.Version
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FleetConfigPolicyV2UpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ConfigOperations *string                            `json:"config_operations"`
		Description      *string                            `json:"description,omitempty"`
		Name             *string                            `json:"name"`
		Query            *string                            `json:"query,omitempty"`
		Status           *FleetConfigPolicyV2Status         `json:"status,omitempty"`
		Tags             datadog.NullableList[string]       `json:"tags,omitempty"`
		TargetPackages   []FleetConfigPolicyV2TargetPackage `json:"target_packages,omitempty"`
		Version          *int64                             `json:"version,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ConfigOperations == nil {
		return fmt.Errorf("required field config_operations missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"config_operations", "description", "name", "query", "status", "tags", "target_packages", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ConfigOperations = *all.ConfigOperations
	o.Description = all.Description
	o.Name = *all.Name
	o.Query = all.Query
	if all.Status != nil && !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = all.Status
	}
	o.Tags = all.Tags
	o.TargetPackages = all.TargetPackages
	o.Version = all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
