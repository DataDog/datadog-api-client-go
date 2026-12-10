// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkEndpointUpdate Changes to the endpoint. Omitted fields are left unchanged; `extra_body: {}` removes the extra body and `server_metrics_urls: []` removes the server metrics URLs.
type GpuBenchmarkEndpointUpdate struct {
	// Fields merged into the body of every request, such as sampling parameters. At most 32
	// fields and 4096 bytes encoded. Fields that runs set themselves are rejected: `model`,
	// `messages`, `prompt`, `stream`, `stream_options`, `n`, `max_tokens`,
	// `max_completion_tokens`, `min_tokens` (see `workload.force_min_tokens`) and
	// `ignore_eos`. Part of the run definition. Stored and returned as is, so not for
	// secrets: use headers. On update, it replaces the stored extra body as a whole, and `{}`
	// removes it.
	ExtraBody map[string]interface{} `json:"extra_body,omitempty"`
	// Custom headers to send with every request.
	Headers []GpuBenchmarkHeaderInput `json:"headers,omitempty"`
	// Model name sent in requests.
	Model *string `json:"model,omitempty"`
	// Prometheus endpoints scraped during runs in addition to the endpoint's own, such as an
	// engine worker's `/metrics` behind a frontend. Each follows the same host rules as
	// `endpoint.url` for the benchmark's location, and appears once. Not part of the run
	// definition. On update, they replace the stored URLs as a whole, and `[]` removes them.
	ServerMetricsUrls []string `json:"server_metrics_urls,omitempty"`
	// Whether requests stream their responses.
	Streaming *bool `json:"streaming,omitempty"`
	// Base URL of the endpoint.
	Url *string `json:"url,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkEndpointUpdate instantiates a new GpuBenchmarkEndpointUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkEndpointUpdate() *GpuBenchmarkEndpointUpdate {
	this := GpuBenchmarkEndpointUpdate{}
	return &this
}

// NewGpuBenchmarkEndpointUpdateWithDefaults instantiates a new GpuBenchmarkEndpointUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkEndpointUpdateWithDefaults() *GpuBenchmarkEndpointUpdate {
	this := GpuBenchmarkEndpointUpdate{}
	return &this
}

// GetExtraBody returns the ExtraBody field value if set, zero value otherwise.
func (o *GpuBenchmarkEndpointUpdate) GetExtraBody() map[string]interface{} {
	if o == nil || o.ExtraBody == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.ExtraBody
}

// GetExtraBodyOk returns a tuple with the ExtraBody field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkEndpointUpdate) GetExtraBodyOk() (*map[string]interface{}, bool) {
	if o == nil || o.ExtraBody == nil {
		return nil, false
	}
	return &o.ExtraBody, true
}

// HasExtraBody returns a boolean if a field has been set.
func (o *GpuBenchmarkEndpointUpdate) HasExtraBody() bool {
	return o != nil && o.ExtraBody != nil
}

// SetExtraBody gets a reference to the given map[string]interface{} and assigns it to the ExtraBody field.
func (o *GpuBenchmarkEndpointUpdate) SetExtraBody(v map[string]interface{}) {
	o.ExtraBody = v
}

// GetHeaders returns the Headers field value if set, zero value otherwise.
func (o *GpuBenchmarkEndpointUpdate) GetHeaders() []GpuBenchmarkHeaderInput {
	if o == nil || o.Headers == nil {
		var ret []GpuBenchmarkHeaderInput
		return ret
	}
	return o.Headers
}

// GetHeadersOk returns a tuple with the Headers field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkEndpointUpdate) GetHeadersOk() (*[]GpuBenchmarkHeaderInput, bool) {
	if o == nil || o.Headers == nil {
		return nil, false
	}
	return &o.Headers, true
}

// HasHeaders returns a boolean if a field has been set.
func (o *GpuBenchmarkEndpointUpdate) HasHeaders() bool {
	return o != nil && o.Headers != nil
}

// SetHeaders gets a reference to the given []GpuBenchmarkHeaderInput and assigns it to the Headers field.
func (o *GpuBenchmarkEndpointUpdate) SetHeaders(v []GpuBenchmarkHeaderInput) {
	o.Headers = v
}

// GetModel returns the Model field value if set, zero value otherwise.
func (o *GpuBenchmarkEndpointUpdate) GetModel() string {
	if o == nil || o.Model == nil {
		var ret string
		return ret
	}
	return *o.Model
}

// GetModelOk returns a tuple with the Model field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkEndpointUpdate) GetModelOk() (*string, bool) {
	if o == nil || o.Model == nil {
		return nil, false
	}
	return o.Model, true
}

// HasModel returns a boolean if a field has been set.
func (o *GpuBenchmarkEndpointUpdate) HasModel() bool {
	return o != nil && o.Model != nil
}

// SetModel gets a reference to the given string and assigns it to the Model field.
func (o *GpuBenchmarkEndpointUpdate) SetModel(v string) {
	o.Model = &v
}

// GetServerMetricsUrls returns the ServerMetricsUrls field value if set, zero value otherwise.
func (o *GpuBenchmarkEndpointUpdate) GetServerMetricsUrls() []string {
	if o == nil || o.ServerMetricsUrls == nil {
		var ret []string
		return ret
	}
	return o.ServerMetricsUrls
}

// GetServerMetricsUrlsOk returns a tuple with the ServerMetricsUrls field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkEndpointUpdate) GetServerMetricsUrlsOk() (*[]string, bool) {
	if o == nil || o.ServerMetricsUrls == nil {
		return nil, false
	}
	return &o.ServerMetricsUrls, true
}

// HasServerMetricsUrls returns a boolean if a field has been set.
func (o *GpuBenchmarkEndpointUpdate) HasServerMetricsUrls() bool {
	return o != nil && o.ServerMetricsUrls != nil
}

// SetServerMetricsUrls gets a reference to the given []string and assigns it to the ServerMetricsUrls field.
func (o *GpuBenchmarkEndpointUpdate) SetServerMetricsUrls(v []string) {
	o.ServerMetricsUrls = v
}

// GetStreaming returns the Streaming field value if set, zero value otherwise.
func (o *GpuBenchmarkEndpointUpdate) GetStreaming() bool {
	if o == nil || o.Streaming == nil {
		var ret bool
		return ret
	}
	return *o.Streaming
}

// GetStreamingOk returns a tuple with the Streaming field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkEndpointUpdate) GetStreamingOk() (*bool, bool) {
	if o == nil || o.Streaming == nil {
		return nil, false
	}
	return o.Streaming, true
}

// HasStreaming returns a boolean if a field has been set.
func (o *GpuBenchmarkEndpointUpdate) HasStreaming() bool {
	return o != nil && o.Streaming != nil
}

// SetStreaming gets a reference to the given bool and assigns it to the Streaming field.
func (o *GpuBenchmarkEndpointUpdate) SetStreaming(v bool) {
	o.Streaming = &v
}

// GetUrl returns the Url field value if set, zero value otherwise.
func (o *GpuBenchmarkEndpointUpdate) GetUrl() string {
	if o == nil || o.Url == nil {
		var ret string
		return ret
	}
	return *o.Url
}

// GetUrlOk returns a tuple with the Url field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkEndpointUpdate) GetUrlOk() (*string, bool) {
	if o == nil || o.Url == nil {
		return nil, false
	}
	return o.Url, true
}

// HasUrl returns a boolean if a field has been set.
func (o *GpuBenchmarkEndpointUpdate) HasUrl() bool {
	return o != nil && o.Url != nil
}

// SetUrl gets a reference to the given string and assigns it to the Url field.
func (o *GpuBenchmarkEndpointUpdate) SetUrl(v string) {
	o.Url = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkEndpointUpdate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ExtraBody != nil {
		toSerialize["extra_body"] = o.ExtraBody
	}
	if o.Headers != nil {
		toSerialize["headers"] = o.Headers
	}
	if o.Model != nil {
		toSerialize["model"] = o.Model
	}
	if o.ServerMetricsUrls != nil {
		toSerialize["server_metrics_urls"] = o.ServerMetricsUrls
	}
	if o.Streaming != nil {
		toSerialize["streaming"] = o.Streaming
	}
	if o.Url != nil {
		toSerialize["url"] = o.Url
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkEndpointUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ExtraBody         map[string]interface{}    `json:"extra_body,omitempty"`
		Headers           []GpuBenchmarkHeaderInput `json:"headers,omitempty"`
		Model             *string                   `json:"model,omitempty"`
		ServerMetricsUrls []string                  `json:"server_metrics_urls,omitempty"`
		Streaming         *bool                     `json:"streaming,omitempty"`
		Url               *string                   `json:"url,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"extra_body", "headers", "model", "server_metrics_urls", "streaming", "url"})
	} else {
		return err
	}
	o.ExtraBody = all.ExtraBody
	o.Headers = all.Headers
	o.Model = all.Model
	o.ServerMetricsUrls = all.ServerMetricsUrls
	o.Streaming = all.Streaming
	o.Url = all.Url

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
