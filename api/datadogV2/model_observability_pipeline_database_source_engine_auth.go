// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineDatabaseSourceEngineAuth How the source authenticates to Microsoft SQL Server. Required when `type` is `mssql`, and not allowed for other engines.
type ObservabilityPipelineDatabaseSourceEngineAuth struct {
	// Azure credential used to get Microsoft Entra ID tokens. Required when `strategy` is `entra_id`, and not allowed when `strategy` is `sql`. The `azure_credential_kind` field selects the credential type.
	Credential *ObservabilityPipelineDatabaseSourceEngineAuthCredential `json:"credential,omitempty"`
	// The authentication strategy.
	// - `sql`: SQL Server authentication, with `User ID` and `Password` in the connection string.
	// - `entra_id`: Microsoft Entra ID authentication with `credential`. The connection string must not contain `User ID` or `Password`.
	Strategy ObservabilityPipelineDatabaseSourceEngineAuthStrategy `json:"strategy"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewObservabilityPipelineDatabaseSourceEngineAuth instantiates a new ObservabilityPipelineDatabaseSourceEngineAuth object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewObservabilityPipelineDatabaseSourceEngineAuth(strategy ObservabilityPipelineDatabaseSourceEngineAuthStrategy) *ObservabilityPipelineDatabaseSourceEngineAuth {
	this := ObservabilityPipelineDatabaseSourceEngineAuth{}
	this.Strategy = strategy
	return &this
}

// NewObservabilityPipelineDatabaseSourceEngineAuthWithDefaults instantiates a new ObservabilityPipelineDatabaseSourceEngineAuth object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewObservabilityPipelineDatabaseSourceEngineAuthWithDefaults() *ObservabilityPipelineDatabaseSourceEngineAuth {
	this := ObservabilityPipelineDatabaseSourceEngineAuth{}
	return &this
}

// GetCredential returns the Credential field value if set, zero value otherwise.
func (o *ObservabilityPipelineDatabaseSourceEngineAuth) GetCredential() ObservabilityPipelineDatabaseSourceEngineAuthCredential {
	if o == nil || o.Credential == nil {
		var ret ObservabilityPipelineDatabaseSourceEngineAuthCredential
		return ret
	}
	return *o.Credential
}

// GetCredentialOk returns a tuple with the Credential field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSourceEngineAuth) GetCredentialOk() (*ObservabilityPipelineDatabaseSourceEngineAuthCredential, bool) {
	if o == nil || o.Credential == nil {
		return nil, false
	}
	return o.Credential, true
}

// HasCredential returns a boolean if a field has been set.
func (o *ObservabilityPipelineDatabaseSourceEngineAuth) HasCredential() bool {
	return o != nil && o.Credential != nil
}

// SetCredential gets a reference to the given ObservabilityPipelineDatabaseSourceEngineAuthCredential and assigns it to the Credential field.
func (o *ObservabilityPipelineDatabaseSourceEngineAuth) SetCredential(v ObservabilityPipelineDatabaseSourceEngineAuthCredential) {
	o.Credential = &v
}

// GetStrategy returns the Strategy field value.
func (o *ObservabilityPipelineDatabaseSourceEngineAuth) GetStrategy() ObservabilityPipelineDatabaseSourceEngineAuthStrategy {
	if o == nil {
		var ret ObservabilityPipelineDatabaseSourceEngineAuthStrategy
		return ret
	}
	return o.Strategy
}

// GetStrategyOk returns a tuple with the Strategy field value
// and a boolean to check if the value has been set.
func (o *ObservabilityPipelineDatabaseSourceEngineAuth) GetStrategyOk() (*ObservabilityPipelineDatabaseSourceEngineAuthStrategy, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Strategy, true
}

// SetStrategy sets field value.
func (o *ObservabilityPipelineDatabaseSourceEngineAuth) SetStrategy(v ObservabilityPipelineDatabaseSourceEngineAuthStrategy) {
	o.Strategy = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ObservabilityPipelineDatabaseSourceEngineAuth) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Credential != nil {
		toSerialize["credential"] = o.Credential
	}
	toSerialize["strategy"] = o.Strategy

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ObservabilityPipelineDatabaseSourceEngineAuth) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Credential *ObservabilityPipelineDatabaseSourceEngineAuthCredential `json:"credential,omitempty"`
		Strategy   *ObservabilityPipelineDatabaseSourceEngineAuthStrategy   `json:"strategy"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Strategy == nil {
		return fmt.Errorf("required field strategy missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"credential", "strategy"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Credential = all.Credential
	if !all.Strategy.IsValid() {
		hasInvalidField = true
	} else {
		o.Strategy = *all.Strategy
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
