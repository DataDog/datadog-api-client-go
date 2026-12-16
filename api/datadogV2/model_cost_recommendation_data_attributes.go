// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CostRecommendationDataAttributes Attributes describing a single cost recommendation.
type CostRecommendationDataAttributes struct {
	// Cloud provider of the resource, the same value as the `@cloud_provider` attribute.
	CloudProvider *string `json:"cloud_provider,omitempty"`
	// The parts of the recommendation's attributes selected by the request's `@` `projection` paths,
	// with the event's structure and JSON types: `custom.a.b` holds the attribute `@a.b`. Present only
	// when the request has `projection` and a path matched.
	Custom map[string]interface{} `json:"custom,omitempty"`
	// Current daily cost of the resource, the same amount as the `@daily_cost` attribute. Multiply by 30
	// for a monthly amount or by 365 for a yearly amount.
	DailyCost *CostRecommendationDataAttributesDailyCost `json:"daily_cost,omitempty"`
	// Datadog resource key identifying the recommended resource.
	DdResourceKey *string `json:"dd_resource_key,omitempty"`
	// Effort to apply the recommendation (`low`, `medium`, or `high`), the same value as the `@effort`
	// attribute. Sort by `@effort_ordinal` to order by effort.
	Effort *string `json:"effort,omitempty"`
	// Selected recommendation fields. Omitted when no requested fields match.
	// Deprecated: use `projection` and the `custom` attribute instead.
	// Deprecated
	ExtraFields []CostRecommendationExtraField `json:"extra_fields,omitempty"`
	// Estimated daily savings if the recommendation is applied, the same amount as the
	// `@potential_daily_savings` attribute. Multiply by 30 for a monthly amount or by 365 for a yearly
	// amount. For the amount in the currency of the cloud bill, add
	// `@potential_daily_savings_details.bill.*` to the search `projection`.
	PotentialDailySavings *CostRecommendationDataAttributesPotentialDailySavings `json:"potential_daily_savings,omitempty"`
	// The kind of recommendation (for example, `terminate` or `rightsize`).
	RecommendationType *string `json:"recommendation_type,omitempty"`
	// ID of the recommender that produced the recommendation (for example,
	// `aws_ec2_instance_downsize`).
	RecommenderId *string `json:"recommender_id,omitempty"`
	// Cloud provider identifier of the resource.
	ResourceId *string `json:"resource_id,omitempty"`
	// Resource type (for example, `aws_ec2_instance`).
	ResourceType *string `json:"resource_type,omitempty"`
	// Risk of applying the recommendation (`low`, `medium`, or `high`), the same value as the `@risk`
	// attribute. Sort by `@risk_ordinal` to order by risk.
	Risk *string `json:"risk,omitempty"`
	// Status of the recommendation (for example, `Open`, `In Progress`, `Completed`, or `Dismissed`).
	// When the time range holds only the latest generation, this is the live status, including
	// dismissals and work item changes made in the last few minutes; the `@status` attribute can lag
	// behind it by up to about 3 minutes. Otherwise, for any range that includes an older generation
	// (even one alone), it is the status stored with the row, the same value as `@status`.
	Status *string `json:"status,omitempty"`
	// The tags selected by the request's bare `projection` paths, by tag key: `tag.env` holds the values
	// of the tag `env`. Present only when the request has `projection` and a tag matched.
	Tag map[string][]string `json:"tag,omitempty"`
	// Tags attached to the recommended resource.
	Tags []string `json:"tags,omitempty"`
	// Time of the generation this row comes from. Recommendations are generated once a day, so a
	// request over several days returns one row per recommendation per generation.
	Timestamp *time.Time `json:"timestamp,omitempty"`
	// The Cloud Cost Management work item tracking the recommendation. Omitted when the recommendation
	// has no work item. Use its `key` with the Case Management API to read or update the work item.
	WorkItem *CostRecommendationWorkItem `json:"work_item,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCostRecommendationDataAttributes instantiates a new CostRecommendationDataAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCostRecommendationDataAttributes() *CostRecommendationDataAttributes {
	this := CostRecommendationDataAttributes{}
	return &this
}

// NewCostRecommendationDataAttributesWithDefaults instantiates a new CostRecommendationDataAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCostRecommendationDataAttributesWithDefaults() *CostRecommendationDataAttributes {
	this := CostRecommendationDataAttributes{}
	return &this
}

// GetCloudProvider returns the CloudProvider field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetCloudProvider() string {
	if o == nil || o.CloudProvider == nil {
		var ret string
		return ret
	}
	return *o.CloudProvider
}

// GetCloudProviderOk returns a tuple with the CloudProvider field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetCloudProviderOk() (*string, bool) {
	if o == nil || o.CloudProvider == nil {
		return nil, false
	}
	return o.CloudProvider, true
}

// HasCloudProvider returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasCloudProvider() bool {
	return o != nil && o.CloudProvider != nil
}

// SetCloudProvider gets a reference to the given string and assigns it to the CloudProvider field.
func (o *CostRecommendationDataAttributes) SetCloudProvider(v string) {
	o.CloudProvider = &v
}

// GetCustom returns the Custom field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetCustom() map[string]interface{} {
	if o == nil || o.Custom == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Custom
}

// GetCustomOk returns a tuple with the Custom field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetCustomOk() (*map[string]interface{}, bool) {
	if o == nil || o.Custom == nil {
		return nil, false
	}
	return &o.Custom, true
}

// HasCustom returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasCustom() bool {
	return o != nil && o.Custom != nil
}

// SetCustom gets a reference to the given map[string]interface{} and assigns it to the Custom field.
func (o *CostRecommendationDataAttributes) SetCustom(v map[string]interface{}) {
	o.Custom = v
}

// GetDailyCost returns the DailyCost field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetDailyCost() CostRecommendationDataAttributesDailyCost {
	if o == nil || o.DailyCost == nil {
		var ret CostRecommendationDataAttributesDailyCost
		return ret
	}
	return *o.DailyCost
}

// GetDailyCostOk returns a tuple with the DailyCost field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetDailyCostOk() (*CostRecommendationDataAttributesDailyCost, bool) {
	if o == nil || o.DailyCost == nil {
		return nil, false
	}
	return o.DailyCost, true
}

// HasDailyCost returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasDailyCost() bool {
	return o != nil && o.DailyCost != nil
}

// SetDailyCost gets a reference to the given CostRecommendationDataAttributesDailyCost and assigns it to the DailyCost field.
func (o *CostRecommendationDataAttributes) SetDailyCost(v CostRecommendationDataAttributesDailyCost) {
	o.DailyCost = &v
}

// GetDdResourceKey returns the DdResourceKey field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetDdResourceKey() string {
	if o == nil || o.DdResourceKey == nil {
		var ret string
		return ret
	}
	return *o.DdResourceKey
}

// GetDdResourceKeyOk returns a tuple with the DdResourceKey field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetDdResourceKeyOk() (*string, bool) {
	if o == nil || o.DdResourceKey == nil {
		return nil, false
	}
	return o.DdResourceKey, true
}

// HasDdResourceKey returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasDdResourceKey() bool {
	return o != nil && o.DdResourceKey != nil
}

// SetDdResourceKey gets a reference to the given string and assigns it to the DdResourceKey field.
func (o *CostRecommendationDataAttributes) SetDdResourceKey(v string) {
	o.DdResourceKey = &v
}

// GetEffort returns the Effort field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetEffort() string {
	if o == nil || o.Effort == nil {
		var ret string
		return ret
	}
	return *o.Effort
}

// GetEffortOk returns a tuple with the Effort field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetEffortOk() (*string, bool) {
	if o == nil || o.Effort == nil {
		return nil, false
	}
	return o.Effort, true
}

// HasEffort returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasEffort() bool {
	return o != nil && o.Effort != nil
}

// SetEffort gets a reference to the given string and assigns it to the Effort field.
func (o *CostRecommendationDataAttributes) SetEffort(v string) {
	o.Effort = &v
}

// GetExtraFields returns the ExtraFields field value if set, zero value otherwise.
// Deprecated
func (o *CostRecommendationDataAttributes) GetExtraFields() []CostRecommendationExtraField {
	if o == nil || o.ExtraFields == nil {
		var ret []CostRecommendationExtraField
		return ret
	}
	return o.ExtraFields
}

// GetExtraFieldsOk returns a tuple with the ExtraFields field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *CostRecommendationDataAttributes) GetExtraFieldsOk() (*[]CostRecommendationExtraField, bool) {
	if o == nil || o.ExtraFields == nil {
		return nil, false
	}
	return &o.ExtraFields, true
}

// HasExtraFields returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasExtraFields() bool {
	return o != nil && o.ExtraFields != nil
}

// SetExtraFields gets a reference to the given []CostRecommendationExtraField and assigns it to the ExtraFields field.
// Deprecated
func (o *CostRecommendationDataAttributes) SetExtraFields(v []CostRecommendationExtraField) {
	o.ExtraFields = v
}

// GetPotentialDailySavings returns the PotentialDailySavings field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetPotentialDailySavings() CostRecommendationDataAttributesPotentialDailySavings {
	if o == nil || o.PotentialDailySavings == nil {
		var ret CostRecommendationDataAttributesPotentialDailySavings
		return ret
	}
	return *o.PotentialDailySavings
}

// GetPotentialDailySavingsOk returns a tuple with the PotentialDailySavings field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetPotentialDailySavingsOk() (*CostRecommendationDataAttributesPotentialDailySavings, bool) {
	if o == nil || o.PotentialDailySavings == nil {
		return nil, false
	}
	return o.PotentialDailySavings, true
}

// HasPotentialDailySavings returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasPotentialDailySavings() bool {
	return o != nil && o.PotentialDailySavings != nil
}

// SetPotentialDailySavings gets a reference to the given CostRecommendationDataAttributesPotentialDailySavings and assigns it to the PotentialDailySavings field.
func (o *CostRecommendationDataAttributes) SetPotentialDailySavings(v CostRecommendationDataAttributesPotentialDailySavings) {
	o.PotentialDailySavings = &v
}

// GetRecommendationType returns the RecommendationType field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetRecommendationType() string {
	if o == nil || o.RecommendationType == nil {
		var ret string
		return ret
	}
	return *o.RecommendationType
}

// GetRecommendationTypeOk returns a tuple with the RecommendationType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetRecommendationTypeOk() (*string, bool) {
	if o == nil || o.RecommendationType == nil {
		return nil, false
	}
	return o.RecommendationType, true
}

// HasRecommendationType returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasRecommendationType() bool {
	return o != nil && o.RecommendationType != nil
}

// SetRecommendationType gets a reference to the given string and assigns it to the RecommendationType field.
func (o *CostRecommendationDataAttributes) SetRecommendationType(v string) {
	o.RecommendationType = &v
}

// GetRecommenderId returns the RecommenderId field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetRecommenderId() string {
	if o == nil || o.RecommenderId == nil {
		var ret string
		return ret
	}
	return *o.RecommenderId
}

// GetRecommenderIdOk returns a tuple with the RecommenderId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetRecommenderIdOk() (*string, bool) {
	if o == nil || o.RecommenderId == nil {
		return nil, false
	}
	return o.RecommenderId, true
}

// HasRecommenderId returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasRecommenderId() bool {
	return o != nil && o.RecommenderId != nil
}

// SetRecommenderId gets a reference to the given string and assigns it to the RecommenderId field.
func (o *CostRecommendationDataAttributes) SetRecommenderId(v string) {
	o.RecommenderId = &v
}

// GetResourceId returns the ResourceId field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetResourceId() string {
	if o == nil || o.ResourceId == nil {
		var ret string
		return ret
	}
	return *o.ResourceId
}

// GetResourceIdOk returns a tuple with the ResourceId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetResourceIdOk() (*string, bool) {
	if o == nil || o.ResourceId == nil {
		return nil, false
	}
	return o.ResourceId, true
}

// HasResourceId returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasResourceId() bool {
	return o != nil && o.ResourceId != nil
}

// SetResourceId gets a reference to the given string and assigns it to the ResourceId field.
func (o *CostRecommendationDataAttributes) SetResourceId(v string) {
	o.ResourceId = &v
}

// GetResourceType returns the ResourceType field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetResourceType() string {
	if o == nil || o.ResourceType == nil {
		var ret string
		return ret
	}
	return *o.ResourceType
}

// GetResourceTypeOk returns a tuple with the ResourceType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetResourceTypeOk() (*string, bool) {
	if o == nil || o.ResourceType == nil {
		return nil, false
	}
	return o.ResourceType, true
}

// HasResourceType returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasResourceType() bool {
	return o != nil && o.ResourceType != nil
}

// SetResourceType gets a reference to the given string and assigns it to the ResourceType field.
func (o *CostRecommendationDataAttributes) SetResourceType(v string) {
	o.ResourceType = &v
}

// GetRisk returns the Risk field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetRisk() string {
	if o == nil || o.Risk == nil {
		var ret string
		return ret
	}
	return *o.Risk
}

// GetRiskOk returns a tuple with the Risk field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetRiskOk() (*string, bool) {
	if o == nil || o.Risk == nil {
		return nil, false
	}
	return o.Risk, true
}

// HasRisk returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasRisk() bool {
	return o != nil && o.Risk != nil
}

// SetRisk gets a reference to the given string and assigns it to the Risk field.
func (o *CostRecommendationDataAttributes) SetRisk(v string) {
	o.Risk = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetStatus() string {
	if o == nil || o.Status == nil {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetStatusOk() (*string, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *CostRecommendationDataAttributes) SetStatus(v string) {
	o.Status = &v
}

// GetTag returns the Tag field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetTag() map[string][]string {
	if o == nil || o.Tag == nil {
		var ret map[string][]string
		return ret
	}
	return o.Tag
}

// GetTagOk returns a tuple with the Tag field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetTagOk() (*map[string][]string, bool) {
	if o == nil || o.Tag == nil {
		return nil, false
	}
	return &o.Tag, true
}

// HasTag returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasTag() bool {
	return o != nil && o.Tag != nil
}

// SetTag gets a reference to the given map[string][]string and assigns it to the Tag field.
func (o *CostRecommendationDataAttributes) SetTag(v map[string][]string) {
	o.Tag = v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *CostRecommendationDataAttributes) SetTags(v []string) {
	o.Tags = v
}

// GetTimestamp returns the Timestamp field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetTimestamp() time.Time {
	if o == nil || o.Timestamp == nil {
		var ret time.Time
		return ret
	}
	return *o.Timestamp
}

// GetTimestampOk returns a tuple with the Timestamp field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetTimestampOk() (*time.Time, bool) {
	if o == nil || o.Timestamp == nil {
		return nil, false
	}
	return o.Timestamp, true
}

// HasTimestamp returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasTimestamp() bool {
	return o != nil && o.Timestamp != nil
}

// SetTimestamp gets a reference to the given time.Time and assigns it to the Timestamp field.
func (o *CostRecommendationDataAttributes) SetTimestamp(v time.Time) {
	o.Timestamp = &v
}

// GetWorkItem returns the WorkItem field value if set, zero value otherwise.
func (o *CostRecommendationDataAttributes) GetWorkItem() CostRecommendationWorkItem {
	if o == nil || o.WorkItem == nil {
		var ret CostRecommendationWorkItem
		return ret
	}
	return *o.WorkItem
}

// GetWorkItemOk returns a tuple with the WorkItem field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributes) GetWorkItemOk() (*CostRecommendationWorkItem, bool) {
	if o == nil || o.WorkItem == nil {
		return nil, false
	}
	return o.WorkItem, true
}

// HasWorkItem returns a boolean if a field has been set.
func (o *CostRecommendationDataAttributes) HasWorkItem() bool {
	return o != nil && o.WorkItem != nil
}

// SetWorkItem gets a reference to the given CostRecommendationWorkItem and assigns it to the WorkItem field.
func (o *CostRecommendationDataAttributes) SetWorkItem(v CostRecommendationWorkItem) {
	o.WorkItem = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CostRecommendationDataAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CloudProvider != nil {
		toSerialize["cloud_provider"] = o.CloudProvider
	}
	if o.Custom != nil {
		toSerialize["custom"] = o.Custom
	}
	if o.DailyCost != nil {
		toSerialize["daily_cost"] = o.DailyCost
	}
	if o.DdResourceKey != nil {
		toSerialize["dd_resource_key"] = o.DdResourceKey
	}
	if o.Effort != nil {
		toSerialize["effort"] = o.Effort
	}
	if o.ExtraFields != nil {
		toSerialize["extra_fields"] = o.ExtraFields
	}
	if o.PotentialDailySavings != nil {
		toSerialize["potential_daily_savings"] = o.PotentialDailySavings
	}
	if o.RecommendationType != nil {
		toSerialize["recommendation_type"] = o.RecommendationType
	}
	if o.RecommenderId != nil {
		toSerialize["recommender_id"] = o.RecommenderId
	}
	if o.ResourceId != nil {
		toSerialize["resource_id"] = o.ResourceId
	}
	if o.ResourceType != nil {
		toSerialize["resource_type"] = o.ResourceType
	}
	if o.Risk != nil {
		toSerialize["risk"] = o.Risk
	}
	if o.Status != nil {
		toSerialize["status"] = o.Status
	}
	if o.Tag != nil {
		toSerialize["tag"] = o.Tag
	}
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	if o.Timestamp != nil {
		if o.Timestamp.Nanosecond() == 0 {
			toSerialize["timestamp"] = o.Timestamp.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["timestamp"] = o.Timestamp.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.WorkItem != nil {
		toSerialize["work_item"] = o.WorkItem
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CostRecommendationDataAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CloudProvider         *string                                                `json:"cloud_provider,omitempty"`
		Custom                map[string]interface{}                                 `json:"custom,omitempty"`
		DailyCost             *CostRecommendationDataAttributesDailyCost             `json:"daily_cost,omitempty"`
		DdResourceKey         *string                                                `json:"dd_resource_key,omitempty"`
		Effort                *string                                                `json:"effort,omitempty"`
		ExtraFields           []CostRecommendationExtraField                         `json:"extra_fields,omitempty"`
		PotentialDailySavings *CostRecommendationDataAttributesPotentialDailySavings `json:"potential_daily_savings,omitempty"`
		RecommendationType    *string                                                `json:"recommendation_type,omitempty"`
		RecommenderId         *string                                                `json:"recommender_id,omitempty"`
		ResourceId            *string                                                `json:"resource_id,omitempty"`
		ResourceType          *string                                                `json:"resource_type,omitempty"`
		Risk                  *string                                                `json:"risk,omitempty"`
		Status                *string                                                `json:"status,omitempty"`
		Tag                   map[string][]string                                    `json:"tag,omitempty"`
		Tags                  []string                                               `json:"tags,omitempty"`
		Timestamp             *time.Time                                             `json:"timestamp,omitempty"`
		WorkItem              *CostRecommendationWorkItem                            `json:"work_item,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cloud_provider", "custom", "daily_cost", "dd_resource_key", "effort", "extra_fields", "potential_daily_savings", "recommendation_type", "recommender_id", "resource_id", "resource_type", "risk", "status", "tag", "tags", "timestamp", "work_item"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CloudProvider = all.CloudProvider
	o.Custom = all.Custom
	if all.DailyCost != nil && all.DailyCost.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.DailyCost = all.DailyCost
	o.DdResourceKey = all.DdResourceKey
	o.Effort = all.Effort
	o.ExtraFields = all.ExtraFields
	if all.PotentialDailySavings != nil && all.PotentialDailySavings.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.PotentialDailySavings = all.PotentialDailySavings
	o.RecommendationType = all.RecommendationType
	o.RecommenderId = all.RecommenderId
	o.ResourceId = all.ResourceId
	o.ResourceType = all.ResourceType
	o.Risk = all.Risk
	o.Status = all.Status
	o.Tag = all.Tag
	o.Tags = all.Tags
	o.Timestamp = all.Timestamp
	if all.WorkItem != nil && all.WorkItem.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.WorkItem = all.WorkItem

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
