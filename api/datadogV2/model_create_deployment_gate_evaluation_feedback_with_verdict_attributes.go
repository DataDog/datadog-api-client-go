// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes Attributes for using `verdict` to create feedback on a deployment gate evaluation or one of its rule evaluations.
type CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes struct {
	// Optional free-text explanation for the verdict. The comment must be 2000 characters or fewer and must not contain NUL characters.
	Comment *string `json:"comment,omitempty"`
	// Notification context associated with the feedback.
	// - `blocking`: A blocking gate evaluation failure.
	// - `dry_run`: A gate evaluated in dry-run mode.
	// - `shadow`: A shadow rule evaluation.
	// - `dry_run_rule_failure`: A dry-run rule failure on an evaluation where the gate itself did not fail.
	NotificationKind *DeploymentGateFeedbackNotificationKind `json:"notification_kind,omitempty"`
	// Rule evaluation UUID belonging to the gate evaluation. Omit for gate-level feedback.
	RuleEvaluationId *uuid.UUID `json:"rule_evaluation_id,omitempty"`
	// User verdict on whether the gate or rule evaluation outcome was correct.
	// - `correct`: The evaluation outcome was accurate.
	// - `incorrect`: The evaluation outcome was wrong (for example, a false positive or false negative).
	Verdict DeploymentGateFeedbackVerdict `json:"verdict"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCreateDeploymentGateEvaluationFeedbackWithVerdictAttributes instantiates a new CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCreateDeploymentGateEvaluationFeedbackWithVerdictAttributes(verdict DeploymentGateFeedbackVerdict) *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes {
	this := CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes{}
	this.Verdict = verdict
	return &this
}

// NewCreateDeploymentGateEvaluationFeedbackWithVerdictAttributesWithDefaults instantiates a new CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCreateDeploymentGateEvaluationFeedbackWithVerdictAttributesWithDefaults() *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes {
	this := CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes{}
	return &this
}

// GetComment returns the Comment field value if set, zero value otherwise.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) GetComment() string {
	if o == nil || o.Comment == nil {
		var ret string
		return ret
	}
	return *o.Comment
}

// GetCommentOk returns a tuple with the Comment field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) GetCommentOk() (*string, bool) {
	if o == nil || o.Comment == nil {
		return nil, false
	}
	return o.Comment, true
}

// HasComment returns a boolean if a field has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) HasComment() bool {
	return o != nil && o.Comment != nil
}

// SetComment gets a reference to the given string and assigns it to the Comment field.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) SetComment(v string) {
	o.Comment = &v
}

// GetNotificationKind returns the NotificationKind field value if set, zero value otherwise.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) GetNotificationKind() DeploymentGateFeedbackNotificationKind {
	if o == nil || o.NotificationKind == nil {
		var ret DeploymentGateFeedbackNotificationKind
		return ret
	}
	return *o.NotificationKind
}

// GetNotificationKindOk returns a tuple with the NotificationKind field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) GetNotificationKindOk() (*DeploymentGateFeedbackNotificationKind, bool) {
	if o == nil || o.NotificationKind == nil {
		return nil, false
	}
	return o.NotificationKind, true
}

// HasNotificationKind returns a boolean if a field has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) HasNotificationKind() bool {
	return o != nil && o.NotificationKind != nil
}

// SetNotificationKind gets a reference to the given DeploymentGateFeedbackNotificationKind and assigns it to the NotificationKind field.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) SetNotificationKind(v DeploymentGateFeedbackNotificationKind) {
	o.NotificationKind = &v
}

// GetRuleEvaluationId returns the RuleEvaluationId field value if set, zero value otherwise.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) GetRuleEvaluationId() uuid.UUID {
	if o == nil || o.RuleEvaluationId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.RuleEvaluationId
}

// GetRuleEvaluationIdOk returns a tuple with the RuleEvaluationId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) GetRuleEvaluationIdOk() (*uuid.UUID, bool) {
	if o == nil || o.RuleEvaluationId == nil {
		return nil, false
	}
	return o.RuleEvaluationId, true
}

// HasRuleEvaluationId returns a boolean if a field has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) HasRuleEvaluationId() bool {
	return o != nil && o.RuleEvaluationId != nil
}

// SetRuleEvaluationId gets a reference to the given uuid.UUID and assigns it to the RuleEvaluationId field.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) SetRuleEvaluationId(v uuid.UUID) {
	o.RuleEvaluationId = &v
}

// GetVerdict returns the Verdict field value.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) GetVerdict() DeploymentGateFeedbackVerdict {
	if o == nil {
		var ret DeploymentGateFeedbackVerdict
		return ret
	}
	return o.Verdict
}

// GetVerdictOk returns a tuple with the Verdict field value
// and a boolean to check if the value has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) GetVerdictOk() (*DeploymentGateFeedbackVerdict, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Verdict, true
}

// SetVerdict sets field value.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) SetVerdict(v DeploymentGateFeedbackVerdict) {
	o.Verdict = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Comment != nil {
		toSerialize["comment"] = o.Comment
	}
	if o.NotificationKind != nil {
		toSerialize["notification_kind"] = o.NotificationKind
	}
	if o.RuleEvaluationId != nil {
		toSerialize["rule_evaluation_id"] = o.RuleEvaluationId
	}
	toSerialize["verdict"] = o.Verdict

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Comment          *string                                 `json:"comment,omitempty"`
		NotificationKind *DeploymentGateFeedbackNotificationKind `json:"notification_kind,omitempty"`
		RuleEvaluationId *uuid.UUID                              `json:"rule_evaluation_id,omitempty"`
		Verdict          *DeploymentGateFeedbackVerdict          `json:"verdict"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Verdict == nil {
		return fmt.Errorf("required field verdict missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"comment", "notification_kind", "rule_evaluation_id", "verdict"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Comment = all.Comment
	if all.NotificationKind != nil && !all.NotificationKind.IsValid() {
		hasInvalidField = true
	} else {
		o.NotificationKind = all.NotificationKind
	}
	o.RuleEvaluationId = all.RuleEvaluationId
	if !all.Verdict.IsValid() {
		hasInvalidField = true
	} else {
		o.Verdict = *all.Verdict
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
