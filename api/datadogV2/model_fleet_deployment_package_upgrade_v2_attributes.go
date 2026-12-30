// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FleetDeploymentPackageUpgradeV2Attributes Attributes for creating a new v2 package upgrade deployment.
type FleetDeploymentPackageUpgradeV2Attributes struct {
	// Set to `true` to validate the target packages and versions against the catalog
	// and resolve target hosts without creating or starting a deployment. At runtime,
	// dry-run requests return HTTP 200 with `data.id` set to `"dry-run"` and the
	// validation result in `data.attributes.dry_run`.
	DryRun *bool `json:"dry_run,omitempty"`
	// Query used to filter and select target hosts for the deployment. Uses the Datadog query syntax.
	FilterQuery string `json:"filter_query"`
	// List of packages and their target versions to deploy to the selected hosts.
	TargetPackages []FleetDeploymentPackage `json:"target_packages"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFleetDeploymentPackageUpgradeV2Attributes instantiates a new FleetDeploymentPackageUpgradeV2Attributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFleetDeploymentPackageUpgradeV2Attributes(filterQuery string, targetPackages []FleetDeploymentPackage) *FleetDeploymentPackageUpgradeV2Attributes {
	this := FleetDeploymentPackageUpgradeV2Attributes{}
	this.FilterQuery = filterQuery
	this.TargetPackages = targetPackages
	return &this
}

// NewFleetDeploymentPackageUpgradeV2AttributesWithDefaults instantiates a new FleetDeploymentPackageUpgradeV2Attributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFleetDeploymentPackageUpgradeV2AttributesWithDefaults() *FleetDeploymentPackageUpgradeV2Attributes {
	this := FleetDeploymentPackageUpgradeV2Attributes{}
	return &this
}

// GetDryRun returns the DryRun field value if set, zero value otherwise.
func (o *FleetDeploymentPackageUpgradeV2Attributes) GetDryRun() bool {
	if o == nil || o.DryRun == nil {
		var ret bool
		return ret
	}
	return *o.DryRun
}

// GetDryRunOk returns a tuple with the DryRun field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetDeploymentPackageUpgradeV2Attributes) GetDryRunOk() (*bool, bool) {
	if o == nil || o.DryRun == nil {
		return nil, false
	}
	return o.DryRun, true
}

// HasDryRun returns a boolean if a field has been set.
func (o *FleetDeploymentPackageUpgradeV2Attributes) HasDryRun() bool {
	return o != nil && o.DryRun != nil
}

// SetDryRun gets a reference to the given bool and assigns it to the DryRun field.
func (o *FleetDeploymentPackageUpgradeV2Attributes) SetDryRun(v bool) {
	o.DryRun = &v
}

// GetFilterQuery returns the FilterQuery field value.
func (o *FleetDeploymentPackageUpgradeV2Attributes) GetFilterQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.FilterQuery
}

// GetFilterQueryOk returns a tuple with the FilterQuery field value
// and a boolean to check if the value has been set.
func (o *FleetDeploymentPackageUpgradeV2Attributes) GetFilterQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FilterQuery, true
}

// SetFilterQuery sets field value.
func (o *FleetDeploymentPackageUpgradeV2Attributes) SetFilterQuery(v string) {
	o.FilterQuery = v
}

// GetTargetPackages returns the TargetPackages field value.
func (o *FleetDeploymentPackageUpgradeV2Attributes) GetTargetPackages() []FleetDeploymentPackage {
	if o == nil {
		var ret []FleetDeploymentPackage
		return ret
	}
	return o.TargetPackages
}

// GetTargetPackagesOk returns a tuple with the TargetPackages field value
// and a boolean to check if the value has been set.
func (o *FleetDeploymentPackageUpgradeV2Attributes) GetTargetPackagesOk() (*[]FleetDeploymentPackage, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TargetPackages, true
}

// SetTargetPackages sets field value.
func (o *FleetDeploymentPackageUpgradeV2Attributes) SetTargetPackages(v []FleetDeploymentPackage) {
	o.TargetPackages = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FleetDeploymentPackageUpgradeV2Attributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.DryRun != nil {
		toSerialize["dry_run"] = o.DryRun
	}
	toSerialize["filter_query"] = o.FilterQuery
	toSerialize["target_packages"] = o.TargetPackages

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FleetDeploymentPackageUpgradeV2Attributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DryRun         *bool                     `json:"dry_run,omitempty"`
		FilterQuery    *string                   `json:"filter_query"`
		TargetPackages *[]FleetDeploymentPackage `json:"target_packages"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.FilterQuery == nil {
		return fmt.Errorf("required field filter_query missing")
	}
	if all.TargetPackages == nil {
		return fmt.Errorf("required field target_packages missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"dry_run", "filter_query", "target_packages"})
	} else {
		return err
	}
	o.DryRun = all.DryRun
	o.FilterQuery = *all.FilterQuery
	o.TargetPackages = *all.TargetPackages

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
