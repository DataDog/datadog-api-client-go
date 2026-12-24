// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// UserJourneyFunnelRequest User Journey Funnel Request.
type UserJourneyFunnelRequest struct {
	// Segment IDs for comparison bars (one ID = one bar)
	ComparisonSegments []string `json:"comparison_segments,omitempty"`
	// Specifies the duration of the comparison period used to retrieve past data.
	// This defines how far back in time the comparison should look.
	//
	// If the `type` is set to `'custom_timeframe'`, then the `custom_timeframe` field
	// must also be provided to define the specific comparison range.
	ComparisonTime *ChangeDuration `json:"comparison_time,omitempty"`
	// User Journey Funnel Query.
	Query UserJourneyFunnelQuery `json:"query"`
	// Request type discriminator.
	RequestType UserJourneyFunnelRequestRequestType `json:"request_type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewUserJourneyFunnelRequest instantiates a new UserJourneyFunnelRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewUserJourneyFunnelRequest(query UserJourneyFunnelQuery, requestType UserJourneyFunnelRequestRequestType) *UserJourneyFunnelRequest {
	this := UserJourneyFunnelRequest{}
	this.Query = query
	this.RequestType = requestType
	return &this
}

// NewUserJourneyFunnelRequestWithDefaults instantiates a new UserJourneyFunnelRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewUserJourneyFunnelRequestWithDefaults() *UserJourneyFunnelRequest {
	this := UserJourneyFunnelRequest{}
	return &this
}

// GetComparisonSegments returns the ComparisonSegments field value if set, zero value otherwise.
func (o *UserJourneyFunnelRequest) GetComparisonSegments() []string {
	if o == nil || o.ComparisonSegments == nil {
		var ret []string
		return ret
	}
	return o.ComparisonSegments
}

// GetComparisonSegmentsOk returns a tuple with the ComparisonSegments field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UserJourneyFunnelRequest) GetComparisonSegmentsOk() (*[]string, bool) {
	if o == nil || o.ComparisonSegments == nil {
		return nil, false
	}
	return &o.ComparisonSegments, true
}

// HasComparisonSegments returns a boolean if a field has been set.
func (o *UserJourneyFunnelRequest) HasComparisonSegments() bool {
	return o != nil && o.ComparisonSegments != nil
}

// SetComparisonSegments gets a reference to the given []string and assigns it to the ComparisonSegments field.
func (o *UserJourneyFunnelRequest) SetComparisonSegments(v []string) {
	o.ComparisonSegments = v
}

// GetComparisonTime returns the ComparisonTime field value if set, zero value otherwise.
func (o *UserJourneyFunnelRequest) GetComparisonTime() ChangeDuration {
	if o == nil || o.ComparisonTime == nil {
		var ret ChangeDuration
		return ret
	}
	return *o.ComparisonTime
}

// GetComparisonTimeOk returns a tuple with the ComparisonTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UserJourneyFunnelRequest) GetComparisonTimeOk() (*ChangeDuration, bool) {
	if o == nil || o.ComparisonTime == nil {
		return nil, false
	}
	return o.ComparisonTime, true
}

// HasComparisonTime returns a boolean if a field has been set.
func (o *UserJourneyFunnelRequest) HasComparisonTime() bool {
	return o != nil && o.ComparisonTime != nil
}

// SetComparisonTime gets a reference to the given ChangeDuration and assigns it to the ComparisonTime field.
func (o *UserJourneyFunnelRequest) SetComparisonTime(v ChangeDuration) {
	o.ComparisonTime = &v
}

// GetQuery returns the Query field value.
func (o *UserJourneyFunnelRequest) GetQuery() UserJourneyFunnelQuery {
	if o == nil {
		var ret UserJourneyFunnelQuery
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *UserJourneyFunnelRequest) GetQueryOk() (*UserJourneyFunnelQuery, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *UserJourneyFunnelRequest) SetQuery(v UserJourneyFunnelQuery) {
	o.Query = v
}

// GetRequestType returns the RequestType field value.
func (o *UserJourneyFunnelRequest) GetRequestType() UserJourneyFunnelRequestRequestType {
	if o == nil {
		var ret UserJourneyFunnelRequestRequestType
		return ret
	}
	return o.RequestType
}

// GetRequestTypeOk returns a tuple with the RequestType field value
// and a boolean to check if the value has been set.
func (o *UserJourneyFunnelRequest) GetRequestTypeOk() (*UserJourneyFunnelRequestRequestType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RequestType, true
}

// SetRequestType sets field value.
func (o *UserJourneyFunnelRequest) SetRequestType(v UserJourneyFunnelRequestRequestType) {
	o.RequestType = v
}

// MarshalJSON serializes the struct using spec logic.
func (o UserJourneyFunnelRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ComparisonSegments != nil {
		toSerialize["comparison_segments"] = o.ComparisonSegments
	}
	if o.ComparisonTime != nil {
		toSerialize["comparison_time"] = o.ComparisonTime
	}
	toSerialize["query"] = o.Query
	toSerialize["request_type"] = o.RequestType
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *UserJourneyFunnelRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ComparisonSegments []string                             `json:"comparison_segments,omitempty"`
		ComparisonTime     *ChangeDuration                      `json:"comparison_time,omitempty"`
		Query              *UserJourneyFunnelQuery              `json:"query"`
		RequestType        *UserJourneyFunnelRequestRequestType `json:"request_type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if all.RequestType == nil {
		return fmt.Errorf("required field request_type missing")
	}

	hasInvalidField := false
	o.ComparisonSegments = all.ComparisonSegments
	o.ComparisonTime = all.ComparisonTime
	if all.Query.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Query = *all.Query
	if !all.RequestType.IsValid() {
		hasInvalidField = true
	} else {
		o.RequestType = *all.RequestType
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
