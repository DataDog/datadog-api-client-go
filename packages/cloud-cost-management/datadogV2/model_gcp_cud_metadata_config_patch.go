// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// GCPCudMetadataConfigPatch The BigQuery table that holds the Google Cloud committed use discount (CUD) metadata export. Send `project_id`, `dataset_id`, and `table_id` to set the export, or an empty object to turn it off.
type GCPCudMetadataConfigPatch struct {
	// The BigQuery dataset ID of the CUD metadata export.
	DatasetId *string `json:"dataset_id,omitempty"`
	// The Google Cloud project ID of the CUD metadata export.
	ProjectId *string `json:"project_id,omitempty"`
	// The BigQuery table ID of the CUD metadata export. Google names this table, so it is always `cud_subscriptions_export`.
	TableId *string `json:"table_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGCPCudMetadataConfigPatch instantiates a new GCPCudMetadataConfigPatch object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGCPCudMetadataConfigPatch() *GCPCudMetadataConfigPatch {
	this := GCPCudMetadataConfigPatch{}
	return &this
}

// NewGCPCudMetadataConfigPatchWithDefaults instantiates a new GCPCudMetadataConfigPatch object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGCPCudMetadataConfigPatchWithDefaults() *GCPCudMetadataConfigPatch {
	this := GCPCudMetadataConfigPatch{}
	return &this
}

// GetDatasetId returns the DatasetId field value if set, zero value otherwise.
func (o *GCPCudMetadataConfigPatch) GetDatasetId() string {
	if o == nil || o.DatasetId == nil {
		var ret string
		return ret
	}
	return *o.DatasetId
}

// GetDatasetIdOk returns a tuple with the DatasetId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GCPCudMetadataConfigPatch) GetDatasetIdOk() (*string, bool) {
	if o == nil || o.DatasetId == nil {
		return nil, false
	}
	return o.DatasetId, true
}

// HasDatasetId returns a boolean if a field has been set.
func (o *GCPCudMetadataConfigPatch) HasDatasetId() bool {
	return o != nil && o.DatasetId != nil
}

// SetDatasetId gets a reference to the given string and assigns it to the DatasetId field.
func (o *GCPCudMetadataConfigPatch) SetDatasetId(v string) {
	o.DatasetId = &v
}

// GetProjectId returns the ProjectId field value if set, zero value otherwise.
func (o *GCPCudMetadataConfigPatch) GetProjectId() string {
	if o == nil || o.ProjectId == nil {
		var ret string
		return ret
	}
	return *o.ProjectId
}

// GetProjectIdOk returns a tuple with the ProjectId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GCPCudMetadataConfigPatch) GetProjectIdOk() (*string, bool) {
	if o == nil || o.ProjectId == nil {
		return nil, false
	}
	return o.ProjectId, true
}

// HasProjectId returns a boolean if a field has been set.
func (o *GCPCudMetadataConfigPatch) HasProjectId() bool {
	return o != nil && o.ProjectId != nil
}

// SetProjectId gets a reference to the given string and assigns it to the ProjectId field.
func (o *GCPCudMetadataConfigPatch) SetProjectId(v string) {
	o.ProjectId = &v
}

// GetTableId returns the TableId field value if set, zero value otherwise.
func (o *GCPCudMetadataConfigPatch) GetTableId() string {
	if o == nil || o.TableId == nil {
		var ret string
		return ret
	}
	return *o.TableId
}

// GetTableIdOk returns a tuple with the TableId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GCPCudMetadataConfigPatch) GetTableIdOk() (*string, bool) {
	if o == nil || o.TableId == nil {
		return nil, false
	}
	return o.TableId, true
}

// HasTableId returns a boolean if a field has been set.
func (o *GCPCudMetadataConfigPatch) HasTableId() bool {
	return o != nil && o.TableId != nil
}

// SetTableId gets a reference to the given string and assigns it to the TableId field.
func (o *GCPCudMetadataConfigPatch) SetTableId(v string) {
	o.TableId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GCPCudMetadataConfigPatch) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.DatasetId != nil {
		toSerialize["dataset_id"] = o.DatasetId
	}
	if o.ProjectId != nil {
		toSerialize["project_id"] = o.ProjectId
	}
	if o.TableId != nil {
		toSerialize["table_id"] = o.TableId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GCPCudMetadataConfigPatch) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DatasetId *string `json:"dataset_id,omitempty"`
		ProjectId *string `json:"project_id,omitempty"`
		TableId   *string `json:"table_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"dataset_id", "project_id", "table_id"})
	} else {
		return err
	}
	o.DatasetId = all.DatasetId
	o.ProjectId = all.ProjectId
	o.TableId = all.TableId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
