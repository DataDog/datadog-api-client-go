// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// WildcardWidgetDefinitionSpecification Wildcard Widget Definition Specification.
type WildcardWidgetDefinitionSpecification struct {
	// Vega or Vega-Lite specification JSON object.
	Contents map[string]interface{} `json:"contents"`
	// Specification format for a Wildcard widget (`vega` or `vega-lite`).
	// - `vega-lite` is concise and recommended for most visualizations.
	// - `vega` provides lower-level grammar control.
	Type WildcardSpecificationType `json:"type"`
	// Version.
	Version *string `json:"version,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewWildcardWidgetDefinitionSpecification instantiates a new WildcardWidgetDefinitionSpecification object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewWildcardWidgetDefinitionSpecification(contents map[string]interface{}, typeVar WildcardSpecificationType) *WildcardWidgetDefinitionSpecification {
	this := WildcardWidgetDefinitionSpecification{}
	this.Contents = contents
	this.Type = typeVar
	return &this
}

// NewWildcardWidgetDefinitionSpecificationWithDefaults instantiates a new WildcardWidgetDefinitionSpecification object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewWildcardWidgetDefinitionSpecificationWithDefaults() *WildcardWidgetDefinitionSpecification {
	this := WildcardWidgetDefinitionSpecification{}
	return &this
}

// GetContents returns the Contents field value.
func (o *WildcardWidgetDefinitionSpecification) GetContents() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Contents
}

// GetContentsOk returns a tuple with the Contents field value
// and a boolean to check if the value has been set.
func (o *WildcardWidgetDefinitionSpecification) GetContentsOk() (*map[string]interface{}, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Contents, true
}

// SetContents sets field value.
func (o *WildcardWidgetDefinitionSpecification) SetContents(v map[string]interface{}) {
	o.Contents = v
}

// GetType returns the Type field value.
func (o *WildcardWidgetDefinitionSpecification) GetType() WildcardSpecificationType {
	if o == nil {
		var ret WildcardSpecificationType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *WildcardWidgetDefinitionSpecification) GetTypeOk() (*WildcardSpecificationType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *WildcardWidgetDefinitionSpecification) SetType(v WildcardSpecificationType) {
	o.Type = v
}

// GetVersion returns the Version field value if set, zero value otherwise.
func (o *WildcardWidgetDefinitionSpecification) GetVersion() string {
	if o == nil || o.Version == nil {
		var ret string
		return ret
	}
	return *o.Version
}

// GetVersionOk returns a tuple with the Version field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WildcardWidgetDefinitionSpecification) GetVersionOk() (*string, bool) {
	if o == nil || o.Version == nil {
		return nil, false
	}
	return o.Version, true
}

// HasVersion returns a boolean if a field has been set.
func (o *WildcardWidgetDefinitionSpecification) HasVersion() bool {
	return o != nil && o.Version != nil
}

// SetVersion gets a reference to the given string and assigns it to the Version field.
func (o *WildcardWidgetDefinitionSpecification) SetVersion(v string) {
	o.Version = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o WildcardWidgetDefinitionSpecification) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["contents"] = o.Contents
	toSerialize["type"] = o.Type
	if o.Version != nil {
		toSerialize["version"] = o.Version
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *WildcardWidgetDefinitionSpecification) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Contents *map[string]interface{}    `json:"contents"`
		Type     *WildcardSpecificationType `json:"type"`
		Version  *string                    `json:"version,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Contents == nil {
		return fmt.Errorf("required field contents missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}

	hasInvalidField := false
	o.Contents = *all.Contents
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}
	o.Version = all.Version

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
