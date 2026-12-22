// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AiGatewayDeletionEffect A saved resource the caller can view and how deletion will affect it.
type AiGatewayDeletionEffect struct {
	// Change applied to the affected resource on confirmation.
	Action AiGatewayDeletionEffectAction `json:"action"`
	// Explanation of the change.
	Detail string `json:"detail"`
	// Resource link identifier. Routes use their slug.
	Id string `json:"id"`
	// Kind of resource affected by deletion.
	Kind AiGatewayDeletionEffectKind `json:"kind"`
	// Display label.
	Name string `json:"name"`
	// Stable numeric identifier for looking up a visible route's editors.
	ResourceId *string `json:"resource_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAiGatewayDeletionEffect instantiates a new AiGatewayDeletionEffect object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAiGatewayDeletionEffect(action AiGatewayDeletionEffectAction, detail string, id string, kind AiGatewayDeletionEffectKind, name string) *AiGatewayDeletionEffect {
	this := AiGatewayDeletionEffect{}
	this.Action = action
	this.Detail = detail
	this.Id = id
	this.Kind = kind
	this.Name = name
	return &this
}

// NewAiGatewayDeletionEffectWithDefaults instantiates a new AiGatewayDeletionEffect object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAiGatewayDeletionEffectWithDefaults() *AiGatewayDeletionEffect {
	this := AiGatewayDeletionEffect{}
	return &this
}

// GetAction returns the Action field value.
func (o *AiGatewayDeletionEffect) GetAction() AiGatewayDeletionEffectAction {
	if o == nil {
		var ret AiGatewayDeletionEffectAction
		return ret
	}
	return o.Action
}

// GetActionOk returns a tuple with the Action field value
// and a boolean to check if the value has been set.
func (o *AiGatewayDeletionEffect) GetActionOk() (*AiGatewayDeletionEffectAction, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Action, true
}

// SetAction sets field value.
func (o *AiGatewayDeletionEffect) SetAction(v AiGatewayDeletionEffectAction) {
	o.Action = v
}

// GetDetail returns the Detail field value.
func (o *AiGatewayDeletionEffect) GetDetail() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Detail
}

// GetDetailOk returns a tuple with the Detail field value
// and a boolean to check if the value has been set.
func (o *AiGatewayDeletionEffect) GetDetailOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Detail, true
}

// SetDetail sets field value.
func (o *AiGatewayDeletionEffect) SetDetail(v string) {
	o.Detail = v
}

// GetId returns the Id field value.
func (o *AiGatewayDeletionEffect) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *AiGatewayDeletionEffect) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *AiGatewayDeletionEffect) SetId(v string) {
	o.Id = v
}

// GetKind returns the Kind field value.
func (o *AiGatewayDeletionEffect) GetKind() AiGatewayDeletionEffectKind {
	if o == nil {
		var ret AiGatewayDeletionEffectKind
		return ret
	}
	return o.Kind
}

// GetKindOk returns a tuple with the Kind field value
// and a boolean to check if the value has been set.
func (o *AiGatewayDeletionEffect) GetKindOk() (*AiGatewayDeletionEffectKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Kind, true
}

// SetKind sets field value.
func (o *AiGatewayDeletionEffect) SetKind(v AiGatewayDeletionEffectKind) {
	o.Kind = v
}

// GetName returns the Name field value.
func (o *AiGatewayDeletionEffect) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *AiGatewayDeletionEffect) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *AiGatewayDeletionEffect) SetName(v string) {
	o.Name = v
}

// GetResourceId returns the ResourceId field value if set, zero value otherwise.
func (o *AiGatewayDeletionEffect) GetResourceId() string {
	if o == nil || o.ResourceId == nil {
		var ret string
		return ret
	}
	return *o.ResourceId
}

// GetResourceIdOk returns a tuple with the ResourceId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AiGatewayDeletionEffect) GetResourceIdOk() (*string, bool) {
	if o == nil || o.ResourceId == nil {
		return nil, false
	}
	return o.ResourceId, true
}

// HasResourceId returns a boolean if a field has been set.
func (o *AiGatewayDeletionEffect) HasResourceId() bool {
	return o != nil && o.ResourceId != nil
}

// SetResourceId gets a reference to the given string and assigns it to the ResourceId field.
func (o *AiGatewayDeletionEffect) SetResourceId(v string) {
	o.ResourceId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AiGatewayDeletionEffect) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["action"] = o.Action
	toSerialize["detail"] = o.Detail
	toSerialize["id"] = o.Id
	toSerialize["kind"] = o.Kind
	toSerialize["name"] = o.Name
	if o.ResourceId != nil {
		toSerialize["resource_id"] = o.ResourceId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AiGatewayDeletionEffect) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Action     *AiGatewayDeletionEffectAction `json:"action"`
		Detail     *string                        `json:"detail"`
		Id         *string                        `json:"id"`
		Kind       *AiGatewayDeletionEffectKind   `json:"kind"`
		Name       *string                        `json:"name"`
		ResourceId *string                        `json:"resource_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Action == nil {
		return fmt.Errorf("required field action missing")
	}
	if all.Detail == nil {
		return fmt.Errorf("required field detail missing")
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Kind == nil {
		return fmt.Errorf("required field kind missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"action", "detail", "id", "kind", "name", "resource_id"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Action.IsValid() {
		hasInvalidField = true
	} else {
		o.Action = *all.Action
	}
	o.Detail = *all.Detail
	o.Id = *all.Id
	if !all.Kind.IsValid() {
		hasInvalidField = true
	} else {
		o.Kind = *all.Kind
	}
	o.Name = *all.Name
	o.ResourceId = all.ResourceId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
