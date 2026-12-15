// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EntityRiskContributor A single contributor to an entity's risk score.
type EntityRiskContributor struct {
	// Cloud SIEM-specific scoring fields for a single contributor.
	Custom EntityRiskContributorCustom `json:"custom"`
	// Identifier of the finding behind this contributor. Only set for misconfiguration and identity-risk contributors.
	FindingId *string `json:"finding_id,omitempty"`
	// Timestamp when the contributor was last seen (Unix milliseconds). For misconfiguration and identity-risk contributors, this value is the timestamp when the finding was first seen.
	LastSeenAt int64 `json:"last_seen_at"`
	// Identifier of the detection rule. Only set for detection-rule contributors.
	RuleId *string `json:"rule_id,omitempty"`
	// Name of the rule or policy behind this contributor.
	RuleName *string `json:"rule_name,omitempty"`
	// Severity level based on risk score
	Severity SecurityEntityRiskScoreAttributesSeverity `json:"severity"`
	// Identifiers of the security signals behind this contributor. Only set for detection-rule contributors.
	SignalIds []string `json:"signal_ids,omitempty"`
	// The contributor type.
	Type EntityRiskContributorType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEntityRiskContributor instantiates a new EntityRiskContributor object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEntityRiskContributor(custom EntityRiskContributorCustom, lastSeenAt int64, severity SecurityEntityRiskScoreAttributesSeverity, typeVar EntityRiskContributorType) *EntityRiskContributor {
	this := EntityRiskContributor{}
	this.Custom = custom
	this.LastSeenAt = lastSeenAt
	this.Severity = severity
	this.Type = typeVar
	return &this
}

// NewEntityRiskContributorWithDefaults instantiates a new EntityRiskContributor object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEntityRiskContributorWithDefaults() *EntityRiskContributor {
	this := EntityRiskContributor{}
	return &this
}

// GetCustom returns the Custom field value.
func (o *EntityRiskContributor) GetCustom() EntityRiskContributorCustom {
	if o == nil {
		var ret EntityRiskContributorCustom
		return ret
	}
	return o.Custom
}

// GetCustomOk returns a tuple with the Custom field value
// and a boolean to check if the value has been set.
func (o *EntityRiskContributor) GetCustomOk() (*EntityRiskContributorCustom, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Custom, true
}

// SetCustom sets field value.
func (o *EntityRiskContributor) SetCustom(v EntityRiskContributorCustom) {
	o.Custom = v
}

// GetFindingId returns the FindingId field value if set, zero value otherwise.
func (o *EntityRiskContributor) GetFindingId() string {
	if o == nil || o.FindingId == nil {
		var ret string
		return ret
	}
	return *o.FindingId
}

// GetFindingIdOk returns a tuple with the FindingId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EntityRiskContributor) GetFindingIdOk() (*string, bool) {
	if o == nil || o.FindingId == nil {
		return nil, false
	}
	return o.FindingId, true
}

// HasFindingId returns a boolean if a field has been set.
func (o *EntityRiskContributor) HasFindingId() bool {
	return o != nil && o.FindingId != nil
}

// SetFindingId gets a reference to the given string and assigns it to the FindingId field.
func (o *EntityRiskContributor) SetFindingId(v string) {
	o.FindingId = &v
}

// GetLastSeenAt returns the LastSeenAt field value.
func (o *EntityRiskContributor) GetLastSeenAt() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.LastSeenAt
}

// GetLastSeenAtOk returns a tuple with the LastSeenAt field value
// and a boolean to check if the value has been set.
func (o *EntityRiskContributor) GetLastSeenAtOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastSeenAt, true
}

// SetLastSeenAt sets field value.
func (o *EntityRiskContributor) SetLastSeenAt(v int64) {
	o.LastSeenAt = v
}

// GetRuleId returns the RuleId field value if set, zero value otherwise.
func (o *EntityRiskContributor) GetRuleId() string {
	if o == nil || o.RuleId == nil {
		var ret string
		return ret
	}
	return *o.RuleId
}

// GetRuleIdOk returns a tuple with the RuleId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EntityRiskContributor) GetRuleIdOk() (*string, bool) {
	if o == nil || o.RuleId == nil {
		return nil, false
	}
	return o.RuleId, true
}

// HasRuleId returns a boolean if a field has been set.
func (o *EntityRiskContributor) HasRuleId() bool {
	return o != nil && o.RuleId != nil
}

// SetRuleId gets a reference to the given string and assigns it to the RuleId field.
func (o *EntityRiskContributor) SetRuleId(v string) {
	o.RuleId = &v
}

// GetRuleName returns the RuleName field value if set, zero value otherwise.
func (o *EntityRiskContributor) GetRuleName() string {
	if o == nil || o.RuleName == nil {
		var ret string
		return ret
	}
	return *o.RuleName
}

// GetRuleNameOk returns a tuple with the RuleName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EntityRiskContributor) GetRuleNameOk() (*string, bool) {
	if o == nil || o.RuleName == nil {
		return nil, false
	}
	return o.RuleName, true
}

// HasRuleName returns a boolean if a field has been set.
func (o *EntityRiskContributor) HasRuleName() bool {
	return o != nil && o.RuleName != nil
}

// SetRuleName gets a reference to the given string and assigns it to the RuleName field.
func (o *EntityRiskContributor) SetRuleName(v string) {
	o.RuleName = &v
}

// GetSeverity returns the Severity field value.
func (o *EntityRiskContributor) GetSeverity() SecurityEntityRiskScoreAttributesSeverity {
	if o == nil {
		var ret SecurityEntityRiskScoreAttributesSeverity
		return ret
	}
	return o.Severity
}

// GetSeverityOk returns a tuple with the Severity field value
// and a boolean to check if the value has been set.
func (o *EntityRiskContributor) GetSeverityOk() (*SecurityEntityRiskScoreAttributesSeverity, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Severity, true
}

// SetSeverity sets field value.
func (o *EntityRiskContributor) SetSeverity(v SecurityEntityRiskScoreAttributesSeverity) {
	o.Severity = v
}

// GetSignalIds returns the SignalIds field value if set, zero value otherwise.
func (o *EntityRiskContributor) GetSignalIds() []string {
	if o == nil || o.SignalIds == nil {
		var ret []string
		return ret
	}
	return o.SignalIds
}

// GetSignalIdsOk returns a tuple with the SignalIds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EntityRiskContributor) GetSignalIdsOk() (*[]string, bool) {
	if o == nil || o.SignalIds == nil {
		return nil, false
	}
	return &o.SignalIds, true
}

// HasSignalIds returns a boolean if a field has been set.
func (o *EntityRiskContributor) HasSignalIds() bool {
	return o != nil && o.SignalIds != nil
}

// SetSignalIds gets a reference to the given []string and assigns it to the SignalIds field.
func (o *EntityRiskContributor) SetSignalIds(v []string) {
	o.SignalIds = v
}

// GetType returns the Type field value.
func (o *EntityRiskContributor) GetType() EntityRiskContributorType {
	if o == nil {
		var ret EntityRiskContributorType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EntityRiskContributor) GetTypeOk() (*EntityRiskContributorType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EntityRiskContributor) SetType(v EntityRiskContributorType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EntityRiskContributor) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["custom"] = o.Custom
	if o.FindingId != nil {
		toSerialize["finding_id"] = o.FindingId
	}
	toSerialize["last_seen_at"] = o.LastSeenAt
	if o.RuleId != nil {
		toSerialize["rule_id"] = o.RuleId
	}
	if o.RuleName != nil {
		toSerialize["rule_name"] = o.RuleName
	}
	toSerialize["severity"] = o.Severity
	if o.SignalIds != nil {
		toSerialize["signal_ids"] = o.SignalIds
	}
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EntityRiskContributor) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Custom     *EntityRiskContributorCustom               `json:"custom"`
		FindingId  *string                                    `json:"finding_id,omitempty"`
		LastSeenAt *int64                                     `json:"last_seen_at"`
		RuleId     *string                                    `json:"rule_id,omitempty"`
		RuleName   *string                                    `json:"rule_name,omitempty"`
		Severity   *SecurityEntityRiskScoreAttributesSeverity `json:"severity"`
		SignalIds  []string                                   `json:"signal_ids,omitempty"`
		Type       *EntityRiskContributorType                 `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Custom == nil {
		return fmt.Errorf("required field custom missing")
	}
	if all.LastSeenAt == nil {
		return fmt.Errorf("required field last_seen_at missing")
	}
	if all.Severity == nil {
		return fmt.Errorf("required field severity missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"custom", "finding_id", "last_seen_at", "rule_id", "rule_name", "severity", "signal_ids", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Custom.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Custom = *all.Custom
	o.FindingId = all.FindingId
	o.LastSeenAt = *all.LastSeenAt
	o.RuleId = all.RuleId
	o.RuleName = all.RuleName
	if !all.Severity.IsValid() {
		hasInvalidField = true
	} else {
		o.Severity = *all.Severity
	}
	o.SignalIds = all.SignalIds
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
