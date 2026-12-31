// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// UpdateCatalogEntityRequestMetadata Metadata fields to change. The `name` and `namespace` identify the entity. Other fields follow the
// `EntityV3Metadata` schema, but all are optional and accept `null`.
type UpdateCatalogEntityRequestMetadata struct {
	// Name of the entity to patch. It cannot be `null`.
	Name string `json:"name"`
	// Namespace of the entity to patch. It has a default value of `default`. It cannot be `null`.
	Namespace *string `json:"namespace,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewUpdateCatalogEntityRequestMetadata instantiates a new UpdateCatalogEntityRequestMetadata object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewUpdateCatalogEntityRequestMetadata(name string) *UpdateCatalogEntityRequestMetadata {
	this := UpdateCatalogEntityRequestMetadata{}
	this.Name = name
	return &this
}

// NewUpdateCatalogEntityRequestMetadataWithDefaults instantiates a new UpdateCatalogEntityRequestMetadata object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewUpdateCatalogEntityRequestMetadataWithDefaults() *UpdateCatalogEntityRequestMetadata {
	this := UpdateCatalogEntityRequestMetadata{}
	return &this
}

// GetName returns the Name field value.
func (o *UpdateCatalogEntityRequestMetadata) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *UpdateCatalogEntityRequestMetadata) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *UpdateCatalogEntityRequestMetadata) SetName(v string) {
	o.Name = v
}

// GetNamespace returns the Namespace field value if set, zero value otherwise.
func (o *UpdateCatalogEntityRequestMetadata) GetNamespace() string {
	if o == nil || o.Namespace == nil {
		var ret string
		return ret
	}
	return *o.Namespace
}

// GetNamespaceOk returns a tuple with the Namespace field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateCatalogEntityRequestMetadata) GetNamespaceOk() (*string, bool) {
	if o == nil || o.Namespace == nil {
		return nil, false
	}
	return o.Namespace, true
}

// HasNamespace returns a boolean if a field has been set.
func (o *UpdateCatalogEntityRequestMetadata) HasNamespace() bool {
	return o != nil && o.Namespace != nil
}

// SetNamespace gets a reference to the given string and assigns it to the Namespace field.
func (o *UpdateCatalogEntityRequestMetadata) SetNamespace(v string) {
	o.Namespace = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o UpdateCatalogEntityRequestMetadata) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["name"] = o.Name
	if o.Namespace != nil {
		toSerialize["namespace"] = o.Namespace
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *UpdateCatalogEntityRequestMetadata) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Name      *string `json:"name"`
		Namespace *string `json:"namespace,omitempty"`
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
