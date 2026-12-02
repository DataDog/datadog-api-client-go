// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RUMRetentionFilterRecommendationsWarning A warning about the recommendations or their coverage.
type RUMRetentionFilterRecommendationsWarning struct {
	// A machine-readable warning code.
	Code string `json:"code"`
	// Details explaining the effect on the response.
	Detail string `json:"detail"`
	// A short description of the warning.
	Title string `json:"title"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRUMRetentionFilterRecommendationsWarning instantiates a new RUMRetentionFilterRecommendationsWarning object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRUMRetentionFilterRecommendationsWarning(code string, detail string, title string) *RUMRetentionFilterRecommendationsWarning {
	this := RUMRetentionFilterRecommendationsWarning{}
	this.Code = code
	this.Detail = detail
	this.Title = title
	return &this
}

// NewRUMRetentionFilterRecommendationsWarningWithDefaults instantiates a new RUMRetentionFilterRecommendationsWarning object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRUMRetentionFilterRecommendationsWarningWithDefaults() *RUMRetentionFilterRecommendationsWarning {
	this := RUMRetentionFilterRecommendationsWarning{}
	return &this
}

// GetCode returns the Code field value.
func (o *RUMRetentionFilterRecommendationsWarning) GetCode() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Code
}

// GetCodeOk returns a tuple with the Code field value
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterRecommendationsWarning) GetCodeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Code, true
}

// SetCode sets field value.
func (o *RUMRetentionFilterRecommendationsWarning) SetCode(v string) {
	o.Code = v
}

// GetDetail returns the Detail field value.
func (o *RUMRetentionFilterRecommendationsWarning) GetDetail() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Detail
}

// GetDetailOk returns a tuple with the Detail field value
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterRecommendationsWarning) GetDetailOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Detail, true
}

// SetDetail sets field value.
func (o *RUMRetentionFilterRecommendationsWarning) SetDetail(v string) {
	o.Detail = v
}

// GetTitle returns the Title field value.
func (o *RUMRetentionFilterRecommendationsWarning) GetTitle() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Title
}

// GetTitleOk returns a tuple with the Title field value
// and a boolean to check if the value has been set.
func (o *RUMRetentionFilterRecommendationsWarning) GetTitleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Title, true
}

// SetTitle sets field value.
func (o *RUMRetentionFilterRecommendationsWarning) SetTitle(v string) {
	o.Title = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RUMRetentionFilterRecommendationsWarning) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["code"] = o.Code
	toSerialize["detail"] = o.Detail
	toSerialize["title"] = o.Title

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RUMRetentionFilterRecommendationsWarning) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Code   *string `json:"code"`
		Detail *string `json:"detail"`
		Title  *string `json:"title"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Code == nil {
		return fmt.Errorf("required field code missing")
	}
	if all.Detail == nil {
		return fmt.Errorf("required field detail missing")
	}
	if all.Title == nil {
		return fmt.Errorf("required field title missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"code", "detail", "title"})
	} else {
		return err
	}
	o.Code = *all.Code
	o.Detail = *all.Detail
	o.Title = *all.Title

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
