// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineDatabaseSourceEngine The database to connect to.
type ObservabilityPipelineDatabaseSourceEngine struct {
	// How the source authenticates to Microsoft SQL Server. Required when `type` is `mssql`, and not allowed for other engines.
	Auth *ObservabilityPipelineDatabaseSourceEngineAuth `json:"auth,omitempty"`
	// Name of the environment variable or secret that holds the database connection string. For `mssql`, use an ADO.NET connection string. Defaults to `SOURCE_DATABASE_CONNECTION_STRING`.
	ConnectionStringKey *string `json:"connection_string_key,omitempty"`
	// The database engine. `mssql` covers Microsoft SQL Server, Azure SQL Database, and Azure SQL Managed Instance, and requires Worker version 2.27 or later.
	Type ObservabilityPipelineDatabaseSourceEngineType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewObservabilityPipelineDatabaseSourceEngine instantiates a new ObservabilityPipelineDatabaseSourceEngine object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewObservabilityPipelineDatabaseSourceEngine(typeVar ObservabilityPipelineDatabaseSourceEngineType) *ObservabilityPipelineDatabaseSourceEngine {
	this := ObservabilityPipelineDatabaseSourceEngine{}
	this.Type = typeVar
	return &this
}

// NewObservabilityPipelineDatabaseSourceEngineWithDefaults instantiates a new ObservabilityPipelineDatabaseSourceEngine object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewObservabilityPipelineDatabaseSourceEngineWithDefaults() *ObservabilityPipelineDatabaseSourceEngine {
	this := ObservabilityPipelineDatabaseSourceEngine{}
	return &this
}

// GetAuth returns the Auth field value if set, zero value otherwise.
func (o *ObservabilityPipelineDatabaseSourceEngine) GetAuth() ObservabilityPipelineDatabaseSourceEngineAuth {
	if o == nil || o.Auth == nil {
		var ret ObservabilityPipelineDatabaseSourceEngineAuth
		return ret
	}
	return *o.Auth
}

// GetAuthOk returns a tuple with the Auth field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSourceEngine) GetAuthOk() (*ObservabilityPipelineDatabaseSourceEngineAuth, bool) {
	if o == nil || o.Auth == nil {
		return nil, false
	}
	return o.Auth, true
}

// HasAuth returns a boolean if a field has been set.
func (o *ObservabilityPipelineDatabaseSourceEngine) HasAuth() bool {
	return o != nil && o.Auth != nil
}

// SetAuth gets a reference to the given ObservabilityPipelineDatabaseSourceEngineAuth and assigns it to the Auth field.
func (o *ObservabilityPipelineDatabaseSourceEngine) SetAuth(v ObservabilityPipelineDatabaseSourceEngineAuth) {
	o.Auth = &v
}

// GetConnectionStringKey returns the ConnectionStringKey field value if set, zero value otherwise.
func (o *ObservabilityPipelineDatabaseSourceEngine) GetConnectionStringKey() string {
	if o == nil || o.ConnectionStringKey == nil {
		var ret string
		return ret
	}
	return *o.ConnectionStringKey
}

// GetConnectionStringKeyOk returns a tuple with the ConnectionStringKey field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSourceEngine) GetConnectionStringKeyOk() (*string, bool) {
	if o == nil || o.ConnectionStringKey == nil {
		return nil, false
	}
	return o.ConnectionStringKey, true
}

// HasConnectionStringKey returns a boolean if a field has been set.
func (o *ObservabilityPipelineDatabaseSourceEngine) HasConnectionStringKey() bool {
	return o != nil && o.ConnectionStringKey != nil
}

// SetConnectionStringKey gets a reference to the given string and assigns it to the ConnectionStringKey field.
func (o *ObservabilityPipelineDatabaseSourceEngine) SetConnectionStringKey(v string) {
	o.ConnectionStringKey = &v
}

// GetType returns the Type field value.
func (o *ObservabilityPipelineDatabaseSourceEngine) GetType() ObservabilityPipelineDatabaseSourceEngineType {
	if o == nil {
		var ret ObservabilityPipelineDatabaseSourceEngineType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSourceEngine) GetTypeOk() (*ObservabilityPipelineDatabaseSourceEngineType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ObservabilityPipelineDatabaseSourceEngine) SetType(v ObservabilityPipelineDatabaseSourceEngineType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ObservabilityPipelineDatabaseSourceEngine) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Auth != nil {
		toSerialize["auth"] = o.Auth
	}
	if o.ConnectionStringKey != nil {
		toSerialize["connection_string_key"] = o.ConnectionStringKey
	}
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ObservabilityPipelineDatabaseSourceEngine) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Auth                *ObservabilityPipelineDatabaseSourceEngineAuth `json:"auth,omitempty"`
		ConnectionStringKey *string                                        `json:"connection_string_key,omitempty"`
		Type                *ObservabilityPipelineDatabaseSourceEngineType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"auth", "connection_string_key", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Auth != nil && all.Auth.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Auth = all.Auth
	o.ConnectionStringKey = all.ConnectionStringKey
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
