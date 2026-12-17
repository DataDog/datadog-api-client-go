// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineDatadogMetricsDestinationRoute Defines how the `datadog_metrics` destination routes matching metrics to a Datadog
// organization using a specific API key.
type ObservabilityPipelineDatadogMetricsDestinationRoute struct {
	// Name of the environment variable or secret that stores the Datadog API key used by this route.
	ApiKeyKey string `json:"api_key_key"`
	// A Datadog metrics search query on metric name and tags that determines which
	// metrics are forwarded using this route. Query the `name` and `tags` fields, for
	// example `name:checkout.*` or `tags:(env\:prod)`. A bare tag query such as `env:prod`
	// matches no metrics. This destination can also receive metrics from a Generate
	// Metrics processor in `logs` and `traces` pipelines. The query uses metrics search
	// syntax there too, even in a `logs` pipeline that uses the legacy search syntax.
	Include string `json:"include"`
	// A human-readable name for this route.
	Name *string `json:"name,omitempty"`
	// Unique identifier for this route. It must be unique across the pipeline,
	// including other component IDs and route IDs.
	RouteId string `json:"route_id"`
	// Datadog site key where matching metrics are sent, for example `us1` or `eu`
	// (case-insensitive). See [Datadog Sites](https://docs.datadoghq.com/getting_started/site/).
	Site string `json:"site"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewObservabilityPipelineDatadogMetricsDestinationRoute instantiates a new ObservabilityPipelineDatadogMetricsDestinationRoute object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewObservabilityPipelineDatadogMetricsDestinationRoute(apiKeyKey string, include string, routeId string, site string) *ObservabilityPipelineDatadogMetricsDestinationRoute {
	this := ObservabilityPipelineDatadogMetricsDestinationRoute{}
	this.ApiKeyKey = apiKeyKey
	this.Include = include
	this.RouteId = routeId
	this.Site = site
	return &this
}

// NewObservabilityPipelineDatadogMetricsDestinationRouteWithDefaults instantiates a new ObservabilityPipelineDatadogMetricsDestinationRoute object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewObservabilityPipelineDatadogMetricsDestinationRouteWithDefaults() *ObservabilityPipelineDatadogMetricsDestinationRoute {
	this := ObservabilityPipelineDatadogMetricsDestinationRoute{}
	return &this
}

// GetApiKeyKey returns the ApiKeyKey field value.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) GetApiKeyKey() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ApiKeyKey
}

// GetApiKeyKeyOk returns a tuple with the ApiKeyKey field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) GetApiKeyKeyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ApiKeyKey, true
}

// SetApiKeyKey sets field value.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) SetApiKeyKey(v string) {
	o.ApiKeyKey = v
}

// GetInclude returns the Include field value.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) GetInclude() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Include
}

// GetIncludeOk returns a tuple with the Include field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) GetIncludeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Include, true
}

// SetInclude sets field value.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) SetInclude(v string) {
	o.Include = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) SetName(v string) {
	o.Name = &v
}

// GetRouteId returns the RouteId field value.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) GetRouteId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RouteId
}

// GetRouteIdOk returns a tuple with the RouteId field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) GetRouteIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RouteId, true
}

// SetRouteId sets field value.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) SetRouteId(v string) {
	o.RouteId = v
}

// GetSite returns the Site field value.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) GetSite() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Site
}

// GetSiteOk returns a tuple with the Site field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) GetSiteOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Site, true
}

// SetSite sets field value.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) SetSite(v string) {
	o.Site = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ObservabilityPipelineDatadogMetricsDestinationRoute) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["api_key_key"] = o.ApiKeyKey
	toSerialize["include"] = o.Include
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	toSerialize["route_id"] = o.RouteId
	toSerialize["site"] = o.Site

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ObservabilityPipelineDatadogMetricsDestinationRoute) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ApiKeyKey *string `json:"api_key_key"`
		Include   *string `json:"include"`
		Name      *string `json:"name,omitempty"`
		RouteId   *string `json:"route_id"`
		Site      *string `json:"site"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ApiKeyKey == nil {
		return fmt.Errorf("required field api_key_key missing")
	}
	if all.Include == nil {
		return fmt.Errorf("required field include missing")
	}
	if all.RouteId == nil {
		return fmt.Errorf("required field route_id missing")
	}
	if all.Site == nil {
		return fmt.Errorf("required field site missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"api_key_key", "include", "name", "route_id", "site"})
	} else {
		return err
	}
	o.ApiKeyKey = *all.ApiKeyKey
	o.Include = *all.Include
	o.Name = all.Name
	o.RouteId = *all.RouteId
	o.Site = *all.Site

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
