// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineDatadogMetricsDestination The `datadog_metrics` destination forwards metrics to Datadog.
//
// **Supported pipeline types:** metrics
type ObservabilityPipelineDatadogMetricsDestination struct {
	// Configuration for buffer settings on destination components.
	Buffer *ObservabilityPipelineBufferOptions `json:"buffer,omitempty"`
	// The unique identifier for this component.
	Id string `json:"id"`
	// A list of component IDs whose output is used as the input for this component.
	Inputs []string `json:"inputs"`
	// A list of routing rules that forward matching metrics to Datadog organizations
	// using dedicated API keys. Each metric is sent to every route whose `include` query
	// it matches. When one or more routes are configured, metrics that match no route are
	// dropped and are not sent to the Worker's own organization.
	// Requires Observability Pipelines Worker 2.27.0 or later.
	Routes []ObservabilityPipelineDatadogMetricsDestinationRoute `json:"routes,omitempty"`
	// The destination type. The value should always be `datadog_metrics`.
	Type ObservabilityPipelineDatadogMetricsDestinationType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewObservabilityPipelineDatadogMetricsDestination instantiates a new ObservabilityPipelineDatadogMetricsDestination object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewObservabilityPipelineDatadogMetricsDestination(id string, inputs []string, typeVar ObservabilityPipelineDatadogMetricsDestinationType) *ObservabilityPipelineDatadogMetricsDestination {
	this := ObservabilityPipelineDatadogMetricsDestination{}
	this.Id = id
	this.Inputs = inputs
	this.Type = typeVar
	return &this
}

// NewObservabilityPipelineDatadogMetricsDestinationWithDefaults instantiates a new ObservabilityPipelineDatadogMetricsDestination object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewObservabilityPipelineDatadogMetricsDestinationWithDefaults() *ObservabilityPipelineDatadogMetricsDestination {
	this := ObservabilityPipelineDatadogMetricsDestination{}
	var typeVar ObservabilityPipelineDatadogMetricsDestinationType = OBSERVABILITYPIPELINEDATADOGMETRICSDESTINATIONTYPE_DATADOG_METRICS
	this.Type = typeVar
	return &this
}

// GetBuffer returns the Buffer field value if set, zero value otherwise.
func (o *ObservabilityPipelineDatadogMetricsDestination) GetBuffer() ObservabilityPipelineBufferOptions {
	if o == nil || o.Buffer == nil {
		var ret ObservabilityPipelineBufferOptions
		return ret
	}
	return *o.Buffer
}

// GetBufferOk returns a tuple with the Buffer field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatadogMetricsDestination) GetBufferOk() (*ObservabilityPipelineBufferOptions, bool) {
	if o == nil || o.Buffer == nil {
		return nil, false
	}
	return o.Buffer, true
}

// HasBuffer returns a boolean if a field has been set.
func (o *ObservabilityPipelineDatadogMetricsDestination) HasBuffer() bool {
	return o != nil && o.Buffer != nil
}

// SetBuffer gets a reference to the given ObservabilityPipelineBufferOptions and assigns it to the Buffer field.
func (o *ObservabilityPipelineDatadogMetricsDestination) SetBuffer(v ObservabilityPipelineBufferOptions) {
	o.Buffer = &v
}

// GetId returns the Id field value.
func (o *ObservabilityPipelineDatadogMetricsDestination) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatadogMetricsDestination) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *ObservabilityPipelineDatadogMetricsDestination) SetId(v string) {
	o.Id = v
}

// GetInputs returns the Inputs field value.
func (o *ObservabilityPipelineDatadogMetricsDestination) GetInputs() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Inputs
}

// GetInputsOk returns a tuple with the Inputs field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatadogMetricsDestination) GetInputsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Inputs, true
}

// SetInputs sets field value.
func (o *ObservabilityPipelineDatadogMetricsDestination) SetInputs(v []string) {
	o.Inputs = v
}

// GetRoutes returns the Routes field value if set, zero value otherwise.
func (o *ObservabilityPipelineDatadogMetricsDestination) GetRoutes() []ObservabilityPipelineDatadogMetricsDestinationRoute {
	if o == nil || o.Routes == nil {
		var ret []ObservabilityPipelineDatadogMetricsDestinationRoute
		return ret
	}
	return o.Routes
}

// GetRoutesOk returns a tuple with the Routes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatadogMetricsDestination) GetRoutesOk() (*[]ObservabilityPipelineDatadogMetricsDestinationRoute, bool) {
	if o == nil || o.Routes == nil {
		return nil, false
	}
	return &o.Routes, true
}

// HasRoutes returns a boolean if a field has been set.
func (o *ObservabilityPipelineDatadogMetricsDestination) HasRoutes() bool {
	return o != nil && o.Routes != nil
}

// SetRoutes gets a reference to the given []ObservabilityPipelineDatadogMetricsDestinationRoute and assigns it to the Routes field.
func (o *ObservabilityPipelineDatadogMetricsDestination) SetRoutes(v []ObservabilityPipelineDatadogMetricsDestinationRoute) {
	o.Routes = v
}

// GetType returns the Type field value.
func (o *ObservabilityPipelineDatadogMetricsDestination) GetType() ObservabilityPipelineDatadogMetricsDestinationType {
	if o == nil {
		var ret ObservabilityPipelineDatadogMetricsDestinationType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatadogMetricsDestination) GetTypeOk() (*ObservabilityPipelineDatadogMetricsDestinationType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ObservabilityPipelineDatadogMetricsDestination) SetType(v ObservabilityPipelineDatadogMetricsDestinationType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ObservabilityPipelineDatadogMetricsDestination) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Buffer != nil {
		toSerialize["buffer"] = o.Buffer
	}
	toSerialize["id"] = o.Id
	toSerialize["inputs"] = o.Inputs
	if o.Routes != nil {
		toSerialize["routes"] = o.Routes
	}
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ObservabilityPipelineDatadogMetricsDestination) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Buffer *ObservabilityPipelineBufferOptions                   `json:"buffer,omitempty"`
		Id     *string                                               `json:"id"`
		Inputs *[]string                                             `json:"inputs"`
		Routes []ObservabilityPipelineDatadogMetricsDestinationRoute `json:"routes,omitempty"`
		Type   *ObservabilityPipelineDatadogMetricsDestinationType   `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Inputs == nil {
		return fmt.Errorf("required field inputs missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"buffer", "id", "inputs", "routes", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Buffer = all.Buffer
	o.Id = *all.Id
	o.Inputs = *all.Inputs
	o.Routes = all.Routes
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
