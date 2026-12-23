// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MutedIndicatorAttributes Attributes of a muted indicator.
type MutedIndicatorAttributes struct {
	// The user who muted the indicator. Null for globally muted indicators.
	Author datadog.NullableString `json:"author"`
	// The indicator value.
	Indicator string `json:"indicator"`
	// The indicator type, such as `ip_address`, `domain`, or `sha256`.
	IndicatorType string `json:"indicator_type"`
	// When the organization muted the indicator. Null for globally muted indicators.
	MutedAt datadog.NullableString `json:"muted_at"`
	// Why the indicator is muted.
	Reason datadog.NullableString `json:"reason"`
	// Where the indicator is muted: `global` for the Datadog known-good list, `org` for
	// indicators muted by the organization, or `all` when both apply. To filter for `all`
	// rows, query `scope:global AND scope:org`.
	Scope MutedIndicatorScope `json:"scope"`
	// The known-good source for globally muted indicators. Null for indicators muted only by the organization.
	Source datadog.NullableString `json:"source"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMutedIndicatorAttributes instantiates a new MutedIndicatorAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMutedIndicatorAttributes(author datadog.NullableString, indicator string, indicatorType string, mutedAt datadog.NullableString, reason datadog.NullableString, scope MutedIndicatorScope, source datadog.NullableString) *MutedIndicatorAttributes {
	this := MutedIndicatorAttributes{}
	this.Author = author
	this.Indicator = indicator
	this.IndicatorType = indicatorType
	this.MutedAt = mutedAt
	this.Reason = reason
	this.Scope = scope
	this.Source = source
	return &this
}

// NewMutedIndicatorAttributesWithDefaults instantiates a new MutedIndicatorAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMutedIndicatorAttributesWithDefaults() *MutedIndicatorAttributes {
	this := MutedIndicatorAttributes{}
	return &this
}

// GetAuthor returns the Author field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *MutedIndicatorAttributes) GetAuthor() string {
	if o == nil || o.Author.Get() == nil {
		var ret string
		return ret
	}
	return *o.Author.Get()
}

// GetAuthorOk returns a tuple with the Author field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *MutedIndicatorAttributes) GetAuthorOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Author.Get(), o.Author.IsSet()
}

// SetAuthor sets field value.
func (o *MutedIndicatorAttributes) SetAuthor(v string) {
	o.Author.Set(&v)
}

// GetIndicator returns the Indicator field value.
func (o *MutedIndicatorAttributes) GetIndicator() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Indicator
}

// GetIndicatorOk returns a tuple with the Indicator field value
// and a boolean to check if the value has been set.
func (o *MutedIndicatorAttributes) GetIndicatorOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Indicator, true
}

// SetIndicator sets field value.
func (o *MutedIndicatorAttributes) SetIndicator(v string) {
	o.Indicator = v
}

// GetIndicatorType returns the IndicatorType field value.
func (o *MutedIndicatorAttributes) GetIndicatorType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.IndicatorType
}

// GetIndicatorTypeOk returns a tuple with the IndicatorType field value
// and a boolean to check if the value has been set.
func (o *MutedIndicatorAttributes) GetIndicatorTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IndicatorType, true
}

// SetIndicatorType sets field value.
func (o *MutedIndicatorAttributes) SetIndicatorType(v string) {
	o.IndicatorType = v
}

// GetMutedAt returns the MutedAt field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *MutedIndicatorAttributes) GetMutedAt() string {
	if o == nil || o.MutedAt.Get() == nil {
		var ret string
		return ret
	}
	return *o.MutedAt.Get()
}

// GetMutedAtOk returns a tuple with the MutedAt field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *MutedIndicatorAttributes) GetMutedAtOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.MutedAt.Get(), o.MutedAt.IsSet()
}

// SetMutedAt sets field value.
func (o *MutedIndicatorAttributes) SetMutedAt(v string) {
	o.MutedAt.Set(&v)
}

// GetReason returns the Reason field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *MutedIndicatorAttributes) GetReason() string {
	if o == nil || o.Reason.Get() == nil {
		var ret string
		return ret
	}
	return *o.Reason.Get()
}

// GetReasonOk returns a tuple with the Reason field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *MutedIndicatorAttributes) GetReasonOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Reason.Get(), o.Reason.IsSet()
}

// SetReason sets field value.
func (o *MutedIndicatorAttributes) SetReason(v string) {
	o.Reason.Set(&v)
}

// GetScope returns the Scope field value.
func (o *MutedIndicatorAttributes) GetScope() MutedIndicatorScope {
	if o == nil {
		var ret MutedIndicatorScope
		return ret
	}
	return o.Scope
}

// GetScopeOk returns a tuple with the Scope field value
// and a boolean to check if the value has been set.
func (o *MutedIndicatorAttributes) GetScopeOk() (*MutedIndicatorScope, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Scope, true
}

// SetScope sets field value.
func (o *MutedIndicatorAttributes) SetScope(v MutedIndicatorScope) {
	o.Scope = v
}

// GetSource returns the Source field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *MutedIndicatorAttributes) GetSource() string {
	if o == nil || o.Source.Get() == nil {
		var ret string
		return ret
	}
	return *o.Source.Get()
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *MutedIndicatorAttributes) GetSourceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Source.Get(), o.Source.IsSet()
}

// SetSource sets field value.
func (o *MutedIndicatorAttributes) SetSource(v string) {
	o.Source.Set(&v)
}

// MarshalJSON serializes the struct using spec logic.
func (o MutedIndicatorAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["author"] = o.Author.Get()
	toSerialize["indicator"] = o.Indicator
	toSerialize["indicator_type"] = o.IndicatorType
	toSerialize["muted_at"] = o.MutedAt.Get()
	toSerialize["reason"] = o.Reason.Get()
	toSerialize["scope"] = o.Scope
	toSerialize["source"] = o.Source.Get()

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MutedIndicatorAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Author        datadog.NullableString `json:"author"`
		Indicator     *string                `json:"indicator"`
		IndicatorType *string                `json:"indicator_type"`
		MutedAt       datadog.NullableString `json:"muted_at"`
		Reason        datadog.NullableString `json:"reason"`
		Scope         *MutedIndicatorScope   `json:"scope"`
		Source        datadog.NullableString `json:"source"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if !all.Author.IsSet() {
		return fmt.Errorf("required field author missing")
	}
	if all.Indicator == nil {
		return fmt.Errorf("required field indicator missing")
	}
	if all.IndicatorType == nil {
		return fmt.Errorf("required field indicator_type missing")
	}
	if !all.MutedAt.IsSet() {
		return fmt.Errorf("required field muted_at missing")
	}
	if !all.Reason.IsSet() {
		return fmt.Errorf("required field reason missing")
	}
	if all.Scope == nil {
		return fmt.Errorf("required field scope missing")
	}
	if !all.Source.IsSet() {
		return fmt.Errorf("required field source missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"author", "indicator", "indicator_type", "muted_at", "reason", "scope", "source"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Author = all.Author
	o.Indicator = *all.Indicator
	o.IndicatorType = *all.IndicatorType
	o.MutedAt = all.MutedAt
	o.Reason = all.Reason
	if !all.Scope.IsValid() {
		hasInvalidField = true
	} else {
		o.Scope = *all.Scope
	}
	o.Source = all.Source

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
