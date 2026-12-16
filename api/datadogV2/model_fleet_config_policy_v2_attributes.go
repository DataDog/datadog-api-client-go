// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FleetConfigPolicyV2Attributes Attributes of a Fleet Automation configuration policy returned on read.
type FleetConfigPolicyV2Attributes struct {
	// JSON-encoded array of installer file operations. Extracted secrets are represented as
	// `SEC[uuid]` references, never plain text.
	ConfigOperations string `json:"config_operations"`
	// Unix timestamp in seconds when the configuration policy was created.
	CreatedAtUnix *int64 `json:"created_at_unix,omitempty"`
	// Handle of the authenticated user or service account that created the configuration policy.
	CreatedBy *string `json:"created_by,omitempty"`
	// Description of the configuration policy.
	Description string `json:"description"`
	// Summary of the latest reconciliation job for the configuration policy, or `null` if none
	// has run.
	LatestReconciliation NullableFleetConfigPolicyV2ReconciliationSummary `json:"latest_reconciliation"`
	// Human-readable name of the configuration policy.
	Name string `json:"name"`
	// Fleet host filter query. An empty string matches all hosts.
	Query string `json:"query"`
	// Lifecycle status of a configuration policy.
	Status FleetConfigPolicyV2Status `json:"status"`
	// Policy metadata tags, separate from agent configuration tags.
	Tags []string `json:"tags"`
	// Prepared APM packages managed by the configuration policy.
	TargetPackages []FleetConfigPolicyV2TargetPackage `json:"target_packages"`
	// Unix timestamp in seconds when the configuration policy was last updated.
	UpdatedAtUnix *int64 `json:"updated_at_unix,omitempty"`
	// Handle of the authenticated user or service account that last updated the configuration policy.
	UpdatedBy *string `json:"updated_by,omitempty"`
	// Server-owned version, starting at 1 and incremented on each replacement.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFleetConfigPolicyV2Attributes instantiates a new FleetConfigPolicyV2Attributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFleetConfigPolicyV2Attributes(configOperations string, description string, latestReconciliation NullableFleetConfigPolicyV2ReconciliationSummary, name string, query string, status FleetConfigPolicyV2Status, tags []string, targetPackages []FleetConfigPolicyV2TargetPackage, version int64) *FleetConfigPolicyV2Attributes {
	this := FleetConfigPolicyV2Attributes{}
	this.ConfigOperations = configOperations
	this.Description = description
	this.LatestReconciliation = latestReconciliation
	this.Name = name
	this.Query = query
	this.Status = status
	this.Tags = tags
	this.TargetPackages = targetPackages
	this.Version = version
	return &this
}

// NewFleetConfigPolicyV2AttributesWithDefaults instantiates a new FleetConfigPolicyV2Attributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFleetConfigPolicyV2AttributesWithDefaults() *FleetConfigPolicyV2Attributes {
	this := FleetConfigPolicyV2Attributes{}
	var status FleetConfigPolicyV2Status = FLEETCONFIGPOLICYV2STATUS_ACTIVE
	this.Status = status
	return &this
}

// GetConfigOperations returns the ConfigOperations field value.
func (o *FleetConfigPolicyV2Attributes) GetConfigOperations() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ConfigOperations
}

// GetConfigOperationsOk returns a tuple with the ConfigOperations field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2Attributes) GetConfigOperationsOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ConfigOperations, true
}

// SetConfigOperations sets field value.
func (o *FleetConfigPolicyV2Attributes) SetConfigOperations(v string) {
	o.ConfigOperations = v
}

// GetCreatedAtUnix returns the CreatedAtUnix field value if set, zero value otherwise.
func (o *FleetConfigPolicyV2Attributes) GetCreatedAtUnix() int64 {
	if o == nil || o.CreatedAtUnix == nil {
		var ret int64
		return ret
	}
	return *o.CreatedAtUnix
}

// GetCreatedAtUnixOk returns a tuple with the CreatedAtUnix field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2Attributes) GetCreatedAtUnixOk() (*int64, bool) {
	if o == nil || o.CreatedAtUnix == nil {
		return nil, false
	}
	return o.CreatedAtUnix, true
}

// HasCreatedAtUnix returns a boolean if a field has been set.
func (o *FleetConfigPolicyV2Attributes) HasCreatedAtUnix() bool {
	return o != nil && o.CreatedAtUnix != nil
}

// SetCreatedAtUnix gets a reference to the given int64 and assigns it to the CreatedAtUnix field.
func (o *FleetConfigPolicyV2Attributes) SetCreatedAtUnix(v int64) {
	o.CreatedAtUnix = &v
}

// GetCreatedBy returns the CreatedBy field value if set, zero value otherwise.
func (o *FleetConfigPolicyV2Attributes) GetCreatedBy() string {
	if o == nil || o.CreatedBy == nil {
		var ret string
		return ret
	}
	return *o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2Attributes) GetCreatedByOk() (*string, bool) {
	if o == nil || o.CreatedBy == nil {
		return nil, false
	}
	return o.CreatedBy, true
}

// HasCreatedBy returns a boolean if a field has been set.
func (o *FleetConfigPolicyV2Attributes) HasCreatedBy() bool {
	return o != nil && o.CreatedBy != nil
}

// SetCreatedBy gets a reference to the given string and assigns it to the CreatedBy field.
func (o *FleetConfigPolicyV2Attributes) SetCreatedBy(v string) {
	o.CreatedBy = &v
}

// GetDescription returns the Description field value.
func (o *FleetConfigPolicyV2Attributes) GetDescription() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Description
}

// GetDescriptionOk returns a tuple with the Description field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2Attributes) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Description, true
}

// SetDescription sets field value.
func (o *FleetConfigPolicyV2Attributes) SetDescription(v string) {
	o.Description = v
}

// GetLatestReconciliation returns the LatestReconciliation field value.
// If the value is explicit nil, the zero value for FleetConfigPolicyV2ReconciliationSummary will be returned.
func (o *FleetConfigPolicyV2Attributes) GetLatestReconciliation() FleetConfigPolicyV2ReconciliationSummary {
	if o == nil || o.LatestReconciliation.Get() == nil {
		var ret FleetConfigPolicyV2ReconciliationSummary
		return ret
	}
	return *o.LatestReconciliation.Get()
}

// GetLatestReconciliationOk returns a tuple with the LatestReconciliation field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FleetConfigPolicyV2Attributes) GetLatestReconciliationOk() (*FleetConfigPolicyV2ReconciliationSummary, bool) {
	if o == nil {
		return nil, false
	}
	return o.LatestReconciliation.Get(), o.LatestReconciliation.IsSet()
}

// SetLatestReconciliation sets field value.
func (o *FleetConfigPolicyV2Attributes) SetLatestReconciliation(v FleetConfigPolicyV2ReconciliationSummary) {
	o.LatestReconciliation.Set(&v)
}

// GetName returns the Name field value.
func (o *FleetConfigPolicyV2Attributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2Attributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *FleetConfigPolicyV2Attributes) SetName(v string) {
	o.Name = v
}

// GetQuery returns the Query field value.
func (o *FleetConfigPolicyV2Attributes) GetQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2Attributes) GetQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *FleetConfigPolicyV2Attributes) SetQuery(v string) {
	o.Query = v
}

// GetStatus returns the Status field value.
func (o *FleetConfigPolicyV2Attributes) GetStatus() FleetConfigPolicyV2Status {
	if o == nil {
		var ret FleetConfigPolicyV2Status
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2Attributes) GetStatusOk() (*FleetConfigPolicyV2Status, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *FleetConfigPolicyV2Attributes) SetStatus(v FleetConfigPolicyV2Status) {
	o.Status = v
}

// GetTags returns the Tags field value.
func (o *FleetConfigPolicyV2Attributes) GetTags() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2Attributes) GetTagsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Tags, true
}

// SetTags sets field value.
func (o *FleetConfigPolicyV2Attributes) SetTags(v []string) {
	o.Tags = v
}

// GetTargetPackages returns the TargetPackages field value.
func (o *FleetConfigPolicyV2Attributes) GetTargetPackages() []FleetConfigPolicyV2TargetPackage {
	if o == nil {
		var ret []FleetConfigPolicyV2TargetPackage
		return ret
	}
	return o.TargetPackages
}

// GetTargetPackagesOk returns a tuple with the TargetPackages field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2Attributes) GetTargetPackagesOk() (*[]FleetConfigPolicyV2TargetPackage, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TargetPackages, true
}

// SetTargetPackages sets field value.
func (o *FleetConfigPolicyV2Attributes) SetTargetPackages(v []FleetConfigPolicyV2TargetPackage) {
	o.TargetPackages = v
}

// GetUpdatedAtUnix returns the UpdatedAtUnix field value if set, zero value otherwise.
func (o *FleetConfigPolicyV2Attributes) GetUpdatedAtUnix() int64 {
	if o == nil || o.UpdatedAtUnix == nil {
		var ret int64
		return ret
	}
	return *o.UpdatedAtUnix
}

// GetUpdatedAtUnixOk returns a tuple with the UpdatedAtUnix field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2Attributes) GetUpdatedAtUnixOk() (*int64, bool) {
	if o == nil || o.UpdatedAtUnix == nil {
		return nil, false
	}
	return o.UpdatedAtUnix, true
}

// HasUpdatedAtUnix returns a boolean if a field has been set.
func (o *FleetConfigPolicyV2Attributes) HasUpdatedAtUnix() bool {
	return o != nil && o.UpdatedAtUnix != nil
}

// SetUpdatedAtUnix gets a reference to the given int64 and assigns it to the UpdatedAtUnix field.
func (o *FleetConfigPolicyV2Attributes) SetUpdatedAtUnix(v int64) {
	o.UpdatedAtUnix = &v
}

// GetUpdatedBy returns the UpdatedBy field value if set, zero value otherwise.
func (o *FleetConfigPolicyV2Attributes) GetUpdatedBy() string {
	if o == nil || o.UpdatedBy == nil {
		var ret string
		return ret
	}
	return *o.UpdatedBy
}

// GetUpdatedByOk returns a tuple with the UpdatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2Attributes) GetUpdatedByOk() (*string, bool) {
	if o == nil || o.UpdatedBy == nil {
		return nil, false
	}
	return o.UpdatedBy, true
}

// HasUpdatedBy returns a boolean if a field has been set.
func (o *FleetConfigPolicyV2Attributes) HasUpdatedBy() bool {
	return o != nil && o.UpdatedBy != nil
}

// SetUpdatedBy gets a reference to the given string and assigns it to the UpdatedBy field.
func (o *FleetConfigPolicyV2Attributes) SetUpdatedBy(v string) {
	o.UpdatedBy = &v
}

// GetVersion returns the Version field value.
func (o *FleetConfigPolicyV2Attributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *FleetConfigPolicyV2Attributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *FleetConfigPolicyV2Attributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FleetConfigPolicyV2Attributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["config_operations"] = o.ConfigOperations
	if o.CreatedAtUnix != nil {
		toSerialize["created_at_unix"] = o.CreatedAtUnix
	}
	if o.CreatedBy != nil {
		toSerialize["created_by"] = o.CreatedBy
	}
	toSerialize["description"] = o.Description
	toSerialize["latest_reconciliation"] = o.LatestReconciliation.Get()
	toSerialize["name"] = o.Name
	toSerialize["query"] = o.Query
	toSerialize["status"] = o.Status
	toSerialize["tags"] = o.Tags
	toSerialize["target_packages"] = o.TargetPackages
	if o.UpdatedAtUnix != nil {
		toSerialize["updated_at_unix"] = o.UpdatedAtUnix
	}
	if o.UpdatedBy != nil {
		toSerialize["updated_by"] = o.UpdatedBy
	}
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FleetConfigPolicyV2Attributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ConfigOperations     *string                                          `json:"config_operations"`
		CreatedAtUnix        *int64                                           `json:"created_at_unix,omitempty"`
		CreatedBy            *string                                          `json:"created_by,omitempty"`
		Description          *string                                          `json:"description"`
		LatestReconciliation NullableFleetConfigPolicyV2ReconciliationSummary `json:"latest_reconciliation"`
		Name                 *string                                          `json:"name"`
		Query                *string                                          `json:"query"`
		Status               *FleetConfigPolicyV2Status                       `json:"status"`
		Tags                 *[]string                                        `json:"tags"`
		TargetPackages       *[]FleetConfigPolicyV2TargetPackage              `json:"target_packages"`
		UpdatedAtUnix        *int64                                           `json:"updated_at_unix,omitempty"`
		UpdatedBy            *string                                          `json:"updated_by,omitempty"`
		Version              *int64                                           `json:"version"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ConfigOperations == nil {
		return fmt.Errorf("required field config_operations missing")
	}
	if all.Description == nil {
		return fmt.Errorf("required field description missing")
	}
	if !all.LatestReconciliation.IsSet() {
		return fmt.Errorf("required field latest_reconciliation missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.Tags == nil {
		return fmt.Errorf("required field tags missing")
	}
	if all.TargetPackages == nil {
		return fmt.Errorf("required field target_packages missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"config_operations", "created_at_unix", "created_by", "description", "latest_reconciliation", "name", "query", "status", "tags", "target_packages", "updated_at_unix", "updated_by", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ConfigOperations = *all.ConfigOperations
	o.CreatedAtUnix = all.CreatedAtUnix
	o.CreatedBy = all.CreatedBy
	o.Description = *all.Description
	o.LatestReconciliation = all.LatestReconciliation
	o.Name = *all.Name
	o.Query = *all.Query
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}
	o.Tags = *all.Tags
	o.TargetPackages = *all.TargetPackages
	o.UpdatedAtUnix = all.UpdatedAtUnix
	o.UpdatedBy = all.UpdatedBy
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
