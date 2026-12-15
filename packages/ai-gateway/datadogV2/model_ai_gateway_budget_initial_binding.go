// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AiGatewayBudgetInitialBinding Initial View or Edit grants for a budget or template.
type AiGatewayBudgetInitialBinding struct {
	// Restriction policy principals receiving this access, formatted as `type:uuid`.
	// Supported types are `user`, `team`, `role`, and `org`; `user` also accepts service account IDs.
	// Principals must belong to the caller's organization and may appear only once across all bindings.
	// The restriction-policy service validates principals and enforces the organization's total principal limit.
	Principals []string `json:"principals"`
	// View or Edit access granted to restriction policy principals.
	Relation AiGatewayBudgetInitialRelation `json:"relation"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAiGatewayBudgetInitialBinding instantiates a new AiGatewayBudgetInitialBinding object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAiGatewayBudgetInitialBinding(principals []string, relation AiGatewayBudgetInitialRelation) *AiGatewayBudgetInitialBinding {
	this := AiGatewayBudgetInitialBinding{}
	this.Principals = principals
	this.Relation = relation
	return &this
}

// NewAiGatewayBudgetInitialBindingWithDefaults instantiates a new AiGatewayBudgetInitialBinding object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAiGatewayBudgetInitialBindingWithDefaults() *AiGatewayBudgetInitialBinding {
	this := AiGatewayBudgetInitialBinding{}
	return &this
}

// GetPrincipals returns the Principals field value.
func (o *AiGatewayBudgetInitialBinding) GetPrincipals() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Principals
}

// GetPrincipalsOk returns a tuple with the Principals field value
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetInitialBinding) GetPrincipalsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Principals, true
}

// SetPrincipals sets field value.
func (o *AiGatewayBudgetInitialBinding) SetPrincipals(v []string) {
	o.Principals = v
}

// GetRelation returns the Relation field value.
func (o *AiGatewayBudgetInitialBinding) GetRelation() AiGatewayBudgetInitialRelation {
	if o == nil {
		var ret AiGatewayBudgetInitialRelation
		return ret
	}
	return o.Relation
}

// GetRelationOk returns a tuple with the Relation field value
// and a boolean to check if the value has been set.
func (o *AiGatewayBudgetInitialBinding) GetRelationOk() (*AiGatewayBudgetInitialRelation, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Relation, true
}

// SetRelation sets field value.
func (o *AiGatewayBudgetInitialBinding) SetRelation(v AiGatewayBudgetInitialRelation) {
	o.Relation = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AiGatewayBudgetInitialBinding) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["principals"] = o.Principals
	toSerialize["relation"] = o.Relation

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AiGatewayBudgetInitialBinding) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Principals *[]string                       `json:"principals"`
		Relation   *AiGatewayBudgetInitialRelation `json:"relation"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Principals == nil {
		return fmt.Errorf("required field principals missing")
	}
	if all.Relation == nil {
		return fmt.Errorf("required field relation missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"principals", "relation"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Principals = *all.Principals
	if !all.Relation.IsValid() {
		hasInvalidField = true
	} else {
		o.Relation = *all.Relation
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
