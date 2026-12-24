// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// PatchCatalogEntityRequestMetadata Metadata fields to change. The `name` identifies the entity. Other fields follow the
// `EntityV3Metadata` schema, but all are optional and accept `null`.
type PatchCatalogEntityRequestMetadata struct {
	// Name of the entity to patch. It cannot be `null`.
	Name string `json:"name"`
	// Namespace of the entity to patch. It has a default value of `default`.
	Namespace datadog.NullableString `json:"namespace,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewPatchCatalogEntityRequestMetadata instantiates a new PatchCatalogEntityRequestMetadata object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewPatchCatalogEntityRequestMetadata(name string) *PatchCatalogEntityRequestMetadata {
	this := PatchCatalogEntityRequestMetadata{}
	this.Name = name
	return &this
}

// NewPatchCatalogEntityRequestMetadataWithDefaults instantiates a new PatchCatalogEntityRequestMetadata object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewPatchCatalogEntityRequestMetadataWithDefaults() *PatchCatalogEntityRequestMetadata {
	this := PatchCatalogEntityRequestMetadata{}
	return &this
}

// GetName returns the Name field value.
func (o *PatchCatalogEntityRequestMetadata) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *PatchCatalogEntityRequestMetadata) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *PatchCatalogEntityRequestMetadata) SetName(v string) {
	o.Name = v
}

// GetNamespace returns the Namespace field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *PatchCatalogEntityRequestMetadata) GetNamespace() string {
	if o == nil || o.Namespace.Get() == nil {
		var ret string
		return ret
	}
	return *o.Namespace.Get()
}

// GetNamespaceOk returns a tuple with the Namespace field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *PatchCatalogEntityRequestMetadata) GetNamespaceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Namespace.Get(), o.Namespace.IsSet()
}

// HasNamespace returns a boolean if a field has been set.
func (o *PatchCatalogEntityRequestMetadata) HasNamespace() bool {
	return o != nil && o.Namespace.IsSet()
}

// SetNamespace gets a reference to the given datadog.NullableString and assigns it to the Namespace field.
func (o *PatchCatalogEntityRequestMetadata) SetNamespace(v string) {
	o.Namespace.Set(&v)
}

// SetNamespaceNil sets the value for Namespace to be an explicit nil.
func (o *PatchCatalogEntityRequestMetadata) SetNamespaceNil() {
	o.Namespace.Set(nil)
}

// UnsetNamespace ensures that no value is present for Namespace, not even an explicit nil.
func (o *PatchCatalogEntityRequestMetadata) UnsetNamespace() {
	o.Namespace.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o PatchCatalogEntityRequestMetadata) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["name"] = o.Name
	if o.Namespace.IsSet() {
		toSerialize["namespace"] = o.Namespace.Get()
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *PatchCatalogEntityRequestMetadata) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Name      *string                `json:"name"`
		Namespace datadog.NullableString `json:"namespace,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"name", "namespace"})
	} else {
		return err
	}
	o.Name = *all.Name
	o.Namespace = all.Namespace

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
