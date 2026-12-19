// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineDatabaseSource The `database` source runs SQL queries against a MySQL or Microsoft SQL Server database on a schedule and emits each result row as a log event.
// Queries run in parallel over a connection pool shared by the whole source.
//
// **Supported pipeline types:** logs
type ObservabilityPipelineDatabaseSource struct {
	// The database to connect to.
	Engine ObservabilityPipelineDatabaseSourceEngine `json:"engine"`
	// The unique identifier for this component. Used in other parts of the pipeline to reference this component (for example, as the `input` to downstream components).
	Id string `json:"id"`
	// Size of the connection pool shared by all queries. Defaults to the number of queries, up to 50. Requires Worker version 2.27 or later.
	MaxConnections *int64 `json:"max_connections,omitempty"`
	// The queries to run. Query names must be unique within the source. More than one query requires Worker version 2.27 or later.
	Queries []ObservabilityPipelineDatabaseSourceQuery `json:"queries"`
	// The source type. Always `database`.
	Type ObservabilityPipelineDatabaseSourceType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewObservabilityPipelineDatabaseSource instantiates a new ObservabilityPipelineDatabaseSource object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewObservabilityPipelineDatabaseSource(engine ObservabilityPipelineDatabaseSourceEngine, id string, queries []ObservabilityPipelineDatabaseSourceQuery, typeVar ObservabilityPipelineDatabaseSourceType) *ObservabilityPipelineDatabaseSource {
	this := ObservabilityPipelineDatabaseSource{}
	this.Engine = engine
	this.Id = id
	this.Queries = queries
	this.Type = typeVar
	return &this
}

// NewObservabilityPipelineDatabaseSourceWithDefaults instantiates a new ObservabilityPipelineDatabaseSource object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewObservabilityPipelineDatabaseSourceWithDefaults() *ObservabilityPipelineDatabaseSource {
	this := ObservabilityPipelineDatabaseSource{}
	var typeVar ObservabilityPipelineDatabaseSourceType = OBSERVABILITYPIPELINEDATABASESOURCETYPE_DATABASE
	this.Type = typeVar
	return &this
}

// GetEngine returns the Engine field value.
func (o *ObservabilityPipelineDatabaseSource) GetEngine() ObservabilityPipelineDatabaseSourceEngine {
	if o == nil {
		var ret ObservabilityPipelineDatabaseSourceEngine
		return ret
	}
	return o.Engine
}

// GetEngineOk returns a tuple with the Engine field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSource) GetEngineOk() (*ObservabilityPipelineDatabaseSourceEngine, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Engine, true
}

// SetEngine sets field value.
func (o *ObservabilityPipelineDatabaseSource) SetEngine(v ObservabilityPipelineDatabaseSourceEngine) {
	o.Engine = v
}

// GetId returns the Id field value.
func (o *ObservabilityPipelineDatabaseSource) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSource) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *ObservabilityPipelineDatabaseSource) SetId(v string) {
	o.Id = v
}

// GetMaxConnections returns the MaxConnections field value if set, zero value otherwise.
func (o *ObservabilityPipelineDatabaseSource) GetMaxConnections() int64 {
	if o == nil || o.MaxConnections == nil {
		var ret int64
		return ret
	}
	return *o.MaxConnections
}

// GetMaxConnectionsOk returns a tuple with the MaxConnections field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSource) GetMaxConnectionsOk() (*int64, bool) {
	if o == nil || o.MaxConnections == nil {
		return nil, false
	}
	return o.MaxConnections, true
}

// HasMaxConnections returns a boolean if a field has been set.
func (o *ObservabilityPipelineDatabaseSource) HasMaxConnections() bool {
	return o != nil && o.MaxConnections != nil
}

// SetMaxConnections gets a reference to the given int64 and assigns it to the MaxConnections field.
func (o *ObservabilityPipelineDatabaseSource) SetMaxConnections(v int64) {
	o.MaxConnections = &v
}

// GetQueries returns the Queries field value.
func (o *ObservabilityPipelineDatabaseSource) GetQueries() []ObservabilityPipelineDatabaseSourceQuery {
	if o == nil {
		var ret []ObservabilityPipelineDatabaseSourceQuery
		return ret
	}
	return o.Queries
}

// GetQueriesOk returns a tuple with the Queries field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSource) GetQueriesOk() (*[]ObservabilityPipelineDatabaseSourceQuery, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Queries, true
}

// SetQueries sets field value.
func (o *ObservabilityPipelineDatabaseSource) SetQueries(v []ObservabilityPipelineDatabaseSourceQuery) {
	o.Queries = v
}

// GetType returns the Type field value.
func (o *ObservabilityPipelineDatabaseSource) GetType() ObservabilityPipelineDatabaseSourceType {
	if o == nil {
		var ret ObservabilityPipelineDatabaseSourceType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSource) GetTypeOk() (*ObservabilityPipelineDatabaseSourceType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ObservabilityPipelineDatabaseSource) SetType(v ObservabilityPipelineDatabaseSourceType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ObservabilityPipelineDatabaseSource) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["engine"] = o.Engine
	toSerialize["id"] = o.Id
	if o.MaxConnections != nil {
		toSerialize["max_connections"] = o.MaxConnections
	}
	toSerialize["queries"] = o.Queries
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ObservabilityPipelineDatabaseSource) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Engine         *ObservabilityPipelineDatabaseSourceEngine  `json:"engine"`
		Id             *string                                     `json:"id"`
		MaxConnections *int64                                      `json:"max_connections,omitempty"`
		Queries        *[]ObservabilityPipelineDatabaseSourceQuery `json:"queries"`
		Type           *ObservabilityPipelineDatabaseSourceType    `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Engine == nil {
		return fmt.Errorf("required field engine missing")
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Queries == nil {
		return fmt.Errorf("required field queries missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"engine", "id", "max_connections", "queries", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Engine.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Engine = *all.Engine
	o.Id = *all.Id
	o.MaxConnections = all.MaxConnections
	o.Queries = *all.Queries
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
