// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineOpentelemetrySourceHttp Settings for the HTTP listener of the `opentelemetry` source. Only supported in logs pipelines;
// does not apply to OTLP over gRPC. Requires Observability Pipelines Worker 2.27.0 or later.
type ObservabilityPipelineOpentelemetrySourceHttp struct {
	// Exact HTTP request header names whose values are copied onto each log event, as top-level fields
	// named after the header. Names are matched case-insensitively. A field that already exists on the
	// event is kept, and a header missing from the request sets its field to `null`.
	//
	// Header values become event data: they are sent to downstream destinations and appear in Live
	// Capture samples. Credential headers, such as `Authorization` and the source's own token headers,
	// are rejected.
	Headers []string `json:"headers,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewObservabilityPipelineOpentelemetrySourceHttp instantiates a new ObservabilityPipelineOpentelemetrySourceHttp object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewObservabilityPipelineOpentelemetrySourceHttp() *ObservabilityPipelineOpentelemetrySourceHttp {
	this := ObservabilityPipelineOpentelemetrySourceHttp{}
	return &this
}

// NewObservabilityPipelineOpentelemetrySourceHttpWithDefaults instantiates a new ObservabilityPipelineOpentelemetrySourceHttp object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewObservabilityPipelineOpentelemetrySourceHttpWithDefaults() *ObservabilityPipelineOpentelemetrySourceHttp {
	this := ObservabilityPipelineOpentelemetrySourceHttp{}
	return &this
}

// GetHeaders returns the Headers field value if set, zero value otherwise.
func (o *ObservabilityPipelineOpentelemetrySourceHttp) GetHeaders() []string {
	if o == nil || o.Headers == nil {
		var ret []string
		return ret
	}
	return o.Headers
}

// GetHeadersOk returns a tuple with the Headers field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineOpentelemetrySourceHttp) GetHeadersOk() (*[]string, bool) {
	if o == nil || o.Headers == nil {
		return nil, false
	}
	return &o.Headers, true
}

// HasHeaders returns a boolean if a field has been set.
func (o *ObservabilityPipelineOpentelemetrySourceHttp) HasHeaders() bool {
	return o != nil && o.Headers != nil
}

// SetHeaders gets a reference to the given []string and assigns it to the Headers field.
func (o *ObservabilityPipelineOpentelemetrySourceHttp) SetHeaders(v []string) {
	o.Headers = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ObservabilityPipelineOpentelemetrySourceHttp) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Headers != nil {
		toSerialize["headers"] = o.Headers
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ObservabilityPipelineOpentelemetrySourceHttp) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Headers []string `json:"headers,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"headers"})
	} else {
		return err
	}
	o.Headers = all.Headers

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
