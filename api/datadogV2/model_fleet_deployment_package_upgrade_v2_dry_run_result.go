// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FleetDeploymentPackageUpgradeV2DryRunResult Validation result of a package upgrade deployment dry run. Populated only when
// `dry_run` is `true` on `POST /api/v2/fleet/deployments/upgrade`; absent on real
// deployments and list responses.
type FleetDeploymentPackageUpgradeV2DryRunResult struct {
	// Breakdown of ineligible host counts by reason. Only includes reasons with a
	// non-zero count. Absent from the response when no targeted host is ineligible.
	NonUpgradableByReason map[string]int64 `json:"non_upgradable_by_reason,omitempty"`
	// Number of targeted hosts that are not eligible for this package upgrade.
	NonUpgradableHosts *int64 `json:"non_upgradable_hosts,omitempty"`
	// Whether the target packages and versions passed catalog validation.
	PackagesValidated *bool `json:"packages_validated,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFleetDeploymentPackageUpgradeV2DryRunResult instantiates a new FleetDeploymentPackageUpgradeV2DryRunResult object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFleetDeploymentPackageUpgradeV2DryRunResult() *FleetDeploymentPackageUpgradeV2DryRunResult {
	this := FleetDeploymentPackageUpgradeV2DryRunResult{}
	return &this
}

// NewFleetDeploymentPackageUpgradeV2DryRunResultWithDefaults instantiates a new FleetDeploymentPackageUpgradeV2DryRunResult object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFleetDeploymentPackageUpgradeV2DryRunResultWithDefaults() *FleetDeploymentPackageUpgradeV2DryRunResult {
	this := FleetDeploymentPackageUpgradeV2DryRunResult{}
	return &this
}

// GetNonUpgradableByReason returns the NonUpgradableByReason field value if set, zero value otherwise.
func (o *FleetDeploymentPackageUpgradeV2DryRunResult) GetNonUpgradableByReason() map[string]int64 {
	if o == nil || o.NonUpgradableByReason == nil {
		var ret map[string]int64
		return ret
	}
	return o.NonUpgradableByReason
}

// GetNonUpgradableByReasonOk returns a tuple with the NonUpgradableByReason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetDeploymentPackageUpgradeV2DryRunResult) GetNonUpgradableByReasonOk() (*map[string]int64, bool) {
	if o == nil || o.NonUpgradableByReason == nil {
		return nil, false
	}
	return &o.NonUpgradableByReason, true
}

// HasNonUpgradableByReason returns a boolean if a field has been set.
func (o *FleetDeploymentPackageUpgradeV2DryRunResult) HasNonUpgradableByReason() bool {
	return o != nil && o.NonUpgradableByReason != nil
}

// SetNonUpgradableByReason gets a reference to the given map[string]int64 and assigns it to the NonUpgradableByReason field.
func (o *FleetDeploymentPackageUpgradeV2DryRunResult) SetNonUpgradableByReason(v map[string]int64) {
	o.NonUpgradableByReason = v
}

// GetNonUpgradableHosts returns the NonUpgradableHosts field value if set, zero value otherwise.
func (o *FleetDeploymentPackageUpgradeV2DryRunResult) GetNonUpgradableHosts() int64 {
	if o == nil || o.NonUpgradableHosts == nil {
		var ret int64
		return ret
	}
	return *o.NonUpgradableHosts
}

// GetNonUpgradableHostsOk returns a tuple with the NonUpgradableHosts field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetDeploymentPackageUpgradeV2DryRunResult) GetNonUpgradableHostsOk() (*int64, bool) {
	if o == nil || o.NonUpgradableHosts == nil {
		return nil, false
	}
	return o.NonUpgradableHosts, true
}

// HasNonUpgradableHosts returns a boolean if a field has been set.
func (o *FleetDeploymentPackageUpgradeV2DryRunResult) HasNonUpgradableHosts() bool {
	return o != nil && o.NonUpgradableHosts != nil
}

// SetNonUpgradableHosts gets a reference to the given int64 and assigns it to the NonUpgradableHosts field.
func (o *FleetDeploymentPackageUpgradeV2DryRunResult) SetNonUpgradableHosts(v int64) {
	o.NonUpgradableHosts = &v
}

// GetPackagesValidated returns the PackagesValidated field value if set, zero value otherwise.
func (o *FleetDeploymentPackageUpgradeV2DryRunResult) GetPackagesValidated() bool {
	if o == nil || o.PackagesValidated == nil {
		var ret bool
		return ret
	}
	return *o.PackagesValidated
}

// GetPackagesValidatedOk returns a tuple with the PackagesValidated field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetDeploymentPackageUpgradeV2DryRunResult) GetPackagesValidatedOk() (*bool, bool) {
	if o == nil || o.PackagesValidated == nil {
		return nil, false
	}
	return o.PackagesValidated, true
}

// HasPackagesValidated returns a boolean if a field has been set.
func (o *FleetDeploymentPackageUpgradeV2DryRunResult) HasPackagesValidated() bool {
	return o != nil && o.PackagesValidated != nil
}

// SetPackagesValidated gets a reference to the given bool and assigns it to the PackagesValidated field.
func (o *FleetDeploymentPackageUpgradeV2DryRunResult) SetPackagesValidated(v bool) {
	o.PackagesValidated = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o FleetDeploymentPackageUpgradeV2DryRunResult) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.NonUpgradableByReason != nil {
		toSerialize["non_upgradable_by_reason"] = o.NonUpgradableByReason
	}
	if o.NonUpgradableHosts != nil {
		toSerialize["non_upgradable_hosts"] = o.NonUpgradableHosts
	}
	if o.PackagesValidated != nil {
		toSerialize["packages_validated"] = o.PackagesValidated
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FleetDeploymentPackageUpgradeV2DryRunResult) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		NonUpgradableByReason map[string]int64 `json:"non_upgradable_by_reason,omitempty"`
		NonUpgradableHosts    *int64           `json:"non_upgradable_hosts,omitempty"`
		PackagesValidated     *bool            `json:"packages_validated,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"non_upgradable_by_reason", "non_upgradable_hosts", "packages_validated"})
	} else {
		return err
	}
	o.NonUpgradableByReason = all.NonUpgradableByReason
	o.NonUpgradableHosts = all.NonUpgradableHosts
	o.PackagesValidated = all.PackagesValidated

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
