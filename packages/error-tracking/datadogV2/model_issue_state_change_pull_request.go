// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangePullRequest The pull request event that changed the state.
type IssueStateChangePullRequest struct {
	// What happened to the pull request.
	Event IssueStateChangePullRequestEvent `json:"event"`
	// Pull request identifier.
	Id string `json:"id"`
	// URL of the pull request.
	Url string `json:"url"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueStateChangePullRequest instantiates a new IssueStateChangePullRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueStateChangePullRequest(event IssueStateChangePullRequestEvent, id string, url string) *IssueStateChangePullRequest {
	this := IssueStateChangePullRequest{}
	this.Event = event
	this.Id = id
	this.Url = url
	return &this
}

// NewIssueStateChangePullRequestWithDefaults instantiates a new IssueStateChangePullRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueStateChangePullRequestWithDefaults() *IssueStateChangePullRequest {
	this := IssueStateChangePullRequest{}
	return &this
}

// GetEvent returns the Event field value.
func (o *IssueStateChangePullRequest) GetEvent() IssueStateChangePullRequestEvent {
	if o == nil {
		var ret IssueStateChangePullRequestEvent
		return ret
	}
	return o.Event
}

// GetEventOk returns a tuple with the Event field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangePullRequest) GetEventOk() (*IssueStateChangePullRequestEvent, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Event, true
}

// SetEvent sets field value.
func (o *IssueStateChangePullRequest) SetEvent(v IssueStateChangePullRequestEvent) {
	o.Event = v
}

// GetId returns the Id field value.
func (o *IssueStateChangePullRequest) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangePullRequest) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *IssueStateChangePullRequest) SetId(v string) {
	o.Id = v
}

// GetUrl returns the Url field value.
func (o *IssueStateChangePullRequest) GetUrl() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Url
}

// GetUrlOk returns a tuple with the Url field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangePullRequest) GetUrlOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Url, true
}

// SetUrl sets field value.
func (o *IssueStateChangePullRequest) SetUrl(v string) {
	o.Url = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueStateChangePullRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["event"] = o.Event
	toSerialize["id"] = o.Id
	toSerialize["url"] = o.Url

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueStateChangePullRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Event *IssueStateChangePullRequestEvent `json:"event"`
		Id    *string                           `json:"id"`
		Url   *string                           `json:"url"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Event == nil {
		return fmt.Errorf("required field event missing")
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Url == nil {
		return fmt.Errorf("required field url missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"event", "id", "url"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Event.IsValid() {
		hasInvalidField = true
	} else {
		o.Event = *all.Event
	}
	o.Id = *all.Id
	o.Url = *all.Url

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
