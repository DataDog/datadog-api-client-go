// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutMetricGroupV2 Non-decision metric group configured on a holdout.
type ExperimentsHoldoutMetricGroupV2 struct {
	// Metrics in this group.
	Metrics []ExperimentsHoldoutMetricGroupMetricV2 `json:"metrics,omitempty"`
	// Display name of the metric group.
	Name *string `json:"name,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExperimentsHoldoutMetricGroupV2 instantiates a new ExperimentsHoldoutMetricGroupV2 object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsHoldoutMetricGroupV2() *ExperimentsHoldoutMetricGroupV2 {
	this := ExperimentsHoldoutMetricGroupV2{}
	return &this
}

// NewExperimentsHoldoutMetricGroupV2WithDefaults instantiates a new ExperimentsHoldoutMetricGroupV2 object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsHoldoutMetricGroupV2WithDefaults() *ExperimentsHoldoutMetricGroupV2 {
	this := ExperimentsHoldoutMetricGroupV2{}
	return &this
}

// GetMetrics returns the Metrics field value if set, zero value otherwise.
func (o *ExperimentsHoldoutMetricGroupV2) GetMetrics() []ExperimentsHoldoutMetricGroupMetricV2 {
	if o == nil || o.Metrics == nil {
		var ret []ExperimentsHoldoutMetricGroupMetricV2
		return ret
	}
	return o.Metrics
}

// GetMetricsOk returns a tuple with the Metrics field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutMetricGroupV2) GetMetricsOk() (*[]ExperimentsHoldoutMetricGroupMetricV2, bool) {
	if o == nil || o.Metrics == nil {
		return nil, false
	}
	return &o.Metrics, true
}

// HasMetrics returns a boolean if a field has been set.
func (o *ExperimentsHoldoutMetricGroupV2) HasMetrics() bool {
	return o != nil && o.Metrics != nil
}

// SetMetrics gets a reference to the given []ExperimentsHoldoutMetricGroupMetricV2 and assigns it to the Metrics field.
func (o *ExperimentsHoldoutMetricGroupV2) SetMetrics(v []ExperimentsHoldoutMetricGroupMetricV2) {
	o.Metrics = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ExperimentsHoldoutMetricGroupV2) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutMetricGroupV2) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *ExperimentsHoldoutMetricGroupV2) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *ExperimentsHoldoutMetricGroupV2) SetName(v string) {
	o.Name = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsHoldoutMetricGroupV2) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Metrics != nil {
		toSerialize["metrics"] = o.Metrics
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ExperimentsHoldoutMetricGroupV2) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Metrics []ExperimentsHoldoutMetricGroupMetricV2 `json:"metrics,omitempty"`
		Name    *string                                 `json:"name,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"metrics", "name"})
	} else {
		return err
	}
	o.Metrics = all.Metrics
	o.Name = all.Name

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
