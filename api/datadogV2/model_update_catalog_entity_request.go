// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// UpdateCatalogEntityRequest Partial entity document. Only the fields in the request change.
// `apiVersion`, `kind`, `metadata.name`, and `metadata.namespace` identify the entity and cannot be `null`.
// If you omit `metadata.namespace`, it defaults to `default`. Any other field accepts `null`, which removes it.
type UpdateCatalogEntityRequest struct {
	// The schema version of the entity to patch. It must match the stored entity.
	// Only `v3` is supported.
	ApiVersion string `json:"apiVersion"`
	// Datadog product fields to change. Objects merge key by key. Lists and single values are
	// replaced as a whole.
	Datadog map[string]interface{} `json:"datadog,omitempty"`
	// Custom extensions. The server replaces each extension named here as a whole and does not
	// change the others. Use `null` to remove an extension.
	Extensions map[string]interface{} `json:"extensions,omitempty"`
	// Integration fields to change. Objects merge key by key. Lists and single values are
	// replaced as a whole.
	Integrations map[string]interface{} `json:"integrations,omitempty"`
	// The kind of the entity to patch.
	Kind string `json:"kind"`
	// Metadata fields to change. The `name` and `namespace` identify the entity. Other fields follow the
	// `EntityV3Metadata` schema, but all are optional and accept `null`.
	Metadata UpdateCatalogEntityRequestMetadata `json:"metadata"`
	// Kind-specific fields to change. Objects merge key by key. Lists and single values are
	// replaced as a whole.
	Spec map[string]interface{} `json:"spec,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewUpdateCatalogEntityRequest instantiates a new UpdateCatalogEntityRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewUpdateCatalogEntityRequest(apiVersion string, kind string, metadata UpdateCatalogEntityRequestMetadata) *UpdateCatalogEntityRequest {
	this := UpdateCatalogEntityRequest{}
	this.ApiVersion = apiVersion
	this.Kind = kind
	this.Metadata = metadata
	return &this
}

// NewUpdateCatalogEntityRequestWithDefaults instantiates a new UpdateCatalogEntityRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewUpdateCatalogEntityRequestWithDefaults() *UpdateCatalogEntityRequest {
	this := UpdateCatalogEntityRequest{}
	return &this
}

// GetApiVersion returns the ApiVersion field value.
func (o *UpdateCatalogEntityRequest) GetApiVersion() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ApiVersion
}

// GetApiVersionOk returns a tuple with the ApiVersion field value
// and a boolean to check if the value has been set.
func (o *UpdateCatalogEntityRequest) GetApiVersionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ApiVersion, true
}

// SetApiVersion sets field value.
func (o *UpdateCatalogEntityRequest) SetApiVersion(v string) {
	o.ApiVersion = v
}

// GetDatadog returns the Datadog field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *UpdateCatalogEntityRequest) GetDatadog() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Datadog
}

// GetDatadogOk returns a tuple with the Datadog field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *UpdateCatalogEntityRequest) GetDatadogOk() (*map[string]interface{}, bool) {
	if o == nil || o.Datadog == nil {
		return nil, false
	}
	return &o.Datadog, true
}

// HasDatadog returns a boolean if a field has been set.
func (o *UpdateCatalogEntityRequest) HasDatadog() bool {
	return o != nil && o.Datadog != nil
}

// SetDatadog gets a reference to the given map[string]interface{} and assigns it to the Datadog field.
func (o *UpdateCatalogEntityRequest) SetDatadog(v map[string]interface{}) {
	o.Datadog = v
}

// GetExtensions returns the Extensions field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *UpdateCatalogEntityRequest) GetExtensions() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Extensions
}

// GetExtensionsOk returns a tuple with the Extensions field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *UpdateCatalogEntityRequest) GetExtensionsOk() (*map[string]interface{}, bool) {
	if o == nil || o.Extensions == nil {
		return nil, false
	}
	return &o.Extensions, true
}

// HasExtensions returns a boolean if a field has been set.
func (o *UpdateCatalogEntityRequest) HasExtensions() bool {
	return o != nil && o.Extensions != nil
}

// SetExtensions gets a reference to the given map[string]interface{} and assigns it to the Extensions field.
func (o *UpdateCatalogEntityRequest) SetExtensions(v map[string]interface{}) {
	o.Extensions = v
}

// GetIntegrations returns the Integrations field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *UpdateCatalogEntityRequest) GetIntegrations() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Integrations
}

// GetIntegrationsOk returns a tuple with the Integrations field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *UpdateCatalogEntityRequest) GetIntegrationsOk() (*map[string]interface{}, bool) {
	if o == nil || o.Integrations == nil {
		return nil, false
	}
	return &o.Integrations, true
}

// HasIntegrations returns a boolean if a field has been set.
func (o *UpdateCatalogEntityRequest) HasIntegrations() bool {
	return o != nil && o.Integrations != nil
}

// SetIntegrations gets a reference to the given map[string]interface{} and assigns it to the Integrations field.
func (o *UpdateCatalogEntityRequest) SetIntegrations(v map[string]interface{}) {
	o.Integrations = v
}

// GetKind returns the Kind field value.
func (o *UpdateCatalogEntityRequest) GetKind() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Kind
}

// GetKindOk returns a tuple with the Kind field value
// and a boolean to check if the value has been set.
func (o *UpdateCatalogEntityRequest) GetKindOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Kind, true
}

// SetKind sets field value.
func (o *UpdateCatalogEntityRequest) SetKind(v string) {
	o.Kind = v
}

// GetMetadata returns the Metadata field value.
func (o *UpdateCatalogEntityRequest) GetMetadata() UpdateCatalogEntityRequestMetadata {
	if o == nil {
		var ret UpdateCatalogEntityRequestMetadata
		return ret
	}
	return o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value
// and a boolean to check if the value has been set.
func (o *UpdateCatalogEntityRequest) GetMetadataOk() (*UpdateCatalogEntityRequestMetadata, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Metadata, true
}

// SetMetadata sets field value.
func (o *UpdateCatalogEntityRequest) SetMetadata(v UpdateCatalogEntityRequestMetadata) {
	o.Metadata = v
}

// GetSpec returns the Spec field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *UpdateCatalogEntityRequest) GetSpec() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Spec
}

// GetSpecOk returns a tuple with the Spec field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *UpdateCatalogEntityRequest) GetSpecOk() (*map[string]interface{}, bool) {
	if o == nil || o.Spec == nil {
		return nil, false
	}
	return &o.Spec, true
}

// HasSpec returns a boolean if a field has been set.
func (o *UpdateCatalogEntityRequest) HasSpec() bool {
	return o != nil && o.Spec != nil
}

// SetSpec gets a reference to the given map[string]interface{} and assigns it to the Spec field.
func (o *UpdateCatalogEntityRequest) SetSpec(v map[string]interface{}) {
	o.Spec = v
}

// MarshalJSON serializes the struct using spec logic.
func (o UpdateCatalogEntityRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["apiVersion"] = o.ApiVersion
	if o.Datadog != nil {
		toSerialize["datadog"] = o.Datadog
	}
	if o.Extensions != nil {
		toSerialize["extensions"] = o.Extensions
	}
	if o.Integrations != nil {
		toSerialize["integrations"] = o.Integrations
	}
	toSerialize["kind"] = o.Kind
	toSerialize["metadata"] = o.Metadata
	if o.Spec != nil {
		toSerialize["spec"] = o.Spec
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *UpdateCatalogEntityRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ApiVersion   *string                             `json:"apiVersion"`
		Datadog      map[string]interface{}              `json:"datadog,omitempty"`
		Extensions   map[string]interface{}              `json:"extensions,omitempty"`
		Integrations map[string]interface{}              `json:"integrations,omitempty"`
		Kind         *string                             `json:"kind"`
		Metadata     *UpdateCatalogEntityRequestMetadata `json:"metadata"`
		Spec         map[string]interface{}              `json:"spec,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ApiVersion == nil {
		return fmt.Errorf("required field apiVersion missing")
	}
	if all.Kind == nil {
		return fmt.Errorf("required field kind missing")
	}
	if all.Metadata == nil {
		return fmt.Errorf("required field metadata missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"apiVersion", "datadog", "extensions", "integrations", "kind", "metadata", "spec"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ApiVersion = *all.ApiVersion
	o.Datadog = all.Datadog
	o.Extensions = all.Extensions
	o.Integrations = all.Integrations
	o.Kind = *all.Kind
	if all.Metadata.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Metadata = *all.Metadata
	o.Spec = all.Spec

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
