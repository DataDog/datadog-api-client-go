// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ScorecardPolicyScopeEntry The entities of one kind the scope selects.
type ScorecardPolicyScopeEntry struct {
	// The entity kind.
	Kind string `json:"kind"`
	// An entity query that selects the entities of this kind. Use `*:*` for every entity of the kind.
	Query string `json:"query"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewScorecardPolicyScopeEntry instantiates a new ScorecardPolicyScopeEntry object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewScorecardPolicyScopeEntry(kind string, query string) *ScorecardPolicyScopeEntry {
	this := ScorecardPolicyScopeEntry{}
	this.Kind = kind
	this.Query = query
	return &this
}

// NewScorecardPolicyScopeEntryWithDefaults instantiates a new ScorecardPolicyScopeEntry object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewScorecardPolicyScopeEntryWithDefaults() *ScorecardPolicyScopeEntry {
	this := ScorecardPolicyScopeEntry{}
	return &this
}

// GetKind returns the Kind field value.
func (o *ScorecardPolicyScopeEntry) GetKind() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Kind
}

// GetKindOk returns a tuple with the Kind field value
// and a boolean to check if the value has been set.
func (o *ScorecardPolicyScopeEntry) GetKindOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Kind, true
}

// SetKind sets field value.
func (o *ScorecardPolicyScopeEntry) SetKind(v string) {
	o.Kind = v
}

// GetQuery returns the Query field value.
func (o *ScorecardPolicyScopeEntry) GetQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *ScorecardPolicyScopeEntry) GetQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *ScorecardPolicyScopeEntry) SetQuery(v string) {
	o.Query = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ScorecardPolicyScopeEntry) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["kind"] = o.Kind
	toSerialize["query"] = o.Query

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ScorecardPolicyScopeEntry) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Kind  *string `json:"kind"`
		Query *string `json:"query"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Kind == nil {
		return fmt.Errorf("required field kind missing")
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"kind", "query"})
	} else {
		return err
	}
	o.Kind = *all.Kind
	o.Query = *all.Query

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
