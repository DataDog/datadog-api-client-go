// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CommitmentsListMeta Metadata for a commitments list response.
type CommitmentsListMeta struct {
	// Unit metadata for a numeric metric. Unset fields are omitted, and the unit is `null` when it is unknown.
	CommittedSpendUnit NullableCommitmentsUnit `json:"committed_spend_unit,omitempty"`
	// Unit metadata for a numeric metric. Unset fields are omitted, and the unit is `null` when it is unknown.
	CostUnit NullableCommitmentsUnit `json:"cost_unit,omitempty"`
	// Metadata export health of each GCP billing account tied to the returned commitments.
	MetadataExports []CommitmentsGcpMetadataExportStatus `json:"metadata_exports,omitempty"`
	// Whether Azure cost data lacks the unused cost of some commitments, for example when an export is
	// scoped below the billing profile. When `true`, utilization is overstated.
	UnusedCostUnavailable *bool `json:"unused_cost_unavailable,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCommitmentsListMeta instantiates a new CommitmentsListMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCommitmentsListMeta() *CommitmentsListMeta {
	this := CommitmentsListMeta{}
	return &this
}

// NewCommitmentsListMetaWithDefaults instantiates a new CommitmentsListMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCommitmentsListMetaWithDefaults() *CommitmentsListMeta {
	this := CommitmentsListMeta{}
	return &this
}

// GetCommittedSpendUnit returns the CommittedSpendUnit field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CommitmentsListMeta) GetCommittedSpendUnit() CommitmentsUnit {
	if o == nil || o.CommittedSpendUnit.Get() == nil {
		var ret CommitmentsUnit
		return ret
	}
	return *o.CommittedSpendUnit.Get()
}

// GetCommittedSpendUnitOk returns a tuple with the CommittedSpendUnit field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CommitmentsListMeta) GetCommittedSpendUnitOk() (*CommitmentsUnit, bool) {
	if o == nil {
		return nil, false
	}
	return o.CommittedSpendUnit.Get(), o.CommittedSpendUnit.IsSet()
}

// HasCommittedSpendUnit returns a boolean if a field has been set.
func (o *CommitmentsListMeta) HasCommittedSpendUnit() bool {
	return o != nil && o.CommittedSpendUnit.IsSet()
}

// SetCommittedSpendUnit gets a reference to the given NullableCommitmentsUnit and assigns it to the CommittedSpendUnit field.
func (o *CommitmentsListMeta) SetCommittedSpendUnit(v CommitmentsUnit) {
	o.CommittedSpendUnit.Set(&v)
}

// SetCommittedSpendUnitNil sets the value for CommittedSpendUnit to be an explicit nil.
func (o *CommitmentsListMeta) SetCommittedSpendUnitNil() {
	o.CommittedSpendUnit.Set(nil)
}

// UnsetCommittedSpendUnit ensures that no value is present for CommittedSpendUnit, not even an explicit nil.
func (o *CommitmentsListMeta) UnsetCommittedSpendUnit() {
	o.CommittedSpendUnit.Unset()
}

// GetCostUnit returns the CostUnit field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CommitmentsListMeta) GetCostUnit() CommitmentsUnit {
	if o == nil || o.CostUnit.Get() == nil {
		var ret CommitmentsUnit
		return ret
	}
	return *o.CostUnit.Get()
}

// GetCostUnitOk returns a tuple with the CostUnit field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CommitmentsListMeta) GetCostUnitOk() (*CommitmentsUnit, bool) {
	if o == nil {
		return nil, false
	}
	return o.CostUnit.Get(), o.CostUnit.IsSet()
}

// HasCostUnit returns a boolean if a field has been set.
func (o *CommitmentsListMeta) HasCostUnit() bool {
	return o != nil && o.CostUnit.IsSet()
}

// SetCostUnit gets a reference to the given NullableCommitmentsUnit and assigns it to the CostUnit field.
func (o *CommitmentsListMeta) SetCostUnit(v CommitmentsUnit) {
	o.CostUnit.Set(&v)
}

// SetCostUnitNil sets the value for CostUnit to be an explicit nil.
func (o *CommitmentsListMeta) SetCostUnitNil() {
	o.CostUnit.Set(nil)
}

// UnsetCostUnit ensures that no value is present for CostUnit, not even an explicit nil.
func (o *CommitmentsListMeta) UnsetCostUnit() {
	o.CostUnit.Unset()
}

// GetMetadataExports returns the MetadataExports field value if set, zero value otherwise.
func (o *CommitmentsListMeta) GetMetadataExports() []CommitmentsGcpMetadataExportStatus {
	if o == nil || o.MetadataExports == nil {
		var ret []CommitmentsGcpMetadataExportStatus
		return ret
	}
	return o.MetadataExports
}

// GetMetadataExportsOk returns a tuple with the MetadataExports field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CommitmentsListMeta) GetMetadataExportsOk() (*[]CommitmentsGcpMetadataExportStatus, bool) {
	if o == nil || o.MetadataExports == nil {
		return nil, false
	}
	return &o.MetadataExports, true
}

// HasMetadataExports returns a boolean if a field has been set.
func (o *CommitmentsListMeta) HasMetadataExports() bool {
	return o != nil && o.MetadataExports != nil
}

// SetMetadataExports gets a reference to the given []CommitmentsGcpMetadataExportStatus and assigns it to the MetadataExports field.
func (o *CommitmentsListMeta) SetMetadataExports(v []CommitmentsGcpMetadataExportStatus) {
	o.MetadataExports = v
}

// GetUnusedCostUnavailable returns the UnusedCostUnavailable field value if set, zero value otherwise.
func (o *CommitmentsListMeta) GetUnusedCostUnavailable() bool {
	if o == nil || o.UnusedCostUnavailable == nil {
		var ret bool
		return ret
	}
	return *o.UnusedCostUnavailable
}

// GetUnusedCostUnavailableOk returns a tuple with the UnusedCostUnavailable field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CommitmentsListMeta) GetUnusedCostUnavailableOk() (*bool, bool) {
	if o == nil || o.UnusedCostUnavailable == nil {
		return nil, false
	}
	return o.UnusedCostUnavailable, true
}

// HasUnusedCostUnavailable returns a boolean if a field has been set.
func (o *CommitmentsListMeta) HasUnusedCostUnavailable() bool {
	return o != nil && o.UnusedCostUnavailable != nil
}

// SetUnusedCostUnavailable gets a reference to the given bool and assigns it to the UnusedCostUnavailable field.
func (o *CommitmentsListMeta) SetUnusedCostUnavailable(v bool) {
	o.UnusedCostUnavailable = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CommitmentsListMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CommittedSpendUnit.IsSet() {
		toSerialize["committed_spend_unit"] = o.CommittedSpendUnit.Get()
	}
	if o.CostUnit.IsSet() {
		toSerialize["cost_unit"] = o.CostUnit.Get()
	}
	if o.MetadataExports != nil {
		toSerialize["metadata_exports"] = o.MetadataExports
	}
	if o.UnusedCostUnavailable != nil {
		toSerialize["unused_cost_unavailable"] = o.UnusedCostUnavailable
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CommitmentsListMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CommittedSpendUnit    NullableCommitmentsUnit              `json:"committed_spend_unit,omitempty"`
		CostUnit              NullableCommitmentsUnit              `json:"cost_unit,omitempty"`
		MetadataExports       []CommitmentsGcpMetadataExportStatus `json:"metadata_exports,omitempty"`
		UnusedCostUnavailable *bool                                `json:"unused_cost_unavailable,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"committed_spend_unit", "cost_unit", "metadata_exports", "unused_cost_unavailable"})
	} else {
		return err
	}
	o.CommittedSpendUnit = all.CommittedSpendUnit
	o.CostUnit = all.CostUnit
	o.MetadataExports = all.MetadataExports
	o.UnusedCostUnavailable = all.UnusedCostUnavailable

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
