// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RecommendationsFilterRequestDataAttributes Attributes used to filter and sort cost recommendations.
type RecommendationsFilterRequestDataAttributes struct {
	// Additional fields to return from the recommendation event's custom attributes, selected
	// by dotted paths such as `tags.env` or wildcard patterns such as `*target*`.
	// Arrays are traversed without indexes. Matched objects and arrays are returned whole.
	// A maximum of 256 selectors can be requested. Selectors that match nothing return no field.
	// Deprecated: use `projection`, which keeps the structure of the selected fields.
	// A request can't have both `extra_fields` and `projection`.
	// Deprecated
	ExtraFields []string `json:"extra_fields,omitempty"`
	// Filter expression applied to the recommendations. When supplied, this attribute overrides
	// `data.id`, including when empty. When omitted, `data.id` is used. If the resulting filter
	// is empty, it defaults to `*`. Scope, view, and pagination still apply.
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
	// leave out both `from` and `to` to read the current recommendations.
	From *string `json:"from,omitempty"`
	// Parts of each recommendation event to return in the `custom` and `tag` attributes. `@a.b` selects
	// the attribute `a.b`, returned in `custom.a.b`; a bare `a` selects the tag `a`, returned in `tag.a`.
	// A `*` matches any characters within one path segment or tag key, for example `@actions.*_state`.
	// Selected parts keep the event's structure and JSON types: arrays stay arrays, with only the
	// selected fields in each element, and a path that ends on an object returns the whole object.
	// The other attributes are still returned. A maximum of 256 paths can be requested. A request
	// can't have both `projection` and `extra_fields`.
	//
	// The default paths `@code_location.file_path`, `@actions.recommender.id`,
	// `@actions.ccm_work_item.id`, `@actions.ccm_work_item.key`, and `@actions.ccm_work_item.status`
	// are always added to the request's paths, so each result shows the file that defines the
	// resource, when known, and its actions' Cloud Cost Management work items. Add paths for more
	// fields, for example `@code_location.*`, `@actions.ccm_work_item.updated_at`, or
	// `@actions.ccm_work_item.*`. An action without a work item still returns its
	// `recommender.id`, so the actions stay aligned with the event's `actions`.
	Projection []string `json:"projection,omitempty"`
	// Recommendations scope. Defaults to `ccm`; use `experiment` for experimental recommendations
	// or `*` for both. An empty value is treated as `ccm`.
	Scope *RecommendationsFilterRequestScope `json:"scope,omitempty"`
	// Ordered list of sort clauses applied to the result set.
	Sort []RecommendationsFilterRequestSortItems `json:"sort,omitempty"`
	// End of the time range to read, exclusive, in the same formats as `from`. Rounding moves `to`
	// forward to the end of the unit. Defaults to now. `from` must be before `to`. A range that holds
	// no whole millisecond or no generation returns no recommendations.
	To *string `json:"to,omitempty"`
	// Status view to return: `all`, `active` (not dismissed), `dismissed`, `open`, `in-progress`,
	// or `completed`. Defaults to `all`, which returns recommendations in every status.
	// Unless the time range holds only the latest generation, rows match on their stored status.
	View *string `json:"view,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRecommendationsFilterRequestDataAttributes instantiates a new RecommendationsFilterRequestDataAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRecommendationsFilterRequestDataAttributes() *RecommendationsFilterRequestDataAttributes {
	this := RecommendationsFilterRequestDataAttributes{}
	return &this
}

// NewRecommendationsFilterRequestDataAttributesWithDefaults instantiates a new RecommendationsFilterRequestDataAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRecommendationsFilterRequestDataAttributesWithDefaults() *RecommendationsFilterRequestDataAttributes {
	this := RecommendationsFilterRequestDataAttributes{}
	return &this
}

// GetExtraFields returns the ExtraFields field value if set, zero value otherwise.
// Deprecated
func (o *RecommendationsFilterRequestDataAttributes) GetExtraFields() []string {
	if o == nil || o.ExtraFields == nil {
		var ret []string
		return ret
	}
	return o.ExtraFields
}

// GetExtraFieldsOk returns a tuple with the ExtraFields field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *RecommendationsFilterRequestDataAttributes) GetExtraFieldsOk() (*[]string, bool) {
	if o == nil || o.ExtraFields == nil {
		return nil, false
	}
	return &o.ExtraFields, true
}

// HasExtraFields returns a boolean if a field has been set.
func (o *RecommendationsFilterRequestDataAttributes) HasExtraFields() bool {
	return o != nil && o.ExtraFields != nil
}

// SetExtraFields gets a reference to the given []string and assigns it to the ExtraFields field.
// Deprecated
func (o *RecommendationsFilterRequestDataAttributes) SetExtraFields(v []string) {
	o.ExtraFields = v
}

// GetFilter returns the Filter field value if set, zero value otherwise.
func (o *RecommendationsFilterRequestDataAttributes) GetFilter() string {
	if o == nil || o.Filter == nil {
		var ret string
		return ret
	}
	return *o.Filter
}

// GetFilterOk returns a tuple with the Filter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsFilterRequestDataAttributes) GetFilterOk() (*string, bool) {
	if o == nil || o.Filter == nil {
		return nil, false
	}
	return o.Filter, true
}

// HasFilter returns a boolean if a field has been set.
func (o *RecommendationsFilterRequestDataAttributes) HasFilter() bool {
	return o != nil && o.Filter != nil
}

// SetFilter gets a reference to the given string and assigns it to the Filter field.
func (o *RecommendationsFilterRequestDataAttributes) SetFilter(v string) {
	o.Filter = &v
}

// GetFrom returns the From field value if set, zero value otherwise.
func (o *RecommendationsFilterRequestDataAttributes) GetFrom() string {
	if o == nil || o.From == nil {
		var ret string
		return ret
	}
	return *o.From
}

// GetFromOk returns a tuple with the From field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsFilterRequestDataAttributes) GetFromOk() (*string, bool) {
	if o == nil || o.From == nil {
		return nil, false
	}
	return o.From, true
}

// HasFrom returns a boolean if a field has been set.
func (o *RecommendationsFilterRequestDataAttributes) HasFrom() bool {
	return o != nil && o.From != nil
}

// SetFrom gets a reference to the given string and assigns it to the From field.
func (o *RecommendationsFilterRequestDataAttributes) SetFrom(v string) {
	o.From = &v
}

// GetProjection returns the Projection field value if set, zero value otherwise.
func (o *RecommendationsFilterRequestDataAttributes) GetProjection() []string {
	if o == nil || o.Projection == nil {
		var ret []string
		return ret
	}
	return o.Projection
}

// GetProjectionOk returns a tuple with the Projection field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsFilterRequestDataAttributes) GetProjectionOk() (*[]string, bool) {
	if o == nil || o.Projection == nil {
		return nil, false
	}
	return &o.Projection, true
}

// HasProjection returns a boolean if a field has been set.
func (o *RecommendationsFilterRequestDataAttributes) HasProjection() bool {
	return o != nil && o.Projection != nil
}

// SetProjection gets a reference to the given []string and assigns it to the Projection field.
func (o *RecommendationsFilterRequestDataAttributes) SetProjection(v []string) {
	o.Projection = v
}

// GetScope returns the Scope field value if set, zero value otherwise.
func (o *RecommendationsFilterRequestDataAttributes) GetScope() RecommendationsFilterRequestScope {
	if o == nil || o.Scope == nil {
		var ret RecommendationsFilterRequestScope
		return ret
	}
	return *o.Scope
}

// GetScopeOk returns a tuple with the Scope field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsFilterRequestDataAttributes) GetScopeOk() (*RecommendationsFilterRequestScope, bool) {
	if o == nil || o.Scope == nil {
		return nil, false
	}
	return o.Scope, true
}

// HasScope returns a boolean if a field has been set.
func (o *RecommendationsFilterRequestDataAttributes) HasScope() bool {
	return o != nil && o.Scope != nil
}

// SetScope gets a reference to the given RecommendationsFilterRequestScope and assigns it to the Scope field.
func (o *RecommendationsFilterRequestDataAttributes) SetScope(v RecommendationsFilterRequestScope) {
	o.Scope = &v
}

// GetSort returns the Sort field value if set, zero value otherwise.
func (o *RecommendationsFilterRequestDataAttributes) GetSort() []RecommendationsFilterRequestSortItems {
	if o == nil || o.Sort == nil {
		var ret []RecommendationsFilterRequestSortItems
		return ret
	}
	return o.Sort
}

// GetSortOk returns a tuple with the Sort field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsFilterRequestDataAttributes) GetSortOk() (*[]RecommendationsFilterRequestSortItems, bool) {
	if o == nil || o.Sort == nil {
		return nil, false
	}
	return &o.Sort, true
}

// HasSort returns a boolean if a field has been set.
func (o *RecommendationsFilterRequestDataAttributes) HasSort() bool {
	return o != nil && o.Sort != nil
}

// SetSort gets a reference to the given []RecommendationsFilterRequestSortItems and assigns it to the Sort field.
func (o *RecommendationsFilterRequestDataAttributes) SetSort(v []RecommendationsFilterRequestSortItems) {
	o.Sort = v
}

// GetTo returns the To field value if set, zero value otherwise.
func (o *RecommendationsFilterRequestDataAttributes) GetTo() string {
	if o == nil || o.To == nil {
		var ret string
		return ret
	}
	return *o.To
}

// GetToOk returns a tuple with the To field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsFilterRequestDataAttributes) GetToOk() (*string, bool) {
	if o == nil || o.To == nil {
		return nil, false
	}
	return o.To, true
}

// HasTo returns a boolean if a field has been set.
func (o *RecommendationsFilterRequestDataAttributes) HasTo() bool {
	return o != nil && o.To != nil
}

// SetTo gets a reference to the given string and assigns it to the To field.
func (o *RecommendationsFilterRequestDataAttributes) SetTo(v string) {
	o.To = &v
}

// GetView returns the View field value if set, zero value otherwise.
func (o *RecommendationsFilterRequestDataAttributes) GetView() string {
	if o == nil || o.View == nil {
		var ret string
		return ret
	}
	return *o.View
}

// GetViewOk returns a tuple with the View field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsFilterRequestDataAttributes) GetViewOk() (*string, bool) {
	if o == nil || o.View == nil {
		return nil, false
	}
	return o.View, true
}

// HasView returns a boolean if a field has been set.
func (o *RecommendationsFilterRequestDataAttributes) HasView() bool {
	return o != nil && o.View != nil
}

// SetView gets a reference to the given string and assigns it to the View field.
func (o *RecommendationsFilterRequestDataAttributes) SetView(v string) {
	o.View = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RecommendationsFilterRequestDataAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ExtraFields != nil {
		toSerialize["extra_fields"] = o.ExtraFields
	}
	if o.Filter != nil {
		toSerialize["filter"] = o.Filter
	}
	if o.From != nil {
		toSerialize["from"] = o.From
	}
	if o.Projection != nil {
		toSerialize["projection"] = o.Projection
	}
	if o.Scope != nil {
		toSerialize["scope"] = o.Scope
	}
	if o.Sort != nil {
		toSerialize["sort"] = o.Sort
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
func (o *RecommendationsFilterRequestDataAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ExtraFields []string                                `json:"extra_fields,omitempty"`
		Filter      *string                                 `json:"filter,omitempty"`
		From        *string                                 `json:"from,omitempty"`
		Projection  []string                                `json:"projection,omitempty"`
		Scope       *RecommendationsFilterRequestScope      `json:"scope,omitempty"`
		Sort        []RecommendationsFilterRequestSortItems `json:"sort,omitempty"`
		To          *string                                 `json:"to,omitempty"`
		View        *string                                 `json:"view,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"extra_fields", "filter", "from", "projection", "scope", "sort", "to", "view"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ExtraFields = all.ExtraFields
	o.Filter = all.Filter
	o.From = all.From
	o.Projection = all.Projection
	if all.Scope != nil && !all.Scope.IsValid() {
		hasInvalidField = true
	} else {
		o.Scope = all.Scope
	}
	o.Sort = all.Sort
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
