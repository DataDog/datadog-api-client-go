// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGatesRuleResponse The result of a single rule evaluation.
type DeploymentGatesRuleResponse struct {
	// Whether this rule was evaluated in dry-run mode.
	DryRun *bool `json:"dry_run,omitempty"`
	// Supporting evidence items for a Bits Deployment Analysis rule failure.
	Evidence []DeploymentGateRuleFailureEvidence `json:"evidence,omitempty"`
	// The name of the rule.
	Name *string `json:"name,omitempty"`
	// The reason for the rule result, if applicable.
	Reason *string `json:"reason,omitempty"`
	// The follow-up action suggested for a failed Bits Deployment Analysis rule.
	// Only set when a Bits Deployment Analysis rule fails, including in dry-run mode.
	// Recommendations from dry-run rules or gates are informational; check both
	// the rule-level and gate-level `dry_run` flags before acting on the action.
	Recommendation *DeploymentGatesRuleRecommendation `json:"recommendation,omitempty"`
	// Summaries of the signals that Bits Deployment Analysis found relevant to the rule evaluation.
	RelevantSignals []string `json:"relevant_signals,omitempty"`
	// The causes of a failed Bits Deployment Analysis rule, as attributed by the evaluation.
	// Only set when a Bits Deployment Analysis rule fails and names at least one cause.
	RootCause []DeploymentGatesRuleRootCause `json:"root_cause,omitempty"`
	// The recorded result of a gate or rule evaluation.
	// - `in_progress`: The evaluation is still running.
	// - `pass`: All rules passed successfully.
	// - `fail`: One or more rules did not pass.
	Status *DeploymentGatesEvaluationResultResponseAttributesGateStatus `json:"status,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewDeploymentGatesRuleResponse instantiates a new DeploymentGatesRuleResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDeploymentGatesRuleResponse() *DeploymentGatesRuleResponse {
	this := DeploymentGatesRuleResponse{}
	return &this
}

// NewDeploymentGatesRuleResponseWithDefaults instantiates a new DeploymentGatesRuleResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDeploymentGatesRuleResponseWithDefaults() *DeploymentGatesRuleResponse {
	this := DeploymentGatesRuleResponse{}
	return &this
}

// GetDryRun returns the DryRun field value if set, zero value otherwise.
func (o *DeploymentGatesRuleResponse) GetDryRun() bool {
	if o == nil || o.DryRun == nil {
		var ret bool
		return ret
	}
	return *o.DryRun
}

// GetDryRunOk returns a tuple with the DryRun field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleResponse) GetDryRunOk() (*bool, bool) {
	if o == nil || o.DryRun == nil {
		return nil, false
	}
	return o.DryRun, true
}

// HasDryRun returns a boolean if a field has been set.
func (o *DeploymentGatesRuleResponse) HasDryRun() bool {
	return o != nil && o.DryRun != nil
}

// SetDryRun gets a reference to the given bool and assigns it to the DryRun field.
func (o *DeploymentGatesRuleResponse) SetDryRun(v bool) {
	o.DryRun = &v
}

// GetEvidence returns the Evidence field value if set, zero value otherwise.
func (o *DeploymentGatesRuleResponse) GetEvidence() []DeploymentGateRuleFailureEvidence {
	if o == nil || o.Evidence == nil {
		var ret []DeploymentGateRuleFailureEvidence
		return ret
	}
	return o.Evidence
}

// GetEvidenceOk returns a tuple with the Evidence field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleResponse) GetEvidenceOk() (*[]DeploymentGateRuleFailureEvidence, bool) {
	if o == nil || o.Evidence == nil {
		return nil, false
	}
	return &o.Evidence, true
}

// HasEvidence returns a boolean if a field has been set.
func (o *DeploymentGatesRuleResponse) HasEvidence() bool {
	return o != nil && o.Evidence != nil
}

// SetEvidence gets a reference to the given []DeploymentGateRuleFailureEvidence and assigns it to the Evidence field.
func (o *DeploymentGatesRuleResponse) SetEvidence(v []DeploymentGateRuleFailureEvidence) {
	o.Evidence = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *DeploymentGatesRuleResponse) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleResponse) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *DeploymentGatesRuleResponse) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *DeploymentGatesRuleResponse) SetName(v string) {
	o.Name = &v
}

// GetReason returns the Reason field value if set, zero value otherwise.
func (o *DeploymentGatesRuleResponse) GetReason() string {
	if o == nil || o.Reason == nil {
		var ret string
		return ret
	}
	return *o.Reason
}

// GetReasonOk returns a tuple with the Reason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleResponse) GetReasonOk() (*string, bool) {
	if o == nil || o.Reason == nil {
		return nil, false
	}
	return o.Reason, true
}

// HasReason returns a boolean if a field has been set.
func (o *DeploymentGatesRuleResponse) HasReason() bool {
	return o != nil && o.Reason != nil
}

// SetReason gets a reference to the given string and assigns it to the Reason field.
func (o *DeploymentGatesRuleResponse) SetReason(v string) {
	o.Reason = &v
}

// GetRecommendation returns the Recommendation field value if set, zero value otherwise.
func (o *DeploymentGatesRuleResponse) GetRecommendation() DeploymentGatesRuleRecommendation {
	if o == nil || o.Recommendation == nil {
		var ret DeploymentGatesRuleRecommendation
		return ret
	}
	return *o.Recommendation
}

// GetRecommendationOk returns a tuple with the Recommendation field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleResponse) GetRecommendationOk() (*DeploymentGatesRuleRecommendation, bool) {
	if o == nil || o.Recommendation == nil {
		return nil, false
	}
	return o.Recommendation, true
}

// HasRecommendation returns a boolean if a field has been set.
func (o *DeploymentGatesRuleResponse) HasRecommendation() bool {
	return o != nil && o.Recommendation != nil
}

// SetRecommendation gets a reference to the given DeploymentGatesRuleRecommendation and assigns it to the Recommendation field.
func (o *DeploymentGatesRuleResponse) SetRecommendation(v DeploymentGatesRuleRecommendation) {
	o.Recommendation = &v
}

// GetRelevantSignals returns the RelevantSignals field value if set, zero value otherwise.
func (o *DeploymentGatesRuleResponse) GetRelevantSignals() []string {
	if o == nil || o.RelevantSignals == nil {
		var ret []string
		return ret
	}
	return o.RelevantSignals
}

// GetRelevantSignalsOk returns a tuple with the RelevantSignals field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleResponse) GetRelevantSignalsOk() (*[]string, bool) {
	if o == nil || o.RelevantSignals == nil {
		return nil, false
	}
	return &o.RelevantSignals, true
}

// HasRelevantSignals returns a boolean if a field has been set.
func (o *DeploymentGatesRuleResponse) HasRelevantSignals() bool {
	return o != nil && o.RelevantSignals != nil
}

// SetRelevantSignals gets a reference to the given []string and assigns it to the RelevantSignals field.
func (o *DeploymentGatesRuleResponse) SetRelevantSignals(v []string) {
	o.RelevantSignals = v
}

// GetRootCause returns the RootCause field value if set, zero value otherwise.
func (o *DeploymentGatesRuleResponse) GetRootCause() []DeploymentGatesRuleRootCause {
	if o == nil || o.RootCause == nil {
		var ret []DeploymentGatesRuleRootCause
		return ret
	}
	return o.RootCause
}

// GetRootCauseOk returns a tuple with the RootCause field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleResponse) GetRootCauseOk() (*[]DeploymentGatesRuleRootCause, bool) {
	if o == nil || o.RootCause == nil {
		return nil, false
	}
	return &o.RootCause, true
}

// HasRootCause returns a boolean if a field has been set.
func (o *DeploymentGatesRuleResponse) HasRootCause() bool {
	return o != nil && o.RootCause != nil
}

// SetRootCause gets a reference to the given []DeploymentGatesRuleRootCause and assigns it to the RootCause field.
func (o *DeploymentGatesRuleResponse) SetRootCause(v []DeploymentGatesRuleRootCause) {
	o.RootCause = v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *DeploymentGatesRuleResponse) GetStatus() DeploymentGatesEvaluationResultResponseAttributesGateStatus {
	if o == nil || o.Status == nil {
		var ret DeploymentGatesEvaluationResultResponseAttributesGateStatus
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DeploymentGatesRuleResponse) GetStatusOk() (*DeploymentGatesEvaluationResultResponseAttributesGateStatus, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *DeploymentGatesRuleResponse) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given DeploymentGatesEvaluationResultResponseAttributesGateStatus and assigns it to the Status field.
func (o *DeploymentGatesRuleResponse) SetStatus(v DeploymentGatesEvaluationResultResponseAttributesGateStatus) {
	o.Status = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o DeploymentGatesRuleResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.DryRun != nil {
		toSerialize["dry_run"] = o.DryRun
	}
	if o.Evidence != nil {
		toSerialize["evidence"] = o.Evidence
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Reason != nil {
		toSerialize["reason"] = o.Reason
	}
	if o.Recommendation != nil {
		toSerialize["recommendation"] = o.Recommendation
	}
	if o.RelevantSignals != nil {
		toSerialize["relevant_signals"] = o.RelevantSignals
	}
	if o.RootCause != nil {
		toSerialize["root_cause"] = o.RootCause
	}
	if o.Status != nil {
		toSerialize["status"] = o.Status
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DeploymentGatesRuleResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DryRun          *bool                                                        `json:"dry_run,omitempty"`
		Evidence        []DeploymentGateRuleFailureEvidence                          `json:"evidence,omitempty"`
		Name            *string                                                      `json:"name,omitempty"`
		Reason          *string                                                      `json:"reason,omitempty"`
		Recommendation  *DeploymentGatesRuleRecommendation                           `json:"recommendation,omitempty"`
		RelevantSignals []string                                                     `json:"relevant_signals,omitempty"`
		RootCause       []DeploymentGatesRuleRootCause                               `json:"root_cause,omitempty"`
		Status          *DeploymentGatesEvaluationResultResponseAttributesGateStatus `json:"status,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"dry_run", "evidence", "name", "reason", "recommendation", "relevant_signals", "root_cause", "status"})
	} else {
		return err
	}

	hasInvalidField := false
	o.DryRun = all.DryRun
	o.Evidence = all.Evidence
	o.Name = all.Name
	o.Reason = all.Reason
	if all.Recommendation != nil && all.Recommendation.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Recommendation = all.Recommendation
	o.RelevantSignals = all.RelevantSignals
	o.RootCause = all.RootCause
	if all.Status != nil && !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = all.Status
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
