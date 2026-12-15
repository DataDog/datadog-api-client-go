// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricTagAggregationRuleMeta Tag aggregation rule metadata.
type MetricTagAggregationRuleMeta struct {
	// Percentage of Agents with the latest rule.
	AgentCoveragePercent int64 `json:"agent_coverage_percent"`
	// Number of Agents with the latest rule.
	AgentsWithLatestRuleCount int64 `json:"agents_with_latest_rule_count"`
	// Agent deployment failure information.
	DeploymentFailure MetricTagAggregationRuleDeploymentFailure `json:"deployment_failure"`
	// Deployment status of the rule to the Agents.
	// - `deployed`: every Agent applied the latest version of the rule.
	// - `in_progress`: the rule changed less than 5 minutes ago and some Agents haven't applied it yet.
	// - `partially_deployed`: some Agents still hadn't applied the rule 5 minutes after it changed.
	// - `unknown`: the deployment status couldn't be retrieved.
	DeploymentStatus MetricTagAggregationRuleDeploymentStatus `json:"deployment_status"`
	// Pagination information.
	Page MetricTagAggregationRulePagination `json:"page"`
	// Name of the tag aggregation rule.
	RuleName string `json:"rule_name"`
	// Total number of Agents.
	TotalAgentCount int64 `json:"total_agent_count"`
	// Handle of the user who last updated the rule.
	UpdatedBy string `json:"updated_by"`
	// When the rule was last updated in Unix seconds.
	UpdatedTimestamp int64 `json:"updated_timestamp"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricTagAggregationRuleMeta instantiates a new MetricTagAggregationRuleMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricTagAggregationRuleMeta(agentCoveragePercent int64, agentsWithLatestRuleCount int64, deploymentFailure MetricTagAggregationRuleDeploymentFailure, deploymentStatus MetricTagAggregationRuleDeploymentStatus, page MetricTagAggregationRulePagination, ruleName string, totalAgentCount int64, updatedBy string, updatedTimestamp int64) *MetricTagAggregationRuleMeta {
	this := MetricTagAggregationRuleMeta{}
	this.AgentCoveragePercent = agentCoveragePercent
	this.AgentsWithLatestRuleCount = agentsWithLatestRuleCount
	this.DeploymentFailure = deploymentFailure
	this.DeploymentStatus = deploymentStatus
	this.Page = page
	this.RuleName = ruleName
	this.TotalAgentCount = totalAgentCount
	this.UpdatedBy = updatedBy
	this.UpdatedTimestamp = updatedTimestamp
	return &this
}

// NewMetricTagAggregationRuleMetaWithDefaults instantiates a new MetricTagAggregationRuleMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricTagAggregationRuleMetaWithDefaults() *MetricTagAggregationRuleMeta {
	this := MetricTagAggregationRuleMeta{}
	return &this
}

// GetAgentCoveragePercent returns the AgentCoveragePercent field value.
func (o *MetricTagAggregationRuleMeta) GetAgentCoveragePercent() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.AgentCoveragePercent
}

// GetAgentCoveragePercentOk returns a tuple with the AgentCoveragePercent field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMeta) GetAgentCoveragePercentOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AgentCoveragePercent, true
}

// SetAgentCoveragePercent sets field value.
func (o *MetricTagAggregationRuleMeta) SetAgentCoveragePercent(v int64) {
	o.AgentCoveragePercent = v
}

// GetAgentsWithLatestRuleCount returns the AgentsWithLatestRuleCount field value.
func (o *MetricTagAggregationRuleMeta) GetAgentsWithLatestRuleCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.AgentsWithLatestRuleCount
}

// GetAgentsWithLatestRuleCountOk returns a tuple with the AgentsWithLatestRuleCount field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMeta) GetAgentsWithLatestRuleCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AgentsWithLatestRuleCount, true
}

// SetAgentsWithLatestRuleCount sets field value.
func (o *MetricTagAggregationRuleMeta) SetAgentsWithLatestRuleCount(v int64) {
	o.AgentsWithLatestRuleCount = v
}

// GetDeploymentFailure returns the DeploymentFailure field value.
func (o *MetricTagAggregationRuleMeta) GetDeploymentFailure() MetricTagAggregationRuleDeploymentFailure {
	if o == nil {
		var ret MetricTagAggregationRuleDeploymentFailure
		return ret
	}
	return o.DeploymentFailure
}

// GetDeploymentFailureOk returns a tuple with the DeploymentFailure field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMeta) GetDeploymentFailureOk() (*MetricTagAggregationRuleDeploymentFailure, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DeploymentFailure, true
}

// SetDeploymentFailure sets field value.
func (o *MetricTagAggregationRuleMeta) SetDeploymentFailure(v MetricTagAggregationRuleDeploymentFailure) {
	o.DeploymentFailure = v
}

// GetDeploymentStatus returns the DeploymentStatus field value.
func (o *MetricTagAggregationRuleMeta) GetDeploymentStatus() MetricTagAggregationRuleDeploymentStatus {
	if o == nil {
		var ret MetricTagAggregationRuleDeploymentStatus
		return ret
	}
	return o.DeploymentStatus
}

// GetDeploymentStatusOk returns a tuple with the DeploymentStatus field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMeta) GetDeploymentStatusOk() (*MetricTagAggregationRuleDeploymentStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DeploymentStatus, true
}

// SetDeploymentStatus sets field value.
func (o *MetricTagAggregationRuleMeta) SetDeploymentStatus(v MetricTagAggregationRuleDeploymentStatus) {
	o.DeploymentStatus = v
}

// GetPage returns the Page field value.
func (o *MetricTagAggregationRuleMeta) GetPage() MetricTagAggregationRulePagination {
	if o == nil {
		var ret MetricTagAggregationRulePagination
		return ret
	}
	return o.Page
}

// GetPageOk returns a tuple with the Page field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMeta) GetPageOk() (*MetricTagAggregationRulePagination, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Page, true
}

// SetPage sets field value.
func (o *MetricTagAggregationRuleMeta) SetPage(v MetricTagAggregationRulePagination) {
	o.Page = v
}

// GetRuleName returns the RuleName field value.
func (o *MetricTagAggregationRuleMeta) GetRuleName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RuleName
}

// GetRuleNameOk returns a tuple with the RuleName field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMeta) GetRuleNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleName, true
}

// SetRuleName sets field value.
func (o *MetricTagAggregationRuleMeta) SetRuleName(v string) {
	o.RuleName = v
}

// GetTotalAgentCount returns the TotalAgentCount field value.
func (o *MetricTagAggregationRuleMeta) GetTotalAgentCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.TotalAgentCount
}

// GetTotalAgentCountOk returns a tuple with the TotalAgentCount field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMeta) GetTotalAgentCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TotalAgentCount, true
}

// SetTotalAgentCount sets field value.
func (o *MetricTagAggregationRuleMeta) SetTotalAgentCount(v int64) {
	o.TotalAgentCount = v
}

// GetUpdatedBy returns the UpdatedBy field value.
func (o *MetricTagAggregationRuleMeta) GetUpdatedBy() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.UpdatedBy
}

// GetUpdatedByOk returns a tuple with the UpdatedBy field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMeta) GetUpdatedByOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedBy, true
}

// SetUpdatedBy sets field value.
func (o *MetricTagAggregationRuleMeta) SetUpdatedBy(v string) {
	o.UpdatedBy = v
}

// GetUpdatedTimestamp returns the UpdatedTimestamp field value.
func (o *MetricTagAggregationRuleMeta) GetUpdatedTimestamp() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.UpdatedTimestamp
}

// GetUpdatedTimestampOk returns a tuple with the UpdatedTimestamp field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleMeta) GetUpdatedTimestampOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedTimestamp, true
}

// SetUpdatedTimestamp sets field value.
func (o *MetricTagAggregationRuleMeta) SetUpdatedTimestamp(v int64) {
	o.UpdatedTimestamp = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricTagAggregationRuleMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["agent_coverage_percent"] = o.AgentCoveragePercent
	toSerialize["agents_with_latest_rule_count"] = o.AgentsWithLatestRuleCount
	toSerialize["deployment_failure"] = o.DeploymentFailure
	toSerialize["deployment_status"] = o.DeploymentStatus
	toSerialize["page"] = o.Page
	toSerialize["rule_name"] = o.RuleName
	toSerialize["total_agent_count"] = o.TotalAgentCount
	toSerialize["updated_by"] = o.UpdatedBy
	toSerialize["updated_timestamp"] = o.UpdatedTimestamp

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricTagAggregationRuleMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AgentCoveragePercent      *int64                                     `json:"agent_coverage_percent"`
		AgentsWithLatestRuleCount *int64                                     `json:"agents_with_latest_rule_count"`
		DeploymentFailure         *MetricTagAggregationRuleDeploymentFailure `json:"deployment_failure"`
		DeploymentStatus          *MetricTagAggregationRuleDeploymentStatus  `json:"deployment_status"`
		Page                      *MetricTagAggregationRulePagination        `json:"page"`
		RuleName                  *string                                    `json:"rule_name"`
		TotalAgentCount           *int64                                     `json:"total_agent_count"`
		UpdatedBy                 *string                                    `json:"updated_by"`
		UpdatedTimestamp          *int64                                     `json:"updated_timestamp"`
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
	if all.Page == nil {
		return fmt.Errorf("required field page missing")
	}
	if all.RuleName == nil {
		return fmt.Errorf("required field rule_name missing")
	}
	if all.TotalAgentCount == nil {
		return fmt.Errorf("required field total_agent_count missing")
	}
	if all.UpdatedBy == nil {
		return fmt.Errorf("required field updated_by missing")
	}
	if all.UpdatedTimestamp == nil {
		return fmt.Errorf("required field updated_timestamp missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"agent_coverage_percent", "agents_with_latest_rule_count", "deployment_failure", "deployment_status", "page", "rule_name", "total_agent_count", "updated_by", "updated_timestamp"})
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
	if !all.DeploymentStatus.IsValid() {
		hasInvalidField = true
	} else {
		o.DeploymentStatus = *all.DeploymentStatus
	}
	if all.Page.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Page = *all.Page
	o.RuleName = *all.RuleName
	o.TotalAgentCount = *all.TotalAgentCount
	o.UpdatedBy = *all.UpdatedBy
	o.UpdatedTimestamp = *all.UpdatedTimestamp

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
