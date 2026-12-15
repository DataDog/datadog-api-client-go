// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateRequestAttributes The recommendations to aggregate, and what to compute over them.
type RecommendationsAggregateRequestAttributes struct {
	// Values to compute for each bucket. At least one is required, and at most 10 are supported.
	Computes []RecommendationsAggregateCompute `json:"computes"`
	// Filter expression selecting the recommendations, as in `SearchCostRecommendations`.
	Filter *string `json:"filter,omitempty"`
	// Start of the time range to read, inclusive. Accepts an ISO 8601 date and time (for example,
	// `2026-11-30T12:00:00Z`; a time without an offset is UTC), a date (`2026-11-30`, read as 00:00 UTC),
	// a Unix timestamp, or date math. A number is a Unix timestamp in seconds when that is at most
	// 10 years after the current time, and in milliseconds otherwise. Date math starts from `now`, or
	// from a timestamp followed by `||` (for example, `2026-11-30||+12h`), and applies any number of
	// `+` or `-` steps (for example, `now-7d`) and `/` rounding steps (for example, `now/d`), with the
	// units `y`, `M`, `w`, `d`, `h` or `H` (hours), `m`, `s`, and `ms`. A step number is at most
	// 2147483647, and smaller limits apply to some units. Rounding moves `from` back to the start of
	// the unit. Times are resolved to the millisecond: a fractional time rounds up to the next
	// millisecond, and `meta.window` shows the rounded range read. Times before 1970 or after 9999
	// are rejected. Defaults to 1 day before `to`. A 1-day range holds exactly one generation, so
	// leave out both `from` and `to` to aggregate the current recommendations.
	From *string `json:"from,omitempty"`
	// Fields to group by, outermost first. Each bucket has one value per field. Without `group_by`, the
	// response has one bucket, or one per currency with a monetary compute, and none when no
	// recommendations match.
	GroupBy []RecommendationsAggregateGroupBy `json:"group_by,omitempty"`
	// Recommendations scope. Defaults to `ccm`; use `experiment` for experimental recommendations
	// or `*` for both. An empty value is treated as `ccm`.
	Scope *RecommendationsFilterRequestScope `json:"scope,omitempty"`
	// End of the time range to read, exclusive, in the same formats as `from`. Rounding moves `to`
	// forward to the end of the unit. Defaults to now. `from` must be before `to`. A range that holds
	// no whole millisecond or no generation returns no buckets, with every compute in `missing_computes`.
	To *string `json:"to,omitempty"`
	// Status view to aggregate: `all`, `active` (not dismissed), `dismissed`, `open`, `in-progress`, or
	// `completed`. Defaults to `all`.
	View *string `json:"view,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRecommendationsAggregateRequestAttributes instantiates a new RecommendationsAggregateRequestAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRecommendationsAggregateRequestAttributes(computes []RecommendationsAggregateCompute) *RecommendationsAggregateRequestAttributes {
	this := RecommendationsAggregateRequestAttributes{}
	this.Computes = computes
	var filter string = "*"
	this.Filter = &filter
	return &this
}

// NewRecommendationsAggregateRequestAttributesWithDefaults instantiates a new RecommendationsAggregateRequestAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRecommendationsAggregateRequestAttributesWithDefaults() *RecommendationsAggregateRequestAttributes {
	this := RecommendationsAggregateRequestAttributes{}
	var filter string = "*"
	this.Filter = &filter
	return &this
}

// GetComputes returns the Computes field value.
func (o *RecommendationsAggregateRequestAttributes) GetComputes() []RecommendationsAggregateCompute {
	if o == nil {
		var ret []RecommendationsAggregateCompute
		return ret
	}
	return o.Computes
}

// GetComputesOk returns a tuple with the Computes field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateRequestAttributes) GetComputesOk() (*[]RecommendationsAggregateCompute, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Computes, true
}

// SetComputes sets field value.
func (o *RecommendationsAggregateRequestAttributes) SetComputes(v []RecommendationsAggregateCompute) {
	o.Computes = v
}

// GetFilter returns the Filter field value if set, zero value otherwise.
func (o *RecommendationsAggregateRequestAttributes) GetFilter() string {
	if o == nil || o.Filter == nil {
		var ret string
		return ret
	}
	return *o.Filter
}

// GetFilterOk returns a tuple with the Filter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateRequestAttributes) GetFilterOk() (*string, bool) {
	if o == nil || o.Filter == nil {
		return nil, false
	}
	return o.Filter, true
}

// HasFilter returns a boolean if a field has been set.
func (o *RecommendationsAggregateRequestAttributes) HasFilter() bool {
	return o != nil && o.Filter != nil
}

// SetFilter gets a reference to the given string and assigns it to the Filter field.
func (o *RecommendationsAggregateRequestAttributes) SetFilter(v string) {
	o.Filter = &v
}

// GetFrom returns the From field value if set, zero value otherwise.
func (o *RecommendationsAggregateRequestAttributes) GetFrom() string {
	if o == nil || o.From == nil {
		var ret string
		return ret
	}
	return *o.From
}

// GetFromOk returns a tuple with the From field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateRequestAttributes) GetFromOk() (*string, bool) {
	if o == nil || o.From == nil {
		return nil, false
	}
	return o.From, true
}

// HasFrom returns a boolean if a field has been set.
func (o *RecommendationsAggregateRequestAttributes) HasFrom() bool {
	return o != nil && o.From != nil
}

// SetFrom gets a reference to the given string and assigns it to the From field.
func (o *RecommendationsAggregateRequestAttributes) SetFrom(v string) {
	o.From = &v
}

// GetGroupBy returns the GroupBy field value if set, zero value otherwise.
func (o *RecommendationsAggregateRequestAttributes) GetGroupBy() []RecommendationsAggregateGroupBy {
	if o == nil || o.GroupBy == nil {
		var ret []RecommendationsAggregateGroupBy
		return ret
	}
	return o.GroupBy
}

// GetGroupByOk returns a tuple with the GroupBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateRequestAttributes) GetGroupByOk() (*[]RecommendationsAggregateGroupBy, bool) {
	if o == nil || o.GroupBy == nil {
		return nil, false
	}
	return &o.GroupBy, true
}

// HasGroupBy returns a boolean if a field has been set.
func (o *RecommendationsAggregateRequestAttributes) HasGroupBy() bool {
	return o != nil && o.GroupBy != nil
}

// SetGroupBy gets a reference to the given []RecommendationsAggregateGroupBy and assigns it to the GroupBy field.
func (o *RecommendationsAggregateRequestAttributes) SetGroupBy(v []RecommendationsAggregateGroupBy) {
	o.GroupBy = v
}

// GetScope returns the Scope field value if set, zero value otherwise.
func (o *RecommendationsAggregateRequestAttributes) GetScope() RecommendationsFilterRequestScope {
	if o == nil || o.Scope == nil {
		var ret RecommendationsFilterRequestScope
		return ret
	}
	return *o.Scope
}

// GetScopeOk returns a tuple with the Scope field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateRequestAttributes) GetScopeOk() (*RecommendationsFilterRequestScope, bool) {
	if o == nil || o.Scope == nil {
		return nil, false
	}
	return o.Scope, true
}

// HasScope returns a boolean if a field has been set.
func (o *RecommendationsAggregateRequestAttributes) HasScope() bool {
	return o != nil && o.Scope != nil
}

// SetScope gets a reference to the given RecommendationsFilterRequestScope and assigns it to the Scope field.
func (o *RecommendationsAggregateRequestAttributes) SetScope(v RecommendationsFilterRequestScope) {
	o.Scope = &v
}

// GetTo returns the To field value if set, zero value otherwise.
func (o *RecommendationsAggregateRequestAttributes) GetTo() string {
	if o == nil || o.To == nil {
		var ret string
		return ret
	}
	return *o.To
}

// GetToOk returns a tuple with the To field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateRequestAttributes) GetToOk() (*string, bool) {
	if o == nil || o.To == nil {
		return nil, false
	}
	return o.To, true
}

// HasTo returns a boolean if a field has been set.
func (o *RecommendationsAggregateRequestAttributes) HasTo() bool {
	return o != nil && o.To != nil
}

// SetTo gets a reference to the given string and assigns it to the To field.
func (o *RecommendationsAggregateRequestAttributes) SetTo(v string) {
	o.To = &v
}

// GetView returns the View field value if set, zero value otherwise.
func (o *RecommendationsAggregateRequestAttributes) GetView() string {
	if o == nil || o.View == nil {
		var ret string
		return ret
	}
	return *o.View
}

// GetViewOk returns a tuple with the View field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateRequestAttributes) GetViewOk() (*string, bool) {
	if o == nil || o.View == nil {
		return nil, false
	}
	return o.View, true
}

// HasView returns a boolean if a field has been set.
func (o *RecommendationsAggregateRequestAttributes) HasView() bool {
	return o != nil && o.View != nil
}

// SetView gets a reference to the given string and assigns it to the View field.
func (o *RecommendationsAggregateRequestAttributes) SetView(v string) {
	o.View = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RecommendationsAggregateRequestAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["computes"] = o.Computes
	if o.Filter != nil {
		toSerialize["filter"] = o.Filter
	}
	if o.From != nil {
		toSerialize["from"] = o.From
	}
	if o.GroupBy != nil {
		toSerialize["group_by"] = o.GroupBy
	}
	if o.Scope != nil {
		toSerialize["scope"] = o.Scope
	}
	if o.To != nil {
		toSerialize["to"] = o.To
	}
	if o.View != nil {
		toSerialize["view"] = o.View
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RecommendationsAggregateRequestAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Computes *[]RecommendationsAggregateCompute `json:"computes"`
		Filter   *string                            `json:"filter,omitempty"`
		From     *string                            `json:"from,omitempty"`
		GroupBy  []RecommendationsAggregateGroupBy  `json:"group_by,omitempty"`
		Scope    *RecommendationsFilterRequestScope `json:"scope,omitempty"`
		To       *string                            `json:"to,omitempty"`
		View     *string                            `json:"view,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Computes == nil {
		return fmt.Errorf("required field computes missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"computes", "filter", "from", "group_by", "scope", "to", "view"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Computes = *all.Computes
	o.Filter = all.Filter
	o.From = all.From
	o.GroupBy = all.GroupBy
	if all.Scope != nil && !all.Scope.IsValid() {
		hasInvalidField = true
	} else {
		o.Scope = all.Scope
	}
	o.To = all.To
	o.View = all.View

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
