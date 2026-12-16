// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineXsiamDestination The `xsiam` destination sends logs to Palo Alto Cortex XSIAM through its HTTP collector.
//
// **Supported pipeline types:** logs
type ObservabilityPipelineXsiamDestination struct {
	// Configuration for buffer settings on destination components.
	Buffer *ObservabilityPipelineBufferOptions `json:"buffer,omitempty"`
	// Compression configuration for log events. Supports `gzip` and `zlib`.
	Compression *ObservabilityPipelineXsiamDestinationCompression `json:"compression,omitempty"`
	// XSIAM source identifier used when the event field set in `source_identifier_field` is absent.
	// Use it when the incoming logs belong to one known source type.
	DefaultSourceIdentifier *string `json:"default_source_identifier,omitempty"`
	// Encoding format for log events.
	Encoding ObservabilityPipelineXsiamDestinationEncoding `json:"encoding"`
	// Name of the environment variable or secret that holds the XSIAM HTTP collector endpoint URL.
	EndpointUrlKey *string `json:"endpoint_url_key,omitempty"`
	// The unique identifier for this component.
	Id string `json:"id"`
	// A list of component IDs whose output is used as the `input` for this component.
	Inputs []string `json:"inputs"`
	// The name of the event field that holds the XSIAM source identifier.
	// Its value is sent in the `Source-Identifier` HTTP header of each request.
	SourceIdentifierField string `json:"source_identifier_field"`
	// Configuration for enabling TLS encryption between the pipeline component and external services.
	Tls *ObservabilityPipelineTls `json:"tls,omitempty"`
	// Name of the environment variable or secret that holds the XSIAM authentication token.
	TokenKey *string `json:"token_key,omitempty"`
	// The destination type. The value should always be `xsiam`.
	Type ObservabilityPipelineXsiamDestinationType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewObservabilityPipelineXsiamDestination instantiates a new ObservabilityPipelineXsiamDestination object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewObservabilityPipelineXsiamDestination(encoding ObservabilityPipelineXsiamDestinationEncoding, id string, inputs []string, sourceIdentifierField string, typeVar ObservabilityPipelineXsiamDestinationType) *ObservabilityPipelineXsiamDestination {
	this := ObservabilityPipelineXsiamDestination{}
	this.Encoding = encoding
	this.Id = id
	this.Inputs = inputs
	this.SourceIdentifierField = sourceIdentifierField
	this.Type = typeVar
	return &this
}

// NewObservabilityPipelineXsiamDestinationWithDefaults instantiates a new ObservabilityPipelineXsiamDestination object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewObservabilityPipelineXsiamDestinationWithDefaults() *ObservabilityPipelineXsiamDestination {
	this := ObservabilityPipelineXsiamDestination{}
	var typeVar ObservabilityPipelineXsiamDestinationType = OBSERVABILITYPIPELINEXSIAMDESTINATIONTYPE_XSIAM
	this.Type = typeVar
	return &this
}

// GetBuffer returns the Buffer field value if set, zero value otherwise.
func (o *ObservabilityPipelineXsiamDestination) GetBuffer() ObservabilityPipelineBufferOptions {
	if o == nil || o.Buffer == nil {
		var ret ObservabilityPipelineBufferOptions
		return ret
	}
	return *o.Buffer
}

// GetBufferOk returns a tuple with the Buffer field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineXsiamDestination) GetBufferOk() (*ObservabilityPipelineBufferOptions, bool) {
	if o == nil || o.Buffer == nil {
		return nil, false
	}
	return o.Buffer, true
}

// HasBuffer returns a boolean if a field has been set.
func (o *ObservabilityPipelineXsiamDestination) HasBuffer() bool {
	return o != nil && o.Buffer != nil
}

// SetBuffer gets a reference to the given ObservabilityPipelineBufferOptions and assigns it to the Buffer field.
func (o *ObservabilityPipelineXsiamDestination) SetBuffer(v ObservabilityPipelineBufferOptions) {
	o.Buffer = &v
}

// GetCompression returns the Compression field value if set, zero value otherwise.
func (o *ObservabilityPipelineXsiamDestination) GetCompression() ObservabilityPipelineXsiamDestinationCompression {
	if o == nil || o.Compression == nil {
		var ret ObservabilityPipelineXsiamDestinationCompression
		return ret
	}
	return *o.Compression
}

// GetCompressionOk returns a tuple with the Compression field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineXsiamDestination) GetCompressionOk() (*ObservabilityPipelineXsiamDestinationCompression, bool) {
	if o == nil || o.Compression == nil {
		return nil, false
	}
	return o.Compression, true
}

// HasCompression returns a boolean if a field has been set.
func (o *ObservabilityPipelineXsiamDestination) HasCompression() bool {
	return o != nil && o.Compression != nil
}

// SetCompression gets a reference to the given ObservabilityPipelineXsiamDestinationCompression and assigns it to the Compression field.
func (o *ObservabilityPipelineXsiamDestination) SetCompression(v ObservabilityPipelineXsiamDestinationCompression) {
	o.Compression = &v
}

// GetDefaultSourceIdentifier returns the DefaultSourceIdentifier field value if set, zero value otherwise.
func (o *ObservabilityPipelineXsiamDestination) GetDefaultSourceIdentifier() string {
	if o == nil || o.DefaultSourceIdentifier == nil {
		var ret string
		return ret
	}
	return *o.DefaultSourceIdentifier
}

// GetDefaultSourceIdentifierOk returns a tuple with the DefaultSourceIdentifier field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineXsiamDestination) GetDefaultSourceIdentifierOk() (*string, bool) {
	if o == nil || o.DefaultSourceIdentifier == nil {
		return nil, false
	}
	return o.DefaultSourceIdentifier, true
}

// HasDefaultSourceIdentifier returns a boolean if a field has been set.
func (o *ObservabilityPipelineXsiamDestination) HasDefaultSourceIdentifier() bool {
	return o != nil && o.DefaultSourceIdentifier != nil
}

// SetDefaultSourceIdentifier gets a reference to the given string and assigns it to the DefaultSourceIdentifier field.
func (o *ObservabilityPipelineXsiamDestination) SetDefaultSourceIdentifier(v string) {
	o.DefaultSourceIdentifier = &v
}

// GetEncoding returns the Encoding field value.
func (o *ObservabilityPipelineXsiamDestination) GetEncoding() ObservabilityPipelineXsiamDestinationEncoding {
	if o == nil {
		var ret ObservabilityPipelineXsiamDestinationEncoding
		return ret
	}
	return o.Encoding
}

// GetEncodingOk returns a tuple with the Encoding field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineXsiamDestination) GetEncodingOk() (*ObservabilityPipelineXsiamDestinationEncoding, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Encoding, true
}

// SetEncoding sets field value.
func (o *ObservabilityPipelineXsiamDestination) SetEncoding(v ObservabilityPipelineXsiamDestinationEncoding) {
	o.Encoding = v
}

// GetEndpointUrlKey returns the EndpointUrlKey field value if set, zero value otherwise.
func (o *ObservabilityPipelineXsiamDestination) GetEndpointUrlKey() string {
	if o == nil || o.EndpointUrlKey == nil {
		var ret string
		return ret
	}
	return *o.EndpointUrlKey
}

// GetEndpointUrlKeyOk returns a tuple with the EndpointUrlKey field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineXsiamDestination) GetEndpointUrlKeyOk() (*string, bool) {
	if o == nil || o.EndpointUrlKey == nil {
		return nil, false
	}
	return o.EndpointUrlKey, true
}

// HasEndpointUrlKey returns a boolean if a field has been set.
func (o *ObservabilityPipelineXsiamDestination) HasEndpointUrlKey() bool {
	return o != nil && o.EndpointUrlKey != nil
}

// SetEndpointUrlKey gets a reference to the given string and assigns it to the EndpointUrlKey field.
func (o *ObservabilityPipelineXsiamDestination) SetEndpointUrlKey(v string) {
	o.EndpointUrlKey = &v
}

// GetId returns the Id field value.
func (o *ObservabilityPipelineXsiamDestination) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineXsiamDestination) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *ObservabilityPipelineXsiamDestination) SetId(v string) {
	o.Id = v
}

// GetInputs returns the Inputs field value.
func (o *ObservabilityPipelineXsiamDestination) GetInputs() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Inputs
}

// GetInputsOk returns a tuple with the Inputs field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineXsiamDestination) GetInputsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Inputs, true
}

// SetInputs sets field value.
func (o *ObservabilityPipelineXsiamDestination) SetInputs(v []string) {
	o.Inputs = v
}

// GetSourceIdentifierField returns the SourceIdentifierField field value.
func (o *ObservabilityPipelineXsiamDestination) GetSourceIdentifierField() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.SourceIdentifierField
}

// GetSourceIdentifierFieldOk returns a tuple with the SourceIdentifierField field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineXsiamDestination) GetSourceIdentifierFieldOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceIdentifierField, true
}

// SetSourceIdentifierField sets field value.
func (o *ObservabilityPipelineXsiamDestination) SetSourceIdentifierField(v string) {
	o.SourceIdentifierField = v
}

// GetTls returns the Tls field value if set, zero value otherwise.
func (o *ObservabilityPipelineXsiamDestination) GetTls() ObservabilityPipelineTls {
	if o == nil || o.Tls == nil {
		var ret ObservabilityPipelineTls
		return ret
	}
	return *o.Tls
}

// GetTlsOk returns a tuple with the Tls field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineXsiamDestination) GetTlsOk() (*ObservabilityPipelineTls, bool) {
	if o == nil || o.Tls == nil {
		return nil, false
	}
	return o.Tls, true
}

// HasTls returns a boolean if a field has been set.
func (o *ObservabilityPipelineXsiamDestination) HasTls() bool {
	return o != nil && o.Tls != nil
}

// SetTls gets a reference to the given ObservabilityPipelineTls and assigns it to the Tls field.
func (o *ObservabilityPipelineXsiamDestination) SetTls(v ObservabilityPipelineTls) {
	o.Tls = &v
}

// GetTokenKey returns the TokenKey field value if set, zero value otherwise.
func (o *ObservabilityPipelineXsiamDestination) GetTokenKey() string {
	if o == nil || o.TokenKey == nil {
		var ret string
		return ret
	}
	return *o.TokenKey
}

// GetTokenKeyOk returns a tuple with the TokenKey field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineXsiamDestination) GetTokenKeyOk() (*string, bool) {
	if o == nil || o.TokenKey == nil {
		return nil, false
	}
	return o.TokenKey, true
}

// HasTokenKey returns a boolean if a field has been set.
func (o *ObservabilityPipelineXsiamDestination) HasTokenKey() bool {
	return o != nil && o.TokenKey != nil
}

// SetTokenKey gets a reference to the given string and assigns it to the TokenKey field.
func (o *ObservabilityPipelineXsiamDestination) SetTokenKey(v string) {
	o.TokenKey = &v
}

// GetType returns the Type field value.
func (o *ObservabilityPipelineXsiamDestination) GetType() ObservabilityPipelineXsiamDestinationType {
	if o == nil {
		var ret ObservabilityPipelineXsiamDestinationType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineXsiamDestination) GetTypeOk() (*ObservabilityPipelineXsiamDestinationType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ObservabilityPipelineXsiamDestination) SetType(v ObservabilityPipelineXsiamDestinationType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ObservabilityPipelineXsiamDestination) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Buffer != nil {
		toSerialize["buffer"] = o.Buffer
	}
	if o.Compression != nil {
		toSerialize["compression"] = o.Compression
	}
	if o.DefaultSourceIdentifier != nil {
		toSerialize["default_source_identifier"] = o.DefaultSourceIdentifier
	}
	toSerialize["encoding"] = o.Encoding
	if o.EndpointUrlKey != nil {
		toSerialize["endpoint_url_key"] = o.EndpointUrlKey
	}
	toSerialize["id"] = o.Id
	toSerialize["inputs"] = o.Inputs
	toSerialize["source_identifier_field"] = o.SourceIdentifierField
	if o.Tls != nil {
		toSerialize["tls"] = o.Tls
	}
	if o.TokenKey != nil {
		toSerialize["token_key"] = o.TokenKey
	}
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ObservabilityPipelineXsiamDestination) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Buffer                  *ObservabilityPipelineBufferOptions               `json:"buffer,omitempty"`
		Compression             *ObservabilityPipelineXsiamDestinationCompression `json:"compression,omitempty"`
		DefaultSourceIdentifier *string                                           `json:"default_source_identifier,omitempty"`
		Encoding                *ObservabilityPipelineXsiamDestinationEncoding    `json:"encoding"`
		EndpointUrlKey          *string                                           `json:"endpoint_url_key,omitempty"`
		Id                      *string                                           `json:"id"`
		Inputs                  *[]string                                         `json:"inputs"`
		SourceIdentifierField   *string                                           `json:"source_identifier_field"`
		Tls                     *ObservabilityPipelineTls                         `json:"tls,omitempty"`
		TokenKey                *string                                           `json:"token_key,omitempty"`
		Type                    *ObservabilityPipelineXsiamDestinationType        `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Encoding == nil {
		return fmt.Errorf("required field encoding missing")
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Inputs == nil {
		return fmt.Errorf("required field inputs missing")
	}
	if all.SourceIdentifierField == nil {
		return fmt.Errorf("required field source_identifier_field missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"buffer", "compression", "default_source_identifier", "encoding", "endpoint_url_key", "id", "inputs", "source_identifier_field", "tls", "token_key", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Buffer = all.Buffer
	if all.Compression != nil && all.Compression.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Compression = all.Compression
	o.DefaultSourceIdentifier = all.DefaultSourceIdentifier
	if !all.Encoding.IsValid() {
		hasInvalidField = true
	} else {
		o.Encoding = *all.Encoding
	}
	o.EndpointUrlKey = all.EndpointUrlKey
	o.Id = *all.Id
	o.Inputs = *all.Inputs
	o.SourceIdentifierField = *all.SourceIdentifierField
	if all.Tls != nil && all.Tls.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Tls = all.Tls
	o.TokenKey = all.TokenKey
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
