// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGateFeedbackAttributes Attributes of a deployment gate evaluation feedback record.
type DeploymentGateFeedbackAttributes struct {
	// Derived classification from the outcome and verdict (`true_positive`, `false_positive`, `true_negative`,
	// or `false_negative`). Empty on legacy records without an outcome snapshot.
	Classification string `json:"classification"`
	// Free-text comment provided with the feedback. Empty when no comment was supplied.
	Comment string `json:"comment"`
	// Whether the evaluated gate or rule was running in dry-run mode.
	DryRun bool `json:"dry_run"`
	// Environment evaluated by the deployment gate.
	Env string `json:"env"`
	// Gate evaluation UUID that this feedback targets.
	GateEvaluationId uuid.UUID `json:"gate_evaluation_id"`
	// Configured deployment gate UUID. Null for just-in-time evaluations.
	GateId datadog.NullableUUID `json:"gate_id"`
	// Whether the feedback was submitted by the authenticated user. Only the author can edit their feedback.
	IsOwn bool `json:"is_own"`
	// Notification context associated with the feedback.
	// - `blocking`: A blocking gate evaluation failure.
	// - `dry_run`: A gate evaluated in dry-run mode.
	// - `shadow`: A shadow rule evaluation.
	// - `dry_run_rule_failure`: A dry-run rule failure on an evaluation where the gate itself did not fail.
	NotificationKind DeploymentGateFeedbackNotificationKind `json:"notification_kind"`
	// Recorded evaluation outcome at the time of feedback (`pass` or `fail`, or empty on legacy records without
	// an outcome snapshot).
	OutcomeStatus string `json:"outcome_status"`
	// Timestamp when the feedback was created.
	RespondedAt time.Time `json:"responded_at"`
	// UUID of the Datadog user who submitted the feedback.
	ResponderUuid uuid.UUID `json:"responder_uuid"`
	// Rule evaluation UUID for per-rule feedback. Null for gate-level feedback.
	RuleEvaluationId datadog.NullableUUID `json:"rule_evaluation_id"`
	// Configured deployment rule UUID. Null for gate-level feedback or just-in-time rule evaluations.
	RuleId datadog.NullableUUID `json:"rule_id"`
	// Rule type for per-rule feedback (for example, `monitor`, `faulty_deployment_detection`, or
	// `bits_deployment_analysis`). Empty for gate-level feedback.
	RuleType string `json:"rule_type"`
	// Service evaluated by the deployment gate.
	Service string `json:"service"`
	// Timestamp when the feedback was last updated. Null if never updated.
	UpdatedAt datadog.NullableTime `json:"updated_at"`
	// User verdict on whether the gate or rule evaluation outcome was correct.
	// - `correct`: The evaluation outcome was accurate.
	// - `incorrect`: The evaluation outcome was wrong (for example, a false positive or false negative).
	Verdict DeploymentGateFeedbackVerdict `json:"verdict"`
	// Evaluated deployment version. Empty when no version was provided.
	Version string `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewDeploymentGateFeedbackAttributes instantiates a new DeploymentGateFeedbackAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDeploymentGateFeedbackAttributes(classification string, comment string, dryRun bool, env string, gateEvaluationId uuid.UUID, gateId datadog.NullableUUID, isOwn bool, notificationKind DeploymentGateFeedbackNotificationKind, outcomeStatus string, respondedAt time.Time, responderUuid uuid.UUID, ruleEvaluationId datadog.NullableUUID, ruleId datadog.NullableUUID, ruleType string, service string, updatedAt datadog.NullableTime, verdict DeploymentGateFeedbackVerdict, version string) *DeploymentGateFeedbackAttributes {
	this := DeploymentGateFeedbackAttributes{}
	this.Classification = classification
	this.Comment = comment
	this.DryRun = dryRun
	this.Env = env
	this.GateEvaluationId = gateEvaluationId
	this.GateId = gateId
	this.IsOwn = isOwn
	this.NotificationKind = notificationKind
	this.OutcomeStatus = outcomeStatus
	this.RespondedAt = respondedAt
	this.ResponderUuid = responderUuid
	this.RuleEvaluationId = ruleEvaluationId
	this.RuleId = ruleId
	this.RuleType = ruleType
	this.Service = service
	this.UpdatedAt = updatedAt
	this.Verdict = verdict
	this.Version = version
	return &this
}

// NewDeploymentGateFeedbackAttributesWithDefaults instantiates a new DeploymentGateFeedbackAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDeploymentGateFeedbackAttributesWithDefaults() *DeploymentGateFeedbackAttributes {
	this := DeploymentGateFeedbackAttributes{}
	return &this
}

// GetClassification returns the Classification field value.
func (o *DeploymentGateFeedbackAttributes) GetClassification() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Classification
}

// GetClassificationOk returns a tuple with the Classification field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetClassificationOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Classification, true
}

// SetClassification sets field value.
func (o *DeploymentGateFeedbackAttributes) SetClassification(v string) {
	o.Classification = v
}

// GetComment returns the Comment field value.
func (o *DeploymentGateFeedbackAttributes) GetComment() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Comment
}

// GetCommentOk returns a tuple with the Comment field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetCommentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Comment, true
}

// SetComment sets field value.
func (o *DeploymentGateFeedbackAttributes) SetComment(v string) {
	o.Comment = v
}

// GetDryRun returns the DryRun field value.
func (o *DeploymentGateFeedbackAttributes) GetDryRun() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.DryRun
}

// GetDryRunOk returns a tuple with the DryRun field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetDryRunOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DryRun, true
}

// SetDryRun sets field value.
func (o *DeploymentGateFeedbackAttributes) SetDryRun(v bool) {
	o.DryRun = v
}

// GetEnv returns the Env field value.
func (o *DeploymentGateFeedbackAttributes) GetEnv() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Env
}

// GetEnvOk returns a tuple with the Env field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetEnvOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Env, true
}

// SetEnv sets field value.
func (o *DeploymentGateFeedbackAttributes) SetEnv(v string) {
	o.Env = v
}

// GetGateEvaluationId returns the GateEvaluationId field value.
func (o *DeploymentGateFeedbackAttributes) GetGateEvaluationId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.GateEvaluationId
}

// GetGateEvaluationIdOk returns a tuple with the GateEvaluationId field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetGateEvaluationIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.GateEvaluationId, true
}

// SetGateEvaluationId sets field value.
func (o *DeploymentGateFeedbackAttributes) SetGateEvaluationId(v uuid.UUID) {
	o.GateEvaluationId = v
}

// GetGateId returns the GateId field value.
// If the value is explicit nil, the zero value for uuid.UUID will be returned.
func (o *DeploymentGateFeedbackAttributes) GetGateId() uuid.UUID {
	if o == nil || o.GateId.Get() == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.GateId.Get()
}

// GetGateIdOk returns a tuple with the GateId field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *DeploymentGateFeedbackAttributes) GetGateIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return o.GateId.Get(), o.GateId.IsSet()
}

// SetGateId sets field value.
func (o *DeploymentGateFeedbackAttributes) SetGateId(v uuid.UUID) {
	o.GateId.Set(&v)
}

// GetIsOwn returns the IsOwn field value.
func (o *DeploymentGateFeedbackAttributes) GetIsOwn() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsOwn
}

// GetIsOwnOk returns a tuple with the IsOwn field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetIsOwnOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsOwn, true
}

// SetIsOwn sets field value.
func (o *DeploymentGateFeedbackAttributes) SetIsOwn(v bool) {
	o.IsOwn = v
}

// GetNotificationKind returns the NotificationKind field value.
func (o *DeploymentGateFeedbackAttributes) GetNotificationKind() DeploymentGateFeedbackNotificationKind {
	if o == nil {
		var ret DeploymentGateFeedbackNotificationKind
		return ret
	}
	return o.NotificationKind
}

// GetNotificationKindOk returns a tuple with the NotificationKind field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetNotificationKindOk() (*DeploymentGateFeedbackNotificationKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.NotificationKind, true
}

// SetNotificationKind sets field value.
func (o *DeploymentGateFeedbackAttributes) SetNotificationKind(v DeploymentGateFeedbackNotificationKind) {
	o.NotificationKind = v
}

// GetOutcomeStatus returns the OutcomeStatus field value.
func (o *DeploymentGateFeedbackAttributes) GetOutcomeStatus() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.OutcomeStatus
}

// GetOutcomeStatusOk returns a tuple with the OutcomeStatus field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetOutcomeStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OutcomeStatus, true
}

// SetOutcomeStatus sets field value.
func (o *DeploymentGateFeedbackAttributes) SetOutcomeStatus(v string) {
	o.OutcomeStatus = v
}

// GetRespondedAt returns the RespondedAt field value.
func (o *DeploymentGateFeedbackAttributes) GetRespondedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.RespondedAt
}

// GetRespondedAtOk returns a tuple with the RespondedAt field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetRespondedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RespondedAt, true
}

// SetRespondedAt sets field value.
func (o *DeploymentGateFeedbackAttributes) SetRespondedAt(v time.Time) {
	o.RespondedAt = v
}

// GetResponderUuid returns the ResponderUuid field value.
func (o *DeploymentGateFeedbackAttributes) GetResponderUuid() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.ResponderUuid
}

// GetResponderUuidOk returns a tuple with the ResponderUuid field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetResponderUuidOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResponderUuid, true
}

// SetResponderUuid sets field value.
func (o *DeploymentGateFeedbackAttributes) SetResponderUuid(v uuid.UUID) {
	o.ResponderUuid = v
}

// GetRuleEvaluationId returns the RuleEvaluationId field value.
// If the value is explicit nil, the zero value for uuid.UUID will be returned.
func (o *DeploymentGateFeedbackAttributes) GetRuleEvaluationId() uuid.UUID {
	if o == nil || o.RuleEvaluationId.Get() == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.RuleEvaluationId.Get()
}

// GetRuleEvaluationIdOk returns a tuple with the RuleEvaluationId field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *DeploymentGateFeedbackAttributes) GetRuleEvaluationIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return o.RuleEvaluationId.Get(), o.RuleEvaluationId.IsSet()
}

// SetRuleEvaluationId sets field value.
func (o *DeploymentGateFeedbackAttributes) SetRuleEvaluationId(v uuid.UUID) {
	o.RuleEvaluationId.Set(&v)
}

// GetRuleId returns the RuleId field value.
// If the value is explicit nil, the zero value for uuid.UUID will be returned.
func (o *DeploymentGateFeedbackAttributes) GetRuleId() uuid.UUID {
	if o == nil || o.RuleId.Get() == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.RuleId.Get()
}

// GetRuleIdOk returns a tuple with the RuleId field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *DeploymentGateFeedbackAttributes) GetRuleIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return o.RuleId.Get(), o.RuleId.IsSet()
}

// SetRuleId sets field value.
func (o *DeploymentGateFeedbackAttributes) SetRuleId(v uuid.UUID) {
	o.RuleId.Set(&v)
}

// GetRuleType returns the RuleType field value.
func (o *DeploymentGateFeedbackAttributes) GetRuleType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RuleType
}

// GetRuleTypeOk returns a tuple with the RuleType field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetRuleTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleType, true
}

// SetRuleType sets field value.
func (o *DeploymentGateFeedbackAttributes) SetRuleType(v string) {
	o.RuleType = v
}

// GetService returns the Service field value.
func (o *DeploymentGateFeedbackAttributes) GetService() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Service
}

// GetServiceOk returns a tuple with the Service field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetServiceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Service, true
}

// SetService sets field value.
func (o *DeploymentGateFeedbackAttributes) SetService(v string) {
	o.Service = v
}

// GetUpdatedAt returns the UpdatedAt field value.
// If the value is explicit nil, the zero value for time.Time will be returned.
func (o *DeploymentGateFeedbackAttributes) GetUpdatedAt() time.Time {
	if o == nil || o.UpdatedAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.UpdatedAt.Get()
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *DeploymentGateFeedbackAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.UpdatedAt.Get(), o.UpdatedAt.IsSet()
}

// SetUpdatedAt sets field value.
func (o *DeploymentGateFeedbackAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt.Set(&v)
}

// GetVerdict returns the Verdict field value.
func (o *DeploymentGateFeedbackAttributes) GetVerdict() DeploymentGateFeedbackVerdict {
	if o == nil {
		var ret DeploymentGateFeedbackVerdict
		return ret
	}
	return o.Verdict
}

// GetVerdictOk returns a tuple with the Verdict field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetVerdictOk() (*DeploymentGateFeedbackVerdict, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Verdict, true
}

// SetVerdict sets field value.
func (o *DeploymentGateFeedbackAttributes) SetVerdict(v DeploymentGateFeedbackVerdict) {
	o.Verdict = v
}

// GetVersion returns the Version field value.
func (o *DeploymentGateFeedbackAttributes) GetVersion() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *DeploymentGateFeedbackAttributes) GetVersionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *DeploymentGateFeedbackAttributes) SetVersion(v string) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o DeploymentGateFeedbackAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["classification"] = o.Classification
	toSerialize["comment"] = o.Comment
	toSerialize["dry_run"] = o.DryRun
	toSerialize["env"] = o.Env
	toSerialize["gate_evaluation_id"] = o.GateEvaluationId
	toSerialize["gate_id"] = o.GateId.Get()
	toSerialize["is_own"] = o.IsOwn
	toSerialize["notification_kind"] = o.NotificationKind
	toSerialize["outcome_status"] = o.OutcomeStatus
	if o.RespondedAt.Nanosecond() == 0 {
		toSerialize["responded_at"] = o.RespondedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["responded_at"] = o.RespondedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["responder_uuid"] = o.ResponderUuid
	toSerialize["rule_evaluation_id"] = o.RuleEvaluationId.Get()
	toSerialize["rule_id"] = o.RuleId.Get()
	toSerialize["rule_type"] = o.RuleType
	toSerialize["service"] = o.Service
	toSerialize["updated_at"] = o.UpdatedAt.Get()
	toSerialize["verdict"] = o.Verdict
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DeploymentGateFeedbackAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Classification   *string                                 `json:"classification"`
		Comment          *string                                 `json:"comment"`
		DryRun           *bool                                   `json:"dry_run"`
		Env              *string                                 `json:"env"`
		GateEvaluationId *uuid.UUID                              `json:"gate_evaluation_id"`
		GateId           datadog.NullableUUID                    `json:"gate_id"`
		IsOwn            *bool                                   `json:"is_own"`
		NotificationKind *DeploymentGateFeedbackNotificationKind `json:"notification_kind"`
		OutcomeStatus    *string                                 `json:"outcome_status"`
		RespondedAt      *time.Time                              `json:"responded_at"`
		ResponderUuid    *uuid.UUID                              `json:"responder_uuid"`
		RuleEvaluationId datadog.NullableUUID                    `json:"rule_evaluation_id"`
		RuleId           datadog.NullableUUID                    `json:"rule_id"`
		RuleType         *string                                 `json:"rule_type"`
		Service          *string                                 `json:"service"`
		UpdatedAt        datadog.NullableTime                    `json:"updated_at"`
		Verdict          *DeploymentGateFeedbackVerdict          `json:"verdict"`
		Version          *string                                 `json:"version"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Classification == nil {
		return fmt.Errorf("required field classification missing")
	}
	if all.Comment == nil {
		return fmt.Errorf("required field comment missing")
	}
	if all.DryRun == nil {
		return fmt.Errorf("required field dry_run missing")
	}
	if all.Env == nil {
		return fmt.Errorf("required field env missing")
	}
	if all.GateEvaluationId == nil {
		return fmt.Errorf("required field gate_evaluation_id missing")
	}
	if !all.GateId.IsSet() {
		return fmt.Errorf("required field gate_id missing")
	}
	if all.IsOwn == nil {
		return fmt.Errorf("required field is_own missing")
	}
	if all.NotificationKind == nil {
		return fmt.Errorf("required field notification_kind missing")
	}
	if all.OutcomeStatus == nil {
		return fmt.Errorf("required field outcome_status missing")
	}
	if all.RespondedAt == nil {
		return fmt.Errorf("required field responded_at missing")
	}
	if all.ResponderUuid == nil {
		return fmt.Errorf("required field responder_uuid missing")
	}
	if !all.RuleEvaluationId.IsSet() {
		return fmt.Errorf("required field rule_evaluation_id missing")
	}
	if !all.RuleId.IsSet() {
		return fmt.Errorf("required field rule_id missing")
	}
	if all.RuleType == nil {
		return fmt.Errorf("required field rule_type missing")
	}
	if all.Service == nil {
		return fmt.Errorf("required field service missing")
	}
	if !all.UpdatedAt.IsSet() {
		return fmt.Errorf("required field updated_at missing")
	}
	if all.Verdict == nil {
		return fmt.Errorf("required field verdict missing")
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"classification", "comment", "dry_run", "env", "gate_evaluation_id", "gate_id", "is_own", "notification_kind", "outcome_status", "responded_at", "responder_uuid", "rule_evaluation_id", "rule_id", "rule_type", "service", "updated_at", "verdict", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Classification = *all.Classification
	o.Comment = *all.Comment
	o.DryRun = *all.DryRun
	o.Env = *all.Env
	o.GateEvaluationId = *all.GateEvaluationId
	o.GateId = all.GateId
	o.IsOwn = *all.IsOwn
	if !all.NotificationKind.IsValid() {
		hasInvalidField = true
	} else {
		o.NotificationKind = *all.NotificationKind
	}
	o.OutcomeStatus = *all.OutcomeStatus
	o.RespondedAt = *all.RespondedAt
	o.ResponderUuid = *all.ResponderUuid
	o.RuleEvaluationId = all.RuleEvaluationId
	o.RuleId = all.RuleId
	o.RuleType = *all.RuleType
	o.Service = *all.Service
	o.UpdatedAt = all.UpdatedAt
	if !all.Verdict.IsValid() {
		hasInvalidField = true
	} else {
		o.Verdict = *all.Verdict
	}
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
