// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// StandardDashboardBackendWidget Standard dashboard widget wrapper containing a widget definition, ID, and layout.
type StandardDashboardBackendWidget struct {
	// Definition of a dashboard widget.
	Definition DashboardBackendWidgetDefinition `json:"definition"`
	// ID of the widget.
	Id *float64 `json:"id,omitempty"`
	// The layout for a widget on a `free` or **new dashboard layout** dashboard.
	Layout *WidgetLayout `json:"layout,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewStandardDashboardBackendWidget instantiates a new StandardDashboardBackendWidget object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewStandardDashboardBackendWidget(definition DashboardBackendWidgetDefinition) *StandardDashboardBackendWidget {
	this := StandardDashboardBackendWidget{}
	this.Definition = definition
	return &this
}

// NewStandardDashboardBackendWidgetWithDefaults instantiates a new StandardDashboardBackendWidget object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewStandardDashboardBackendWidgetWithDefaults() *StandardDashboardBackendWidget {
	this := StandardDashboardBackendWidget{}
	return &this
}

// GetDefinition returns the Definition field value.
func (o *StandardDashboardBackendWidget) GetDefinition() DashboardBackendWidgetDefinition {
	if o == nil {
		var ret DashboardBackendWidgetDefinition
		return ret
	}
	return o.Definition
}

// GetDefinitionOk returns a tuple with the Definition field value
// and a boolean to check if the value has been set.
func (o *StandardDashboardBackendWidget) GetDefinitionOk() (*DashboardBackendWidgetDefinition, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Definition, true
}

// SetDefinition sets field value.
func (o *StandardDashboardBackendWidget) SetDefinition(v DashboardBackendWidgetDefinition) {
	o.Definition = v
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *StandardDashboardBackendWidget) GetId() float64 {
	if o == nil || o.Id == nil {
		var ret float64
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StandardDashboardBackendWidget) GetIdOk() (*float64, bool) {
	if o == nil || o.Id == nil {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *StandardDashboardBackendWidget) HasId() bool {
	return o != nil && o.Id != nil
}

// SetId gets a reference to the given float64 and assigns it to the Id field.
func (o *StandardDashboardBackendWidget) SetId(v float64) {
	o.Id = &v
}

// GetLayout returns the Layout field value if set, zero value otherwise.
func (o *StandardDashboardBackendWidget) GetLayout() WidgetLayout {
	if o == nil || o.Layout == nil {
		var ret WidgetLayout
		return ret
	}
	return *o.Layout
}

// GetLayoutOk returns a tuple with the Layout field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StandardDashboardBackendWidget) GetLayoutOk() (*WidgetLayout, bool) {
	if o == nil || o.Layout == nil {
		return nil, false
	}
	return o.Layout, true
}

// HasLayout returns a boolean if a field has been set.
func (o *StandardDashboardBackendWidget) HasLayout() bool {
	return o != nil && o.Layout != nil
}

// SetLayout gets a reference to the given WidgetLayout and assigns it to the Layout field.
func (o *StandardDashboardBackendWidget) SetLayout(v WidgetLayout) {
	o.Layout = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o StandardDashboardBackendWidget) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["definition"] = o.Definition
	if o.Id != nil {
		toSerialize["id"] = o.Id
	}
	if o.Layout != nil {
		toSerialize["layout"] = o.Layout
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *StandardDashboardBackendWidget) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Definition *DashboardBackendWidgetDefinition `json:"definition"`
		Id         *float64                          `json:"id,omitempty"`
		Layout     *WidgetLayout                     `json:"layout,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Definition == nil {
		return fmt.Errorf("required field definition missing")
	}

	hasInvalidField := false
	o.Definition = *all.Definition
	o.Id = all.Id
	if all.Layout != nil && all.Layout.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Layout = all.Layout

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
