// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricServerFilteringRuleMeta Server filtering rule metadata.
type MetricServerFilteringRuleMeta struct {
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
	// Version of the filtering rule.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricServerFilteringRuleMeta instantiates a new MetricServerFilteringRuleMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricServerFilteringRuleMeta(enforcement string, modifiedAt time.Time, modifiedByHandle datadog.NullableString, name string, page MetricFilteringPagination, version int64) *MetricServerFilteringRuleMeta {
	this := MetricServerFilteringRuleMeta{}
	this.Enforcement = enforcement
	this.ModifiedAt = modifiedAt
	this.ModifiedByHandle = modifiedByHandle
	this.Name = name
	this.Page = page
	this.Version = version
	return &this
}

// NewMetricServerFilteringRuleMetaWithDefaults instantiates a new MetricServerFilteringRuleMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricServerFilteringRuleMetaWithDefaults() *MetricServerFilteringRuleMeta {
	this := MetricServerFilteringRuleMeta{}
	return &this
}

// GetEnforcement returns the Enforcement field value.
func (o *MetricServerFilteringRuleMeta) GetEnforcement() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Enforcement
}

// GetEnforcementOk returns a tuple with the Enforcement field value
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringRuleMeta) GetEnforcementOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enforcement, true
}

// SetEnforcement sets field value.
func (o *MetricServerFilteringRuleMeta) SetEnforcement(v string) {
	o.Enforcement = v
}

// GetModifiedAt returns the ModifiedAt field value.
func (o *MetricServerFilteringRuleMeta) GetModifiedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringRuleMeta) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModifiedAt, true
}

// SetModifiedAt sets field value.
func (o *MetricServerFilteringRuleMeta) SetModifiedAt(v time.Time) {
	o.ModifiedAt = v
}

// GetModifiedByHandle returns the ModifiedByHandle field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *MetricServerFilteringRuleMeta) GetModifiedByHandle() string {
	if o == nil || o.ModifiedByHandle.Get() == nil {
		var ret string
		return ret
	}
	return *o.ModifiedByHandle.Get()
}

// GetModifiedByHandleOk returns a tuple with the ModifiedByHandle field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *MetricServerFilteringRuleMeta) GetModifiedByHandleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ModifiedByHandle.Get(), o.ModifiedByHandle.IsSet()
}

// SetModifiedByHandle sets field value.
func (o *MetricServerFilteringRuleMeta) SetModifiedByHandle(v string) {
	o.ModifiedByHandle.Set(&v)
}

// GetName returns the Name field value.
func (o *MetricServerFilteringRuleMeta) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringRuleMeta) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *MetricServerFilteringRuleMeta) SetName(v string) {
	o.Name = v
}

// GetPage returns the Page field value.
func (o *MetricServerFilteringRuleMeta) GetPage() MetricFilteringPagination {
	if o == nil {
		var ret MetricFilteringPagination
		return ret
	}
	return o.Page
}

// GetPageOk returns a tuple with the Page field value
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringRuleMeta) GetPageOk() (*MetricFilteringPagination, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Page, true
}

// SetPage sets field value.
func (o *MetricServerFilteringRuleMeta) SetPage(v MetricFilteringPagination) {
	o.Page = v
}

// GetVersion returns the Version field value.
func (o *MetricServerFilteringRuleMeta) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *MetricServerFilteringRuleMeta) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *MetricServerFilteringRuleMeta) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricServerFilteringRuleMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["enforcement"] = o.Enforcement
	if o.ModifiedAt.Nanosecond() == 0 {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["modified_by_handle"] = o.ModifiedByHandle.Get()
	toSerialize["name"] = o.Name
	toSerialize["page"] = o.Page
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricServerFilteringRuleMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Enforcement      *string                    `json:"enforcement"`
		ModifiedAt       *time.Time                 `json:"modified_at"`
		ModifiedByHandle datadog.NullableString     `json:"modified_by_handle"`
		Name             *string                    `json:"name"`
		Page             *MetricFilteringPagination `json:"page"`
		Version          *int64                     `json:"version"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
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
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"enforcement", "modified_at", "modified_by_handle", "name", "page", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Enforcement = *all.Enforcement
	o.ModifiedAt = *all.ModifiedAt
	o.ModifiedByHandle = all.ModifiedByHandle
	o.Name = *all.Name
	if all.Page.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Page = *all.Page
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
