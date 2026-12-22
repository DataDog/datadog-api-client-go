// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricAgentFilteringRuleSummaryAttributes Attributes of an Agent filtering rule summary.
type MetricAgentFilteringRuleSummaryAttributes struct {
	// Number of configured entries of all four entry types (metric names; prefixes; except prefixes; except metric names). Configured entries and not expanded matches; equals the single-rule meta.page.total_filtered_count without filters or search.
	Count int64 `json:"count"`
	// Deployment status of the Agent rule.
	DeploymentStatus string `json:"deployment_status"`
	// Where the rule is enforced: `agent` or `server`.
	Enforcement string `json:"enforcement"`
	// Time the rule was last modified.
	ModifiedAt time.Time `json:"modified_at"`
	// Handle of the user who last modified the rule.
	ModifiedByHandle datadog.NullableString `json:"modified_by_handle"`
	// Name of the filtering rule.
	Name string `json:"name"`
	// Version of the filtering rule.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricAgentFilteringRuleSummaryAttributes instantiates a new MetricAgentFilteringRuleSummaryAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricAgentFilteringRuleSummaryAttributes(count int64, deploymentStatus string, enforcement string, modifiedAt time.Time, modifiedByHandle datadog.NullableString, name string, version int64) *MetricAgentFilteringRuleSummaryAttributes {
	this := MetricAgentFilteringRuleSummaryAttributes{}
	this.Count = count
	this.DeploymentStatus = deploymentStatus
	this.Enforcement = enforcement
	this.ModifiedAt = modifiedAt
	this.ModifiedByHandle = modifiedByHandle
	this.Name = name
	this.Version = version
	return &this
}

// NewMetricAgentFilteringRuleSummaryAttributesWithDefaults instantiates a new MetricAgentFilteringRuleSummaryAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricAgentFilteringRuleSummaryAttributesWithDefaults() *MetricAgentFilteringRuleSummaryAttributes {
	this := MetricAgentFilteringRuleSummaryAttributes{}
	return &this
}

// GetCount returns the Count field value.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Count
}

// GetCountOk returns a tuple with the Count field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Count, true
}

// SetCount sets field value.
func (o *MetricAgentFilteringRuleSummaryAttributes) SetCount(v int64) {
	o.Count = v
}

// GetDeploymentStatus returns the DeploymentStatus field value.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetDeploymentStatus() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.DeploymentStatus
}

// GetDeploymentStatusOk returns a tuple with the DeploymentStatus field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetDeploymentStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DeploymentStatus, true
}

// SetDeploymentStatus sets field value.
func (o *MetricAgentFilteringRuleSummaryAttributes) SetDeploymentStatus(v string) {
	o.DeploymentStatus = v
}

// GetEnforcement returns the Enforcement field value.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetEnforcement() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Enforcement
}

// GetEnforcementOk returns a tuple with the Enforcement field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetEnforcementOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enforcement, true
}

// SetEnforcement sets field value.
func (o *MetricAgentFilteringRuleSummaryAttributes) SetEnforcement(v string) {
	o.Enforcement = v
}

// GetModifiedAt returns the ModifiedAt field value.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetModifiedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModifiedAt, true
}

// SetModifiedAt sets field value.
func (o *MetricAgentFilteringRuleSummaryAttributes) SetModifiedAt(v time.Time) {
	o.ModifiedAt = v
}

// GetModifiedByHandle returns the ModifiedByHandle field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetModifiedByHandle() string {
	if o == nil || o.ModifiedByHandle.Get() == nil {
		var ret string
		return ret
	}
	return *o.ModifiedByHandle.Get()
}

// GetModifiedByHandleOk returns a tuple with the ModifiedByHandle field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetModifiedByHandleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ModifiedByHandle.Get(), o.ModifiedByHandle.IsSet()
}

// SetModifiedByHandle sets field value.
func (o *MetricAgentFilteringRuleSummaryAttributes) SetModifiedByHandle(v string) {
	o.ModifiedByHandle.Set(&v)
}

// GetName returns the Name field value.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *MetricAgentFilteringRuleSummaryAttributes) SetName(v string) {
	o.Name = v
}

// GetVersion returns the Version field value.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleSummaryAttributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *MetricAgentFilteringRuleSummaryAttributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricAgentFilteringRuleSummaryAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["count"] = o.Count
	toSerialize["deployment_status"] = o.DeploymentStatus
	toSerialize["enforcement"] = o.Enforcement
	if o.ModifiedAt.Nanosecond() == 0 {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["modified_by_handle"] = o.ModifiedByHandle.Get()
	toSerialize["name"] = o.Name
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricAgentFilteringRuleSummaryAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Count            *int64                 `json:"count"`
		DeploymentStatus *string                `json:"deployment_status"`
		Enforcement      *string                `json:"enforcement"`
		ModifiedAt       *time.Time             `json:"modified_at"`
		ModifiedByHandle datadog.NullableString `json:"modified_by_handle"`
		Name             *string                `json:"name"`
		Version          *int64                 `json:"version"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Count == nil {
		return fmt.Errorf("required field count missing")
	}
	if all.DeploymentStatus == nil {
		return fmt.Errorf("required field deployment_status missing")
	}
	if all.Enforcement == nil {
		return fmt.Errorf("required field enforcement missing")
	}
	if all.ModifiedAt == nil {
		return fmt.Errorf("required field modified_at missing")
	}
	if !all.ModifiedByHandle.IsSet() {
		return fmt.Errorf("required field modified_by_handle missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"count", "deployment_status", "enforcement", "modified_at", "modified_by_handle", "name", "version"})
	} else {
		return err
	}
	o.Count = *all.Count
	o.DeploymentStatus = *all.DeploymentStatus
	o.Enforcement = *all.Enforcement
	o.ModifiedAt = *all.ModifiedAt
	o.ModifiedByHandle = all.ModifiedByHandle
	o.Name = *all.Name
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
