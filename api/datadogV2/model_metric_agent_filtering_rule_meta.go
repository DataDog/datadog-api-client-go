// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricAgentFilteringRuleMeta Agent filtering rule metadata.
type MetricAgentFilteringRuleMeta struct {
	// Percentage of Agents with the latest rule.
	AgentCoveragePercent int64 `json:"agent_coverage_percent"`
	// Number of Agents with the latest rule.
	AgentsWithLatestRuleCount int64 `json:"agents_with_latest_rule_count"`
	// Agent deployment failure information.
	DeploymentFailure MetricAgentFilteringDeploymentFailure `json:"deployment_failure"`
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
	// Pagination information.
	Page MetricFilteringPagination `json:"page"`
	// Total number of Agents.
	TotalAgentCount int64 `json:"total_agent_count"`
	// Version of the filtering rule.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricAgentFilteringRuleMeta instantiates a new MetricAgentFilteringRuleMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricAgentFilteringRuleMeta(agentCoveragePercent int64, agentsWithLatestRuleCount int64, deploymentFailure MetricAgentFilteringDeploymentFailure, deploymentStatus string, enforcement string, modifiedAt time.Time, modifiedByHandle datadog.NullableString, name string, page MetricFilteringPagination, totalAgentCount int64, version int64) *MetricAgentFilteringRuleMeta {
	this := MetricAgentFilteringRuleMeta{}
	this.AgentCoveragePercent = agentCoveragePercent
	this.AgentsWithLatestRuleCount = agentsWithLatestRuleCount
	this.DeploymentFailure = deploymentFailure
	this.DeploymentStatus = deploymentStatus
	this.Enforcement = enforcement
	this.ModifiedAt = modifiedAt
	this.ModifiedByHandle = modifiedByHandle
	this.Name = name
	this.Page = page
	this.TotalAgentCount = totalAgentCount
	this.Version = version
	return &this
}

// NewMetricAgentFilteringRuleMetaWithDefaults instantiates a new MetricAgentFilteringRuleMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricAgentFilteringRuleMetaWithDefaults() *MetricAgentFilteringRuleMeta {
	this := MetricAgentFilteringRuleMeta{}
	return &this
}

// GetAgentCoveragePercent returns the AgentCoveragePercent field value.
func (o *MetricAgentFilteringRuleMeta) GetAgentCoveragePercent() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.AgentCoveragePercent
}

// GetAgentCoveragePercentOk returns a tuple with the AgentCoveragePercent field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleMeta) GetAgentCoveragePercentOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AgentCoveragePercent, true
}

// SetAgentCoveragePercent sets field value.
func (o *MetricAgentFilteringRuleMeta) SetAgentCoveragePercent(v int64) {
	o.AgentCoveragePercent = v
}

// GetAgentsWithLatestRuleCount returns the AgentsWithLatestRuleCount field value.
func (o *MetricAgentFilteringRuleMeta) GetAgentsWithLatestRuleCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.AgentsWithLatestRuleCount
}

// GetAgentsWithLatestRuleCountOk returns a tuple with the AgentsWithLatestRuleCount field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleMeta) GetAgentsWithLatestRuleCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AgentsWithLatestRuleCount, true
}

// SetAgentsWithLatestRuleCount sets field value.
func (o *MetricAgentFilteringRuleMeta) SetAgentsWithLatestRuleCount(v int64) {
	o.AgentsWithLatestRuleCount = v
}

// GetDeploymentFailure returns the DeploymentFailure field value.
func (o *MetricAgentFilteringRuleMeta) GetDeploymentFailure() MetricAgentFilteringDeploymentFailure {
	if o == nil {
		var ret MetricAgentFilteringDeploymentFailure
		return ret
	}
	return o.DeploymentFailure
}

// GetDeploymentFailureOk returns a tuple with the DeploymentFailure field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleMeta) GetDeploymentFailureOk() (*MetricAgentFilteringDeploymentFailure, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DeploymentFailure, true
}

// SetDeploymentFailure sets field value.
func (o *MetricAgentFilteringRuleMeta) SetDeploymentFailure(v MetricAgentFilteringDeploymentFailure) {
	o.DeploymentFailure = v
}

// GetDeploymentStatus returns the DeploymentStatus field value.
func (o *MetricAgentFilteringRuleMeta) GetDeploymentStatus() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.DeploymentStatus
}

// GetDeploymentStatusOk returns a tuple with the DeploymentStatus field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleMeta) GetDeploymentStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DeploymentStatus, true
}

// SetDeploymentStatus sets field value.
func (o *MetricAgentFilteringRuleMeta) SetDeploymentStatus(v string) {
	o.DeploymentStatus = v
}

// GetEnforcement returns the Enforcement field value.
func (o *MetricAgentFilteringRuleMeta) GetEnforcement() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Enforcement
}

// GetEnforcementOk returns a tuple with the Enforcement field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleMeta) GetEnforcementOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enforcement, true
}

// SetEnforcement sets field value.
func (o *MetricAgentFilteringRuleMeta) SetEnforcement(v string) {
	o.Enforcement = v
}

// GetModifiedAt returns the ModifiedAt field value.
func (o *MetricAgentFilteringRuleMeta) GetModifiedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleMeta) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModifiedAt, true
}

// SetModifiedAt sets field value.
func (o *MetricAgentFilteringRuleMeta) SetModifiedAt(v time.Time) {
	o.ModifiedAt = v
}

// GetModifiedByHandle returns the ModifiedByHandle field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *MetricAgentFilteringRuleMeta) GetModifiedByHandle() string {
	if o == nil || o.ModifiedByHandle.Get() == nil {
		var ret string
		return ret
	}
	return *o.ModifiedByHandle.Get()
}

// GetModifiedByHandleOk returns a tuple with the ModifiedByHandle field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *MetricAgentFilteringRuleMeta) GetModifiedByHandleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ModifiedByHandle.Get(), o.ModifiedByHandle.IsSet()
}

// SetModifiedByHandle sets field value.
func (o *MetricAgentFilteringRuleMeta) SetModifiedByHandle(v string) {
	o.ModifiedByHandle.Set(&v)
}

// GetName returns the Name field value.
func (o *MetricAgentFilteringRuleMeta) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleMeta) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *MetricAgentFilteringRuleMeta) SetName(v string) {
	o.Name = v
}

// GetPage returns the Page field value.
func (o *MetricAgentFilteringRuleMeta) GetPage() MetricFilteringPagination {
	if o == nil {
		var ret MetricFilteringPagination
		return ret
	}
	return o.Page
}

// GetPageOk returns a tuple with the Page field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleMeta) GetPageOk() (*MetricFilteringPagination, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Page, true
}

// SetPage sets field value.
func (o *MetricAgentFilteringRuleMeta) SetPage(v MetricFilteringPagination) {
	o.Page = v
}

// GetTotalAgentCount returns the TotalAgentCount field value.
func (o *MetricAgentFilteringRuleMeta) GetTotalAgentCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.TotalAgentCount
}

// GetTotalAgentCountOk returns a tuple with the TotalAgentCount field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleMeta) GetTotalAgentCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TotalAgentCount, true
}

// SetTotalAgentCount sets field value.
func (o *MetricAgentFilteringRuleMeta) SetTotalAgentCount(v int64) {
	o.TotalAgentCount = v
}

// GetVersion returns the Version field value.
func (o *MetricAgentFilteringRuleMeta) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleMeta) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *MetricAgentFilteringRuleMeta) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricAgentFilteringRuleMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["agent_coverage_percent"] = o.AgentCoveragePercent
	toSerialize["agents_with_latest_rule_count"] = o.AgentsWithLatestRuleCount
	toSerialize["deployment_failure"] = o.DeploymentFailure
	toSerialize["deployment_status"] = o.DeploymentStatus
	toSerialize["enforcement"] = o.Enforcement
	if o.ModifiedAt.Nanosecond() == 0 {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["modified_by_handle"] = o.ModifiedByHandle.Get()
	toSerialize["name"] = o.Name
	toSerialize["page"] = o.Page
	toSerialize["total_agent_count"] = o.TotalAgentCount
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricAgentFilteringRuleMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AgentCoveragePercent      *int64                                 `json:"agent_coverage_percent"`
		AgentsWithLatestRuleCount *int64                                 `json:"agents_with_latest_rule_count"`
		DeploymentFailure         *MetricAgentFilteringDeploymentFailure `json:"deployment_failure"`
		DeploymentStatus          *string                                `json:"deployment_status"`
		Enforcement               *string                                `json:"enforcement"`
		ModifiedAt                *time.Time                             `json:"modified_at"`
		ModifiedByHandle          datadog.NullableString                 `json:"modified_by_handle"`
		Name                      *string                                `json:"name"`
		Page                      *MetricFilteringPagination             `json:"page"`
		TotalAgentCount           *int64                                 `json:"total_agent_count"`
		Version                   *int64                                 `json:"version"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.AgentCoveragePercent == nil {
		return fmt.Errorf("required field agent_coverage_percent missing")
	}
	if all.AgentsWithLatestRuleCount == nil {
		return fmt.Errorf("required field agents_with_latest_rule_count missing")
	}
	if all.DeploymentFailure == nil {
		return fmt.Errorf("required field deployment_failure missing")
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
	if all.Page == nil {
		return fmt.Errorf("required field page missing")
	}
	if all.TotalAgentCount == nil {
		return fmt.Errorf("required field total_agent_count missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"agent_coverage_percent", "agents_with_latest_rule_count", "deployment_failure", "deployment_status", "enforcement", "modified_at", "modified_by_handle", "name", "page", "total_agent_count", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AgentCoveragePercent = *all.AgentCoveragePercent
	o.AgentsWithLatestRuleCount = *all.AgentsWithLatestRuleCount
	if all.DeploymentFailure.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.DeploymentFailure = *all.DeploymentFailure
	o.DeploymentStatus = *all.DeploymentStatus
	o.Enforcement = *all.Enforcement
	o.ModifiedAt = *all.ModifiedAt
	o.ModifiedByHandle = all.ModifiedByHandle
	o.Name = *all.Name
	if all.Page.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Page = *all.Page
	o.TotalAgentCount = *all.TotalAgentCount
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
