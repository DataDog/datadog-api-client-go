// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityEntityRiskScoreAttributes Attributes of an entity risk score.
type SecurityEntityRiskScoreAttributes struct {
	// Cloud account IDs associated with the entity.
	AccountIds []string `json:"accountIds"`
	// Pre-modifier risk score, before any entity-level multipliers are applied.
	BaseRiskScore *float64 `json:"baseRiskScore,omitempty"`
	// Number of raw entities collapsed under this resolved identity. Absent on unresolved rows.
	ChildEntityCount *int64 `json:"childEntityCount,omitempty"`
	// Configuration risks associated with the entity
	ConfigRisks SecurityEntityConfigRisks `json:"configRisks"`
	// Metadata about the entity from cloud providers
	EntityMetadata SecurityEntityMetadata `json:"entityMetadata"`
	// Human-readable name of the entity.
	EntityName *string `json:"entityName,omitempty"`
	// Cloud providers associated with the entity.
	EntityProviders []string `json:"entityProviders"`
	// Roles associated with the entity.
	EntityRoles []string `json:"entityRoles,omitempty"`
	// Sub-types associated with the entity.
	EntitySubTypes []string `json:"entitySubTypes"`
	// Type of the entity (for example, aws_iam_user, aws_ec2_instance).
	EntityType *string `json:"entityType,omitempty"`
	// All types associated with the entity.
	EntityTypes []string `json:"entityTypes,omitempty"`
	// Timestamp when the entity was first detected (Unix milliseconds).
	FirstDetected int64 `json:"firstDetected"`
	// Identity-provider attributes associated with the entity.
	// Every field is optional and only present when the underlying identity source provides it.
	// Array-valued fields can hold multiple values when several identity sources map to the same entity.
	IdentityAttributes *SecurityEntityIdentityAttributes `json:"identityAttributes,omitempty"`
	// Title of the most recent signal detected for this entity.
	LastActivityTitle string `json:"lastActivityTitle"`
	// Timestamp when the entity was last detected (Unix milliseconds).
	LastDetected int64 `json:"lastDetected"`
	// Grouping key for entities resolved against an identity provider.
	// Set to the resolved identity (for example, an email address) for grouped rows,
	// and absent for unresolved entities.
	ResolvedEntityId *string `json:"resolvedEntityID,omitempty"`
	// Human-readable name of the resolved identity, when the row represents a group of entities collapsed under a single identity.
	ResolvedEntityName *string `json:"resolvedEntityName,omitempty"`
	// Identifiers of the cloud resources tied to the entity, collected from its security signals and from its misconfiguration and identity-risk findings. Omitted when the entity has no linked resources.
	ResourceIDs []string `json:"resourceIDs,omitempty"`
	// Current risk score for the entity.
	RiskScore float64 `json:"riskScore"`
	// Change in risk score compared to previous period.
	RiskScoreEvolution float64 `json:"riskScoreEvolution"`
	// Severity level based on risk score
	Severity SecurityEntityRiskScoreAttributesSeverity `json:"severity"`
	// Number of risk-contributing security signals detected for this entity.
	SignalsDetected int64 `json:"signalsDetected"`
	// Names of the top contributing entities, ordered by contribution. Populated only in grouped-mode responses.
	TopContributorNames []string `json:"topContributorNames,omitempty"`
	// Risk scores of the top contributing entities, aligned by index with the top contributor names. Populated only in grouped-mode responses.
	TopContributorScores []float64 `json:"topContributorScores,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityEntityRiskScoreAttributes instantiates a new SecurityEntityRiskScoreAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityEntityRiskScoreAttributes(accountIds []string, configRisks SecurityEntityConfigRisks, entityMetadata SecurityEntityMetadata, entityProviders []string, entitySubTypes []string, firstDetected int64, lastActivityTitle string, lastDetected int64, riskScore float64, riskScoreEvolution float64, severity SecurityEntityRiskScoreAttributesSeverity, signalsDetected int64) *SecurityEntityRiskScoreAttributes {
	this := SecurityEntityRiskScoreAttributes{}
	this.AccountIds = accountIds
	this.ConfigRisks = configRisks
	this.EntityMetadata = entityMetadata
	this.EntityProviders = entityProviders
	this.EntitySubTypes = entitySubTypes
	this.FirstDetected = firstDetected
	this.LastActivityTitle = lastActivityTitle
	this.LastDetected = lastDetected
	this.RiskScore = riskScore
	this.RiskScoreEvolution = riskScoreEvolution
	this.Severity = severity
	this.SignalsDetected = signalsDetected
	return &this
}

// NewSecurityEntityRiskScoreAttributesWithDefaults instantiates a new SecurityEntityRiskScoreAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityEntityRiskScoreAttributesWithDefaults() *SecurityEntityRiskScoreAttributes {
	this := SecurityEntityRiskScoreAttributes{}
	return &this
}

// GetAccountIds returns the AccountIds field value.
func (o *SecurityEntityRiskScoreAttributes) GetAccountIds() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.AccountIds
}

// GetAccountIdsOk returns a tuple with the AccountIds field value
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetAccountIdsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AccountIds, true
}

// SetAccountIds sets field value.
func (o *SecurityEntityRiskScoreAttributes) SetAccountIds(v []string) {
	o.AccountIds = v
}

// GetBaseRiskScore returns the BaseRiskScore field value if set, zero value otherwise.
func (o *SecurityEntityRiskScoreAttributes) GetBaseRiskScore() float64 {
	if o == nil || o.BaseRiskScore == nil {
		var ret float64
		return ret
	}
	return *o.BaseRiskScore
}

// GetBaseRiskScoreOk returns a tuple with the BaseRiskScore field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetBaseRiskScoreOk() (*float64, bool) {
	if o == nil || o.BaseRiskScore == nil {
		return nil, false
	}
	return o.BaseRiskScore, true
}

// HasBaseRiskScore returns a boolean if a field has been set.
func (o *SecurityEntityRiskScoreAttributes) HasBaseRiskScore() bool {
	return o != nil && o.BaseRiskScore != nil
}

// SetBaseRiskScore gets a reference to the given float64 and assigns it to the BaseRiskScore field.
func (o *SecurityEntityRiskScoreAttributes) SetBaseRiskScore(v float64) {
	o.BaseRiskScore = &v
}

// GetChildEntityCount returns the ChildEntityCount field value if set, zero value otherwise.
func (o *SecurityEntityRiskScoreAttributes) GetChildEntityCount() int64 {
	if o == nil || o.ChildEntityCount == nil {
		var ret int64
		return ret
	}
	return *o.ChildEntityCount
}

// GetChildEntityCountOk returns a tuple with the ChildEntityCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetChildEntityCountOk() (*int64, bool) {
	if o == nil || o.ChildEntityCount == nil {
		return nil, false
	}
	return o.ChildEntityCount, true
}

// HasChildEntityCount returns a boolean if a field has been set.
func (o *SecurityEntityRiskScoreAttributes) HasChildEntityCount() bool {
	return o != nil && o.ChildEntityCount != nil
}

// SetChildEntityCount gets a reference to the given int64 and assigns it to the ChildEntityCount field.
func (o *SecurityEntityRiskScoreAttributes) SetChildEntityCount(v int64) {
	o.ChildEntityCount = &v
}

// GetConfigRisks returns the ConfigRisks field value.
func (o *SecurityEntityRiskScoreAttributes) GetConfigRisks() SecurityEntityConfigRisks {
	if o == nil {
		var ret SecurityEntityConfigRisks
		return ret
	}
	return o.ConfigRisks
}

// GetConfigRisksOk returns a tuple with the ConfigRisks field value
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetConfigRisksOk() (*SecurityEntityConfigRisks, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ConfigRisks, true
}

// SetConfigRisks sets field value.
func (o *SecurityEntityRiskScoreAttributes) SetConfigRisks(v SecurityEntityConfigRisks) {
	o.ConfigRisks = v
}

// GetEntityMetadata returns the EntityMetadata field value.
func (o *SecurityEntityRiskScoreAttributes) GetEntityMetadata() SecurityEntityMetadata {
	if o == nil {
		var ret SecurityEntityMetadata
		return ret
	}
	return o.EntityMetadata
}

// GetEntityMetadataOk returns a tuple with the EntityMetadata field value
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetEntityMetadataOk() (*SecurityEntityMetadata, bool) {
	if o == nil {
		return nil, false
	}
	return &o.EntityMetadata, true
}

// SetEntityMetadata sets field value.
func (o *SecurityEntityRiskScoreAttributes) SetEntityMetadata(v SecurityEntityMetadata) {
	o.EntityMetadata = v
}

// GetEntityName returns the EntityName field value if set, zero value otherwise.
func (o *SecurityEntityRiskScoreAttributes) GetEntityName() string {
	if o == nil || o.EntityName == nil {
		var ret string
		return ret
	}
	return *o.EntityName
}

// GetEntityNameOk returns a tuple with the EntityName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetEntityNameOk() (*string, bool) {
	if o == nil || o.EntityName == nil {
		return nil, false
	}
	return o.EntityName, true
}

// HasEntityName returns a boolean if a field has been set.
func (o *SecurityEntityRiskScoreAttributes) HasEntityName() bool {
	return o != nil && o.EntityName != nil
}

// SetEntityName gets a reference to the given string and assigns it to the EntityName field.
func (o *SecurityEntityRiskScoreAttributes) SetEntityName(v string) {
	o.EntityName = &v
}

// GetEntityProviders returns the EntityProviders field value.
func (o *SecurityEntityRiskScoreAttributes) GetEntityProviders() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.EntityProviders
}

// GetEntityProvidersOk returns a tuple with the EntityProviders field value
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetEntityProvidersOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.EntityProviders, true
}

// SetEntityProviders sets field value.
func (o *SecurityEntityRiskScoreAttributes) SetEntityProviders(v []string) {
	o.EntityProviders = v
}

// GetEntityRoles returns the EntityRoles field value if set, zero value otherwise.
func (o *SecurityEntityRiskScoreAttributes) GetEntityRoles() []string {
	if o == nil || o.EntityRoles == nil {
		var ret []string
		return ret
	}
	return o.EntityRoles
}

// GetEntityRolesOk returns a tuple with the EntityRoles field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetEntityRolesOk() (*[]string, bool) {
	if o == nil || o.EntityRoles == nil {
		return nil, false
	}
	return &o.EntityRoles, true
}

// HasEntityRoles returns a boolean if a field has been set.
func (o *SecurityEntityRiskScoreAttributes) HasEntityRoles() bool {
	return o != nil && o.EntityRoles != nil
}

// SetEntityRoles gets a reference to the given []string and assigns it to the EntityRoles field.
func (o *SecurityEntityRiskScoreAttributes) SetEntityRoles(v []string) {
	o.EntityRoles = v
}

// GetEntitySubTypes returns the EntitySubTypes field value.
func (o *SecurityEntityRiskScoreAttributes) GetEntitySubTypes() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.EntitySubTypes
}

// GetEntitySubTypesOk returns a tuple with the EntitySubTypes field value
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetEntitySubTypesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.EntitySubTypes, true
}

// SetEntitySubTypes sets field value.
func (o *SecurityEntityRiskScoreAttributes) SetEntitySubTypes(v []string) {
	o.EntitySubTypes = v
}

// GetEntityType returns the EntityType field value if set, zero value otherwise.
func (o *SecurityEntityRiskScoreAttributes) GetEntityType() string {
	if o == nil || o.EntityType == nil {
		var ret string
		return ret
	}
	return *o.EntityType
}

// GetEntityTypeOk returns a tuple with the EntityType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetEntityTypeOk() (*string, bool) {
	if o == nil || o.EntityType == nil {
		return nil, false
	}
	return o.EntityType, true
}

// HasEntityType returns a boolean if a field has been set.
func (o *SecurityEntityRiskScoreAttributes) HasEntityType() bool {
	return o != nil && o.EntityType != nil
}

// SetEntityType gets a reference to the given string and assigns it to the EntityType field.
func (o *SecurityEntityRiskScoreAttributes) SetEntityType(v string) {
	o.EntityType = &v
}

// GetEntityTypes returns the EntityTypes field value if set, zero value otherwise.
func (o *SecurityEntityRiskScoreAttributes) GetEntityTypes() []string {
	if o == nil || o.EntityTypes == nil {
		var ret []string
		return ret
	}
	return o.EntityTypes
}

// GetEntityTypesOk returns a tuple with the EntityTypes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetEntityTypesOk() (*[]string, bool) {
	if o == nil || o.EntityTypes == nil {
		return nil, false
	}
	return &o.EntityTypes, true
}

// HasEntityTypes returns a boolean if a field has been set.
func (o *SecurityEntityRiskScoreAttributes) HasEntityTypes() bool {
	return o != nil && o.EntityTypes != nil
}

// SetEntityTypes gets a reference to the given []string and assigns it to the EntityTypes field.
func (o *SecurityEntityRiskScoreAttributes) SetEntityTypes(v []string) {
	o.EntityTypes = v
}

// GetFirstDetected returns the FirstDetected field value.
func (o *SecurityEntityRiskScoreAttributes) GetFirstDetected() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.FirstDetected
}

// GetFirstDetectedOk returns a tuple with the FirstDetected field value
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetFirstDetectedOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FirstDetected, true
}

// SetFirstDetected sets field value.
func (o *SecurityEntityRiskScoreAttributes) SetFirstDetected(v int64) {
	o.FirstDetected = v
}

// GetIdentityAttributes returns the IdentityAttributes field value if set, zero value otherwise.
func (o *SecurityEntityRiskScoreAttributes) GetIdentityAttributes() SecurityEntityIdentityAttributes {
	if o == nil || o.IdentityAttributes == nil {
		var ret SecurityEntityIdentityAttributes
		return ret
	}
	return *o.IdentityAttributes
}

// GetIdentityAttributesOk returns a tuple with the IdentityAttributes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetIdentityAttributesOk() (*SecurityEntityIdentityAttributes, bool) {
	if o == nil || o.IdentityAttributes == nil {
		return nil, false
	}
	return o.IdentityAttributes, true
}

// HasIdentityAttributes returns a boolean if a field has been set.
func (o *SecurityEntityRiskScoreAttributes) HasIdentityAttributes() bool {
	return o != nil && o.IdentityAttributes != nil
}

// SetIdentityAttributes gets a reference to the given SecurityEntityIdentityAttributes and assigns it to the IdentityAttributes field.
func (o *SecurityEntityRiskScoreAttributes) SetIdentityAttributes(v SecurityEntityIdentityAttributes) {
	o.IdentityAttributes = &v
}

// GetLastActivityTitle returns the LastActivityTitle field value.
func (o *SecurityEntityRiskScoreAttributes) GetLastActivityTitle() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.LastActivityTitle
}

// GetLastActivityTitleOk returns a tuple with the LastActivityTitle field value
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetLastActivityTitleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastActivityTitle, true
}

// SetLastActivityTitle sets field value.
func (o *SecurityEntityRiskScoreAttributes) SetLastActivityTitle(v string) {
	o.LastActivityTitle = v
}

// GetLastDetected returns the LastDetected field value.
func (o *SecurityEntityRiskScoreAttributes) GetLastDetected() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.LastDetected
}

// GetLastDetectedOk returns a tuple with the LastDetected field value
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetLastDetectedOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastDetected, true
}

// SetLastDetected sets field value.
func (o *SecurityEntityRiskScoreAttributes) SetLastDetected(v int64) {
	o.LastDetected = v
}

// GetResolvedEntityId returns the ResolvedEntityId field value if set, zero value otherwise.
func (o *SecurityEntityRiskScoreAttributes) GetResolvedEntityId() string {
	if o == nil || o.ResolvedEntityId == nil {
		var ret string
		return ret
	}
	return *o.ResolvedEntityId
}

// GetResolvedEntityIdOk returns a tuple with the ResolvedEntityId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetResolvedEntityIdOk() (*string, bool) {
	if o == nil || o.ResolvedEntityId == nil {
		return nil, false
	}
	return o.ResolvedEntityId, true
}

// HasResolvedEntityId returns a boolean if a field has been set.
func (o *SecurityEntityRiskScoreAttributes) HasResolvedEntityId() bool {
	return o != nil && o.ResolvedEntityId != nil
}

// SetResolvedEntityId gets a reference to the given string and assigns it to the ResolvedEntityId field.
func (o *SecurityEntityRiskScoreAttributes) SetResolvedEntityId(v string) {
	o.ResolvedEntityId = &v
}

// GetResolvedEntityName returns the ResolvedEntityName field value if set, zero value otherwise.
func (o *SecurityEntityRiskScoreAttributes) GetResolvedEntityName() string {
	if o == nil || o.ResolvedEntityName == nil {
		var ret string
		return ret
	}
	return *o.ResolvedEntityName
}

// GetResolvedEntityNameOk returns a tuple with the ResolvedEntityName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetResolvedEntityNameOk() (*string, bool) {
	if o == nil || o.ResolvedEntityName == nil {
		return nil, false
	}
	return o.ResolvedEntityName, true
}

// HasResolvedEntityName returns a boolean if a field has been set.
func (o *SecurityEntityRiskScoreAttributes) HasResolvedEntityName() bool {
	return o != nil && o.ResolvedEntityName != nil
}

// SetResolvedEntityName gets a reference to the given string and assigns it to the ResolvedEntityName field.
func (o *SecurityEntityRiskScoreAttributes) SetResolvedEntityName(v string) {
	o.ResolvedEntityName = &v
}

// GetResourceIDs returns the ResourceIDs field value if set, zero value otherwise.
func (o *SecurityEntityRiskScoreAttributes) GetResourceIDs() []string {
	if o == nil || o.ResourceIDs == nil {
		var ret []string
		return ret
	}
	return o.ResourceIDs
}

// GetResourceIDsOk returns a tuple with the ResourceIDs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetResourceIDsOk() (*[]string, bool) {
	if o == nil || o.ResourceIDs == nil {
		return nil, false
	}
	return &o.ResourceIDs, true
}

// HasResourceIDs returns a boolean if a field has been set.
func (o *SecurityEntityRiskScoreAttributes) HasResourceIDs() bool {
	return o != nil && o.ResourceIDs != nil
}

// SetResourceIDs gets a reference to the given []string and assigns it to the ResourceIDs field.
func (o *SecurityEntityRiskScoreAttributes) SetResourceIDs(v []string) {
	o.ResourceIDs = v
}

// GetRiskScore returns the RiskScore field value.
func (o *SecurityEntityRiskScoreAttributes) GetRiskScore() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.RiskScore
}

// GetRiskScoreOk returns a tuple with the RiskScore field value
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetRiskScoreOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RiskScore, true
}

// SetRiskScore sets field value.
func (o *SecurityEntityRiskScoreAttributes) SetRiskScore(v float64) {
	o.RiskScore = v
}

// GetRiskScoreEvolution returns the RiskScoreEvolution field value.
func (o *SecurityEntityRiskScoreAttributes) GetRiskScoreEvolution() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.RiskScoreEvolution
}

// GetRiskScoreEvolutionOk returns a tuple with the RiskScoreEvolution field value
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetRiskScoreEvolutionOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RiskScoreEvolution, true
}

// SetRiskScoreEvolution sets field value.
func (o *SecurityEntityRiskScoreAttributes) SetRiskScoreEvolution(v float64) {
	o.RiskScoreEvolution = v
}

// GetSeverity returns the Severity field value.
func (o *SecurityEntityRiskScoreAttributes) GetSeverity() SecurityEntityRiskScoreAttributesSeverity {
	if o == nil {
		var ret SecurityEntityRiskScoreAttributesSeverity
		return ret
	}
	return o.Severity
}

// GetSeverityOk returns a tuple with the Severity field value
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetSeverityOk() (*SecurityEntityRiskScoreAttributesSeverity, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Severity, true
}

// SetSeverity sets field value.
func (o *SecurityEntityRiskScoreAttributes) SetSeverity(v SecurityEntityRiskScoreAttributesSeverity) {
	o.Severity = v
}

// GetSignalsDetected returns the SignalsDetected field value.
func (o *SecurityEntityRiskScoreAttributes) GetSignalsDetected() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.SignalsDetected
}

// GetSignalsDetectedOk returns a tuple with the SignalsDetected field value
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetSignalsDetectedOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SignalsDetected, true
}

// SetSignalsDetected sets field value.
func (o *SecurityEntityRiskScoreAttributes) SetSignalsDetected(v int64) {
	o.SignalsDetected = v
}

// GetTopContributorNames returns the TopContributorNames field value if set, zero value otherwise.
func (o *SecurityEntityRiskScoreAttributes) GetTopContributorNames() []string {
	if o == nil || o.TopContributorNames == nil {
		var ret []string
		return ret
	}
	return o.TopContributorNames
}

// GetTopContributorNamesOk returns a tuple with the TopContributorNames field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetTopContributorNamesOk() (*[]string, bool) {
	if o == nil || o.TopContributorNames == nil {
		return nil, false
	}
	return &o.TopContributorNames, true
}

// HasTopContributorNames returns a boolean if a field has been set.
func (o *SecurityEntityRiskScoreAttributes) HasTopContributorNames() bool {
	return o != nil && o.TopContributorNames != nil
}

// SetTopContributorNames gets a reference to the given []string and assigns it to the TopContributorNames field.
func (o *SecurityEntityRiskScoreAttributes) SetTopContributorNames(v []string) {
	o.TopContributorNames = v
}

// GetTopContributorScores returns the TopContributorScores field value if set, zero value otherwise.
func (o *SecurityEntityRiskScoreAttributes) GetTopContributorScores() []float64 {
	if o == nil || o.TopContributorScores == nil {
		var ret []float64
		return ret
	}
	return o.TopContributorScores
}

// GetTopContributorScoresOk returns a tuple with the TopContributorScores field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityEntityRiskScoreAttributes) GetTopContributorScoresOk() (*[]float64, bool) {
	if o == nil || o.TopContributorScores == nil {
		return nil, false
	}
	return &o.TopContributorScores, true
}

// HasTopContributorScores returns a boolean if a field has been set.
func (o *SecurityEntityRiskScoreAttributes) HasTopContributorScores() bool {
	return o != nil && o.TopContributorScores != nil
}

// SetTopContributorScores gets a reference to the given []float64 and assigns it to the TopContributorScores field.
func (o *SecurityEntityRiskScoreAttributes) SetTopContributorScores(v []float64) {
	o.TopContributorScores = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityEntityRiskScoreAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["accountIds"] = o.AccountIds
	if o.BaseRiskScore != nil {
		toSerialize["baseRiskScore"] = o.BaseRiskScore
	}
	if o.ChildEntityCount != nil {
		toSerialize["childEntityCount"] = o.ChildEntityCount
	}
	toSerialize["configRisks"] = o.ConfigRisks
	toSerialize["entityMetadata"] = o.EntityMetadata
	if o.EntityName != nil {
		toSerialize["entityName"] = o.EntityName
	}
	toSerialize["entityProviders"] = o.EntityProviders
	if o.EntityRoles != nil {
		toSerialize["entityRoles"] = o.EntityRoles
	}
	toSerialize["entitySubTypes"] = o.EntitySubTypes
	if o.EntityType != nil {
		toSerialize["entityType"] = o.EntityType
	}
	if o.EntityTypes != nil {
		toSerialize["entityTypes"] = o.EntityTypes
	}
	toSerialize["firstDetected"] = o.FirstDetected
	if o.IdentityAttributes != nil {
		toSerialize["identityAttributes"] = o.IdentityAttributes
	}
	toSerialize["lastActivityTitle"] = o.LastActivityTitle
	toSerialize["lastDetected"] = o.LastDetected
	if o.ResolvedEntityId != nil {
		toSerialize["resolvedEntityID"] = o.ResolvedEntityId
	}
	if o.ResolvedEntityName != nil {
		toSerialize["resolvedEntityName"] = o.ResolvedEntityName
	}
	if o.ResourceIDs != nil {
		toSerialize["resourceIDs"] = o.ResourceIDs
	}
	toSerialize["riskScore"] = o.RiskScore
	toSerialize["riskScoreEvolution"] = o.RiskScoreEvolution
	toSerialize["severity"] = o.Severity
	toSerialize["signalsDetected"] = o.SignalsDetected
	if o.TopContributorNames != nil {
		toSerialize["topContributorNames"] = o.TopContributorNames
	}
	if o.TopContributorScores != nil {
		toSerialize["topContributorScores"] = o.TopContributorScores
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityEntityRiskScoreAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AccountIds           *[]string                                  `json:"accountIds"`
		BaseRiskScore        *float64                                   `json:"baseRiskScore,omitempty"`
		ChildEntityCount     *int64                                     `json:"childEntityCount,omitempty"`
		ConfigRisks          *SecurityEntityConfigRisks                 `json:"configRisks"`
		EntityMetadata       *SecurityEntityMetadata                    `json:"entityMetadata"`
		EntityName           *string                                    `json:"entityName,omitempty"`
		EntityProviders      *[]string                                  `json:"entityProviders"`
		EntityRoles          []string                                   `json:"entityRoles,omitempty"`
		EntitySubTypes       *[]string                                  `json:"entitySubTypes"`
		EntityType           *string                                    `json:"entityType,omitempty"`
		EntityTypes          []string                                   `json:"entityTypes,omitempty"`
		FirstDetected        *int64                                     `json:"firstDetected"`
		IdentityAttributes   *SecurityEntityIdentityAttributes          `json:"identityAttributes,omitempty"`
		LastActivityTitle    *string                                    `json:"lastActivityTitle"`
		LastDetected         *int64                                     `json:"lastDetected"`
		ResolvedEntityId     *string                                    `json:"resolvedEntityID,omitempty"`
		ResolvedEntityName   *string                                    `json:"resolvedEntityName,omitempty"`
		ResourceIDs          []string                                   `json:"resourceIDs,omitempty"`
		RiskScore            *float64                                   `json:"riskScore"`
		RiskScoreEvolution   *float64                                   `json:"riskScoreEvolution"`
		Severity             *SecurityEntityRiskScoreAttributesSeverity `json:"severity"`
		SignalsDetected      *int64                                     `json:"signalsDetected"`
		TopContributorNames  []string                                   `json:"topContributorNames,omitempty"`
		TopContributorScores []float64                                  `json:"topContributorScores,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.AccountIds == nil {
		return fmt.Errorf("required field accountIds missing")
	}
	if all.ConfigRisks == nil {
		return fmt.Errorf("required field configRisks missing")
	}
	if all.EntityMetadata == nil {
		return fmt.Errorf("required field entityMetadata missing")
	}
	if all.EntityProviders == nil {
		return fmt.Errorf("required field entityProviders missing")
	}
	if all.EntitySubTypes == nil {
		return fmt.Errorf("required field entitySubTypes missing")
	}
	if all.FirstDetected == nil {
		return fmt.Errorf("required field firstDetected missing")
	}
	if all.LastActivityTitle == nil {
		return fmt.Errorf("required field lastActivityTitle missing")
	}
	if all.LastDetected == nil {
		return fmt.Errorf("required field lastDetected missing")
	}
	if all.RiskScore == nil {
		return fmt.Errorf("required field riskScore missing")
	}
	if all.RiskScoreEvolution == nil {
		return fmt.Errorf("required field riskScoreEvolution missing")
	}
	if all.Severity == nil {
		return fmt.Errorf("required field severity missing")
	}
	if all.SignalsDetected == nil {
		return fmt.Errorf("required field signalsDetected missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"accountIds", "baseRiskScore", "childEntityCount", "configRisks", "entityMetadata", "entityName", "entityProviders", "entityRoles", "entitySubTypes", "entityType", "entityTypes", "firstDetected", "identityAttributes", "lastActivityTitle", "lastDetected", "resolvedEntityID", "resolvedEntityName", "resourceIDs", "riskScore", "riskScoreEvolution", "severity", "signalsDetected", "topContributorNames", "topContributorScores"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AccountIds = *all.AccountIds
	o.BaseRiskScore = all.BaseRiskScore
	o.ChildEntityCount = all.ChildEntityCount
	if all.ConfigRisks.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ConfigRisks = *all.ConfigRisks
	if all.EntityMetadata.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.EntityMetadata = *all.EntityMetadata
	o.EntityName = all.EntityName
	o.EntityProviders = *all.EntityProviders
	o.EntityRoles = all.EntityRoles
	o.EntitySubTypes = *all.EntitySubTypes
	o.EntityType = all.EntityType
	o.EntityTypes = all.EntityTypes
	o.FirstDetected = *all.FirstDetected
	if all.IdentityAttributes != nil && all.IdentityAttributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.IdentityAttributes = all.IdentityAttributes
	o.LastActivityTitle = *all.LastActivityTitle
	o.LastDetected = *all.LastDetected
	o.ResolvedEntityId = all.ResolvedEntityId
	o.ResolvedEntityName = all.ResolvedEntityName
	o.ResourceIDs = all.ResourceIDs
	o.RiskScore = *all.RiskScore
	o.RiskScoreEvolution = *all.RiskScoreEvolution
	if !all.Severity.IsValid() {
		hasInvalidField = true
	} else {
		o.Severity = *all.Severity
	}
	o.SignalsDetected = *all.SignalsDetected
	o.TopContributorNames = all.TopContributorNames
	o.TopContributorScores = all.TopContributorScores

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
