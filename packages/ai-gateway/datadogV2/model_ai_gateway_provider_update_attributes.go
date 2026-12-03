// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AiGatewayProviderUpdateAttributes Attributes used to update an AI Gateway provider.
type AiGatewayProviderUpdateAttributes struct {
	// Multiplier applied to provider costs. Must be greater than 0 and at most 1000000.
	CostMultiplier *float64 `json:"cost_multiplier,omitempty"`
	// Human-readable resource name.
	Name *string `json:"name,omitempty"`
	// Whether this provider connection is covered by a zero data retention agreement. Omit to leave unchanged.
	ZdrEligible *bool `json:"zdr_eligible,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAiGatewayProviderUpdateAttributes instantiates a new AiGatewayProviderUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAiGatewayProviderUpdateAttributes() *AiGatewayProviderUpdateAttributes {
	this := AiGatewayProviderUpdateAttributes{}
	return &this
}

// NewAiGatewayProviderUpdateAttributesWithDefaults instantiates a new AiGatewayProviderUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAiGatewayProviderUpdateAttributesWithDefaults() *AiGatewayProviderUpdateAttributes {
	this := AiGatewayProviderUpdateAttributes{}
	return &this
}

// GetCostMultiplier returns the CostMultiplier field value if set, zero value otherwise.
func (o *AiGatewayProviderUpdateAttributes) GetCostMultiplier() float64 {
	if o == nil || o.CostMultiplier == nil {
		var ret float64
		return ret
	}
	return *o.CostMultiplier
}

// GetCostMultiplierOk returns a tuple with the CostMultiplier field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayProviderUpdateAttributes) GetCostMultiplierOk() (*float64, bool) {
	if o == nil || o.CostMultiplier == nil {
		return nil, false
	}
	return o.CostMultiplier, true
}

// HasCostMultiplier returns a boolean if a field has been set.
func (o *AiGatewayProviderUpdateAttributes) HasCostMultiplier() bool {
	return o != nil && o.CostMultiplier != nil
}

// SetCostMultiplier gets a reference to the given float64 and assigns it to the CostMultiplier field.
func (o *AiGatewayProviderUpdateAttributes) SetCostMultiplier(v float64) {
	o.CostMultiplier = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *AiGatewayProviderUpdateAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayProviderUpdateAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *AiGatewayProviderUpdateAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *AiGatewayProviderUpdateAttributes) SetName(v string) {
	o.Name = &v
}

// GetZdrEligible returns the ZdrEligible field value if set, zero value otherwise.
func (o *AiGatewayProviderUpdateAttributes) GetZdrEligible() bool {
	if o == nil || o.ZdrEligible == nil {
		var ret bool
		return ret
	}
	return *o.ZdrEligible
}

// GetZdrEligibleOk returns a tuple with the ZdrEligible field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayProviderUpdateAttributes) GetZdrEligibleOk() (*bool, bool) {
	if o == nil || o.ZdrEligible == nil {
		return nil, false
	}
	return o.ZdrEligible, true
}

// HasZdrEligible returns a boolean if a field has been set.
func (o *AiGatewayProviderUpdateAttributes) HasZdrEligible() bool {
	return o != nil && o.ZdrEligible != nil
}

// SetZdrEligible gets a reference to the given bool and assigns it to the ZdrEligible field.
func (o *AiGatewayProviderUpdateAttributes) SetZdrEligible(v bool) {
	o.ZdrEligible = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AiGatewayProviderUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CostMultiplier != nil {
		toSerialize["cost_multiplier"] = o.CostMultiplier
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.ZdrEligible != nil {
		toSerialize["zdr_eligible"] = o.ZdrEligible
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AiGatewayProviderUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CostMultiplier *float64 `json:"cost_multiplier,omitempty"`
		Name           *string  `json:"name,omitempty"`
		ZdrEligible    *bool    `json:"zdr_eligible,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cost_multiplier", "name", "zdr_eligible"})
	} else {
		return err
	}
	o.CostMultiplier = all.CostMultiplier
	o.Name = all.Name
	o.ZdrEligible = all.ZdrEligible

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
