// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LogsPatternsQueryMeta Metadata about the query execution.
type LogsPatternsQueryMeta struct {
	// Time spent running the query, in milliseconds.
	Elapsed *int64 `json:"elapsed,omitempty"`
	// Warnings raised while running the query.
	Warnings []LogsWarning `json:"warnings,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLogsPatternsQueryMeta instantiates a new LogsPatternsQueryMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLogsPatternsQueryMeta() *LogsPatternsQueryMeta {
	this := LogsPatternsQueryMeta{}
	return &this
}

// NewLogsPatternsQueryMetaWithDefaults instantiates a new LogsPatternsQueryMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLogsPatternsQueryMetaWithDefaults() *LogsPatternsQueryMeta {
	this := LogsPatternsQueryMeta{}
	return &this
}

// GetElapsed returns the Elapsed field value if set, zero value otherwise.
func (o *LogsPatternsQueryMeta) GetElapsed() int64 {
	if o == nil || o.Elapsed == nil {
		var ret int64
		return ret
	}
	return *o.Elapsed
}

// GetElapsedOk returns a tuple with the Elapsed field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryMeta) GetElapsedOk() (*int64, bool) {
	if o == nil || o.Elapsed == nil {
		return nil, false
	}
	return o.Elapsed, true
}

// HasElapsed returns a boolean if a field has been set.
func (o *LogsPatternsQueryMeta) HasElapsed() bool {
	return o != nil && o.Elapsed != nil
}

// SetElapsed gets a reference to the given int64 and assigns it to the Elapsed field.
func (o *LogsPatternsQueryMeta) SetElapsed(v int64) {
	o.Elapsed = &v
}

// GetWarnings returns the Warnings field value if set, zero value otherwise.
func (o *LogsPatternsQueryMeta) GetWarnings() []LogsWarning {
	if o == nil || o.Warnings == nil {
		var ret []LogsWarning
		return ret
	}
	return o.Warnings
}

// GetWarningsOk returns a tuple with the Warnings field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LogsPatternsQueryMeta) GetWarningsOk() (*[]LogsWarning, bool) {
	if o == nil || o.Warnings == nil {
		return nil, false
	}
	return &o.Warnings, true
}

// HasWarnings returns a boolean if a field has been set.
func (o *LogsPatternsQueryMeta) HasWarnings() bool {
	return o != nil && o.Warnings != nil
}

// SetWarnings gets a reference to the given []LogsWarning and assigns it to the Warnings field.
func (o *LogsPatternsQueryMeta) SetWarnings(v []LogsWarning) {
	o.Warnings = v
}

// MarshalJSON serializes the struct using spec logic.
func (o LogsPatternsQueryMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Elapsed != nil {
		toSerialize["elapsed"] = o.Elapsed
	}
	if o.Warnings != nil {
		toSerialize["warnings"] = o.Warnings
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LogsPatternsQueryMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Elapsed  *int64        `json:"elapsed,omitempty"`
		Warnings []LogsWarning `json:"warnings,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"elapsed", "warnings"})
	} else {
		return err
	}
	o.Elapsed = all.Elapsed
	o.Warnings = all.Warnings

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
