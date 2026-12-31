// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// WidgetLayout The layout for a widget on a `free` or **new dashboard layout** dashboard.
type WidgetLayout struct {
	// The height of the widget.
	Height *float64 `json:"height,omitempty"`
	// Whether the widget should be the first one on the second column in high density or not.
	IsColumnBreak *bool `json:"is_column_break,omitempty"`
	// Optional parent container layout identifier.
	Parent datadog.NullableFloat64 `json:"parent,omitempty"`
	// The width of the widget.
	Width *float64 `json:"width,omitempty"`
	// The position of the widget on the x (horizontal) axis.
	X float64 `json:"x"`
	// The position of the widget on the y (vertical) axis.
	Y float64 `json:"y"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewWidgetLayout instantiates a new WidgetLayout object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewWidgetLayout(x float64, y float64) *WidgetLayout {
	this := WidgetLayout{}
	this.X = x
	this.Y = y
	return &this
}

// NewWidgetLayoutWithDefaults instantiates a new WidgetLayout object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewWidgetLayoutWithDefaults() *WidgetLayout {
	this := WidgetLayout{}
	return &this
}

// GetHeight returns the Height field value if set, zero value otherwise.
func (o *WidgetLayout) GetHeight() float64 {
	if o == nil || o.Height == nil {
		var ret float64
		return ret
	}
	return *o.Height
}

// GetHeightOk returns a tuple with the Height field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WidgetLayout) GetHeightOk() (*float64, bool) {
	if o == nil || o.Height == nil {
		return nil, false
	}
	return o.Height, true
}

// HasHeight returns a boolean if a field has been set.
func (o *WidgetLayout) HasHeight() bool {
	return o != nil && o.Height != nil
}

// SetHeight gets a reference to the given float64 and assigns it to the Height field.
func (o *WidgetLayout) SetHeight(v float64) {
	o.Height = &v
}

// GetIsColumnBreak returns the IsColumnBreak field value if set, zero value otherwise.
func (o *WidgetLayout) GetIsColumnBreak() bool {
	if o == nil || o.IsColumnBreak == nil {
		var ret bool
		return ret
	}
	return *o.IsColumnBreak
}

// GetIsColumnBreakOk returns a tuple with the IsColumnBreak field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WidgetLayout) GetIsColumnBreakOk() (*bool, bool) {
	if o == nil || o.IsColumnBreak == nil {
		return nil, false
	}
	return o.IsColumnBreak, true
}

// HasIsColumnBreak returns a boolean if a field has been set.
func (o *WidgetLayout) HasIsColumnBreak() bool {
	return o != nil && o.IsColumnBreak != nil
}

// SetIsColumnBreak gets a reference to the given bool and assigns it to the IsColumnBreak field.
func (o *WidgetLayout) SetIsColumnBreak(v bool) {
	o.IsColumnBreak = &v
}

// GetParent returns the Parent field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *WidgetLayout) GetParent() float64 {
	if o == nil || o.Parent.Get() == nil {
		var ret float64
		return ret
	}
	return *o.Parent.Get()
}

// GetParentOk returns a tuple with the Parent field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *WidgetLayout) GetParentOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.Parent.Get(), o.Parent.IsSet()
}

// HasParent returns a boolean if a field has been set.
func (o *WidgetLayout) HasParent() bool {
	return o != nil && o.Parent.IsSet()
}

// SetParent gets a reference to the given datadog.NullableFloat64 and assigns it to the Parent field.
func (o *WidgetLayout) SetParent(v float64) {
	o.Parent.Set(&v)
}

// SetParentNil sets the value for Parent to be an explicit nil.
func (o *WidgetLayout) SetParentNil() {
	o.Parent.Set(nil)
}

// UnsetParent ensures that no value is present for Parent, not even an explicit nil.
func (o *WidgetLayout) UnsetParent() {
	o.Parent.Unset()
}

// GetWidth returns the Width field value if set, zero value otherwise.
func (o *WidgetLayout) GetWidth() float64 {
	if o == nil || o.Width == nil {
		var ret float64
		return ret
	}
	return *o.Width
}

// GetWidthOk returns a tuple with the Width field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WidgetLayout) GetWidthOk() (*float64, bool) {
	if o == nil || o.Width == nil {
		return nil, false
	}
	return o.Width, true
}

// HasWidth returns a boolean if a field has been set.
func (o *WidgetLayout) HasWidth() bool {
	return o != nil && o.Width != nil
}

// SetWidth gets a reference to the given float64 and assigns it to the Width field.
func (o *WidgetLayout) SetWidth(v float64) {
	o.Width = &v
}

// GetX returns the X field value.
func (o *WidgetLayout) GetX() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.X
}

// GetXOk returns a tuple with the X field value
// and a boolean to check if the value has been set.
func (o *WidgetLayout) GetXOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.X, true
}

// SetX sets field value.
func (o *WidgetLayout) SetX(v float64) {
	o.X = v
}

// GetY returns the Y field value.
func (o *WidgetLayout) GetY() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.Y
}

// GetYOk returns a tuple with the Y field value
// and a boolean to check if the value has been set.
func (o *WidgetLayout) GetYOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Y, true
}

// SetY sets field value.
func (o *WidgetLayout) SetY(v float64) {
	o.Y = v
}

// MarshalJSON serializes the struct using spec logic.
func (o WidgetLayout) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Height != nil {
		toSerialize["height"] = o.Height
	}
	if o.IsColumnBreak != nil {
		toSerialize["is_column_break"] = o.IsColumnBreak
	}
	if o.Parent.IsSet() {
		toSerialize["parent"] = o.Parent.Get()
	}
	if o.Width != nil {
		toSerialize["width"] = o.Width
	}
	toSerialize["x"] = o.X
	toSerialize["y"] = o.Y
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *WidgetLayout) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Height        *float64                `json:"height,omitempty"`
		IsColumnBreak *bool                   `json:"is_column_break,omitempty"`
		Parent        datadog.NullableFloat64 `json:"parent,omitempty"`
		Width         *float64                `json:"width,omitempty"`
		X             *float64                `json:"x"`
		Y             *float64                `json:"y"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.X == nil {
		return fmt.Errorf("required field x missing")
	}
	if all.Y == nil {
		return fmt.Errorf("required field y missing")
	}
	o.Height = all.Height
	o.IsColumnBreak = all.IsColumnBreak
	o.Parent = all.Parent
	o.Width = all.Width
	o.X = *all.X
	o.Y = *all.Y

	return nil
}
