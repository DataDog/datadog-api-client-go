// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkConnectionTestAttributes What one test request to the endpoint got back.
type GpuBenchmarkConnectionTestAttributes struct {
	// The OpenAI-compatible chat completions endpoint under test.
	Endpoint GpuBenchmarkEndpoint `json:"endpoint"`
	// Why the request failed.
	Error *string `json:"error,omitempty"`
	// Status code of the chat completion response. Omitted when there was none.
	HttpStatus *int64 `json:"http_status,omitempty"`
	// Time to the whole response, in milliseconds.
	LatencyMs float64 `json:"latency_ms"`
	// Whether `GET /v1/models` lists the model. Omitted when the endpoint doesn't serve it.
	ModelListed *bool `json:"model_listed,omitempty"`
	// Whether the endpoint answered with a success status and at least one token.
	Ok bool `json:"ok"`
	// Number of output tokens received.
	OutputTokens int64 `json:"output_tokens"`
	// Whether the content arrived in more than one chunk.
	Streamed bool `json:"streamed"`
	// Time to the first content token, or to the whole response when not streaming, in milliseconds.
	TtftMs float64 `json:"ttft_ms"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkConnectionTestAttributes instantiates a new GpuBenchmarkConnectionTestAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkConnectionTestAttributes(endpoint GpuBenchmarkEndpoint, latencyMs float64, ok bool, outputTokens int64, streamed bool, ttftMs float64) *GpuBenchmarkConnectionTestAttributes {
	this := GpuBenchmarkConnectionTestAttributes{}
	this.Endpoint = endpoint
	this.LatencyMs = latencyMs
	this.Ok = ok
	this.OutputTokens = outputTokens
	this.Streamed = streamed
	this.TtftMs = ttftMs
	return &this
}

// NewGpuBenchmarkConnectionTestAttributesWithDefaults instantiates a new GpuBenchmarkConnectionTestAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkConnectionTestAttributesWithDefaults() *GpuBenchmarkConnectionTestAttributes {
	this := GpuBenchmarkConnectionTestAttributes{}
	return &this
}

// GetEndpoint returns the Endpoint field value.
func (o *GpuBenchmarkConnectionTestAttributes) GetEndpoint() GpuBenchmarkEndpoint {
	if o == nil {
		var ret GpuBenchmarkEndpoint
		return ret
	}
	return o.Endpoint
}

// GetEndpointOk returns a tuple with the Endpoint field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConnectionTestAttributes) GetEndpointOk() (*GpuBenchmarkEndpoint, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Endpoint, true
}

// SetEndpoint sets field value.
func (o *GpuBenchmarkConnectionTestAttributes) SetEndpoint(v GpuBenchmarkEndpoint) {
	o.Endpoint = v
}

// GetError returns the Error field value if set, zero value otherwise.
func (o *GpuBenchmarkConnectionTestAttributes) GetError() string {
	if o == nil || o.Error == nil {
		var ret string
		return ret
	}
	return *o.Error
}

// GetErrorOk returns a tuple with the Error field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConnectionTestAttributes) GetErrorOk() (*string, bool) {
	if o == nil || o.Error == nil {
		return nil, false
	}
	return o.Error, true
}

// HasError returns a boolean if a field has been set.
func (o *GpuBenchmarkConnectionTestAttributes) HasError() bool {
	return o != nil && o.Error != nil
}

// SetError gets a reference to the given string and assigns it to the Error field.
func (o *GpuBenchmarkConnectionTestAttributes) SetError(v string) {
	o.Error = &v
}

// GetHttpStatus returns the HttpStatus field value if set, zero value otherwise.
func (o *GpuBenchmarkConnectionTestAttributes) GetHttpStatus() int64 {
	if o == nil || o.HttpStatus == nil {
		var ret int64
		return ret
	}
	return *o.HttpStatus
}

// GetHttpStatusOk returns a tuple with the HttpStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConnectionTestAttributes) GetHttpStatusOk() (*int64, bool) {
	if o == nil || o.HttpStatus == nil {
		return nil, false
	}
	return o.HttpStatus, true
}

// HasHttpStatus returns a boolean if a field has been set.
func (o *GpuBenchmarkConnectionTestAttributes) HasHttpStatus() bool {
	return o != nil && o.HttpStatus != nil
}

// SetHttpStatus gets a reference to the given int64 and assigns it to the HttpStatus field.
func (o *GpuBenchmarkConnectionTestAttributes) SetHttpStatus(v int64) {
	o.HttpStatus = &v
}

// GetLatencyMs returns the LatencyMs field value.
func (o *GpuBenchmarkConnectionTestAttributes) GetLatencyMs() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.LatencyMs
}

// GetLatencyMsOk returns a tuple with the LatencyMs field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConnectionTestAttributes) GetLatencyMsOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LatencyMs, true
}

// SetLatencyMs sets field value.
func (o *GpuBenchmarkConnectionTestAttributes) SetLatencyMs(v float64) {
	o.LatencyMs = v
}

// GetModelListed returns the ModelListed field value if set, zero value otherwise.
func (o *GpuBenchmarkConnectionTestAttributes) GetModelListed() bool {
	if o == nil || o.ModelListed == nil {
		var ret bool
		return ret
	}
	return *o.ModelListed
}

// GetModelListedOk returns a tuple with the ModelListed field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConnectionTestAttributes) GetModelListedOk() (*bool, bool) {
	if o == nil || o.ModelListed == nil {
		return nil, false
	}
	return o.ModelListed, true
}

// HasModelListed returns a boolean if a field has been set.
func (o *GpuBenchmarkConnectionTestAttributes) HasModelListed() bool {
	return o != nil && o.ModelListed != nil
}

// SetModelListed gets a reference to the given bool and assigns it to the ModelListed field.
func (o *GpuBenchmarkConnectionTestAttributes) SetModelListed(v bool) {
	o.ModelListed = &v
}

// GetOk returns the Ok field value.
func (o *GpuBenchmarkConnectionTestAttributes) GetOk() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Ok
}

// GetOkOk returns a tuple with the Ok field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConnectionTestAttributes) GetOkOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Ok, true
}

// SetOk sets field value.
func (o *GpuBenchmarkConnectionTestAttributes) SetOk(v bool) {
	o.Ok = v
}

// GetOutputTokens returns the OutputTokens field value.
func (o *GpuBenchmarkConnectionTestAttributes) GetOutputTokens() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.OutputTokens
}

// GetOutputTokensOk returns a tuple with the OutputTokens field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConnectionTestAttributes) GetOutputTokensOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OutputTokens, true
}

// SetOutputTokens sets field value.
func (o *GpuBenchmarkConnectionTestAttributes) SetOutputTokens(v int64) {
	o.OutputTokens = v
}

// GetStreamed returns the Streamed field value.
func (o *GpuBenchmarkConnectionTestAttributes) GetStreamed() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Streamed
}

// GetStreamedOk returns a tuple with the Streamed field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConnectionTestAttributes) GetStreamedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Streamed, true
}

// SetStreamed sets field value.
func (o *GpuBenchmarkConnectionTestAttributes) SetStreamed(v bool) {
	o.Streamed = v
}

// GetTtftMs returns the TtftMs field value.
func (o *GpuBenchmarkConnectionTestAttributes) GetTtftMs() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.TtftMs
}

// GetTtftMsOk returns a tuple with the TtftMs field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConnectionTestAttributes) GetTtftMsOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TtftMs, true
}

// SetTtftMs sets field value.
func (o *GpuBenchmarkConnectionTestAttributes) SetTtftMs(v float64) {
	o.TtftMs = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkConnectionTestAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["endpoint"] = o.Endpoint
	if o.Error != nil {
		toSerialize["error"] = o.Error
	}
	if o.HttpStatus != nil {
		toSerialize["http_status"] = o.HttpStatus
	}
	toSerialize["latency_ms"] = o.LatencyMs
	if o.ModelListed != nil {
		toSerialize["model_listed"] = o.ModelListed
	}
	toSerialize["ok"] = o.Ok
	toSerialize["output_tokens"] = o.OutputTokens
	toSerialize["streamed"] = o.Streamed
	toSerialize["ttft_ms"] = o.TtftMs

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkConnectionTestAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Endpoint     *GpuBenchmarkEndpoint `json:"endpoint"`
		Error        *string               `json:"error,omitempty"`
		HttpStatus   *int64                `json:"http_status,omitempty"`
		LatencyMs    *float64              `json:"latency_ms"`
		ModelListed  *bool                 `json:"model_listed,omitempty"`
		Ok           *bool                 `json:"ok"`
		OutputTokens *int64                `json:"output_tokens"`
		Streamed     *bool                 `json:"streamed"`
		TtftMs       *float64              `json:"ttft_ms"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Endpoint == nil {
		return fmt.Errorf("required field endpoint missing")
	}
	if all.LatencyMs == nil {
		return fmt.Errorf("required field latency_ms missing")
	}
	if all.Ok == nil {
		return fmt.Errorf("required field ok missing")
	}
	if all.OutputTokens == nil {
		return fmt.Errorf("required field output_tokens missing")
	}
	if all.Streamed == nil {
		return fmt.Errorf("required field streamed missing")
	}
	if all.TtftMs == nil {
		return fmt.Errorf("required field ttft_ms missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"endpoint", "error", "http_status", "latency_ms", "model_listed", "ok", "output_tokens", "streamed", "ttft_ms"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Endpoint.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Endpoint = *all.Endpoint
	o.Error = all.Error
	o.HttpStatus = all.HttpStatus
	o.LatencyMs = *all.LatencyMs
	o.ModelListed = all.ModelListed
	o.Ok = *all.Ok
	o.OutputTokens = *all.OutputTokens
	o.Streamed = *all.Streamed
	o.TtftMs = *all.TtftMs

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
