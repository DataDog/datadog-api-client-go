// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricTagAggregationRuleSummaryAttributes Attributes of a tag aggregation rule summary.
type MetricTagAggregationRuleSummaryAttributes struct {
	// Number of metrics in the rule. Zero when an update removed every metric.
	Count int64 `json:"count"`
	// Deployment status of the rule to the Agents.
	// - `deployed`: every Agent applied the latest version of the rule.
	// - `in_progress`: the rule changed less than 5 minutes ago and some Agents haven't applied it yet.
	// - `partially_deployed`: some Agents still hadn't applied the rule 5 minutes after it changed.
	// - `unknown`: the deployment status couldn't be retrieved.
	DeploymentStatus MetricTagAggregationRuleDeploymentStatus `json:"deployment_status"`
	// Name of the tag aggregation rule.
	RuleName string `json:"rule_name"`
	// Handle of the user who last updated the rule.
	UpdatedBy string `json:"updated_by"`
	// When the rule was last updated in Unix seconds.
	UpdatedTimestamp int64 `json:"updated_timestamp"`
	// Version of the tag aggregation rule.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricTagAggregationRuleSummaryAttributes instantiates a new MetricTagAggregationRuleSummaryAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricTagAggregationRuleSummaryAttributes(count int64, deploymentStatus MetricTagAggregationRuleDeploymentStatus, ruleName string, updatedBy string, updatedTimestamp int64, version int64) *MetricTagAggregationRuleSummaryAttributes {
	this := MetricTagAggregationRuleSummaryAttributes{}
	this.Count = count
	this.DeploymentStatus = deploymentStatus
	this.RuleName = ruleName
	this.UpdatedBy = updatedBy
	this.UpdatedTimestamp = updatedTimestamp
	this.Version = version
	return &this
}

// NewMetricTagAggregationRuleSummaryAttributesWithDefaults instantiates a new MetricTagAggregationRuleSummaryAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricTagAggregationRuleSummaryAttributesWithDefaults() *MetricTagAggregationRuleSummaryAttributes {
	this := MetricTagAggregationRuleSummaryAttributes{}
	return &this
}

// GetCount returns the Count field value.
func (o *MetricTagAggregationRuleSummaryAttributes) GetCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Count
}

// GetCountOk returns a tuple with the Count field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleSummaryAttributes) GetCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Count, true
}

// SetCount sets field value.
func (o *MetricTagAggregationRuleSummaryAttributes) SetCount(v int64) {
	o.Count = v
}

// GetDeploymentStatus returns the DeploymentStatus field value.
func (o *MetricTagAggregationRuleSummaryAttributes) GetDeploymentStatus() MetricTagAggregationRuleDeploymentStatus {
	if o == nil {
		var ret MetricTagAggregationRuleDeploymentStatus
		return ret
	}
	return o.DeploymentStatus
}

// GetDeploymentStatusOk returns a tuple with the DeploymentStatus field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleSummaryAttributes) GetDeploymentStatusOk() (*MetricTagAggregationRuleDeploymentStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DeploymentStatus, true
}

// SetDeploymentStatus sets field value.
func (o *MetricTagAggregationRuleSummaryAttributes) SetDeploymentStatus(v MetricTagAggregationRuleDeploymentStatus) {
	o.DeploymentStatus = v
}

// GetRuleName returns the RuleName field value.
func (o *MetricTagAggregationRuleSummaryAttributes) GetRuleName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RuleName
}

// GetRuleNameOk returns a tuple with the RuleName field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleSummaryAttributes) GetRuleNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleName, true
}

// SetRuleName sets field value.
func (o *MetricTagAggregationRuleSummaryAttributes) SetRuleName(v string) {
	o.RuleName = v
}

// GetUpdatedBy returns the UpdatedBy field value.
func (o *MetricTagAggregationRuleSummaryAttributes) GetUpdatedBy() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.UpdatedBy
}

// GetUpdatedByOk returns a tuple with the UpdatedBy field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleSummaryAttributes) GetUpdatedByOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedBy, true
}

// SetUpdatedBy sets field value.
func (o *MetricTagAggregationRuleSummaryAttributes) SetUpdatedBy(v string) {
	o.UpdatedBy = v
}

// GetUpdatedTimestamp returns the UpdatedTimestamp field value.
func (o *MetricTagAggregationRuleSummaryAttributes) GetUpdatedTimestamp() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.UpdatedTimestamp
}

// GetUpdatedTimestampOk returns a tuple with the UpdatedTimestamp field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleSummaryAttributes) GetUpdatedTimestampOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedTimestamp, true
}

// SetUpdatedTimestamp sets field value.
func (o *MetricTagAggregationRuleSummaryAttributes) SetUpdatedTimestamp(v int64) {
	o.UpdatedTimestamp = v
}

// GetVersion returns the Version field value.
func (o *MetricTagAggregationRuleSummaryAttributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleSummaryAttributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *MetricTagAggregationRuleSummaryAttributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricTagAggregationRuleSummaryAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["count"] = o.Count
	toSerialize["deployment_status"] = o.DeploymentStatus
	toSerialize["rule_name"] = o.RuleName
	toSerialize["updated_by"] = o.UpdatedBy
	toSerialize["updated_timestamp"] = o.UpdatedTimestamp
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricTagAggregationRuleSummaryAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Count            *int64                                    `json:"count"`
		DeploymentStatus *MetricTagAggregationRuleDeploymentStatus `json:"deployment_status"`
		RuleName         *string                                   `json:"rule_name"`
		UpdatedBy        *string                                   `json:"updated_by"`
		UpdatedTimestamp *int64                                    `json:"updated_timestamp"`
		Version          *int64                                    `json:"version"`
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
	if all.RuleName == nil {
		return fmt.Errorf("required field rule_name missing")
	}
	if all.UpdatedBy == nil {
		return fmt.Errorf("required field updated_by missing")
	}
	if all.UpdatedTimestamp == nil {
		return fmt.Errorf("required field updated_timestamp missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"count", "deployment_status", "rule_name", "updated_by", "updated_timestamp", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Count = *all.Count
	if !all.DeploymentStatus.IsValid() {
		hasInvalidField = true
	} else {
		o.DeploymentStatus = *all.DeploymentStatus
	}
	o.RuleName = *all.RuleName
	o.UpdatedBy = *all.UpdatedBy
	o.UpdatedTimestamp = *all.UpdatedTimestamp
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
