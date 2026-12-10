// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkConfigGroup The deployment's workers of one role. A field is omitted when no source reported it.
type GpuBenchmarkConfigGroup struct {
	// KV cache block size, in tokens.
	BlockSize *int32 `json:"block_size,omitempty"`
	// Data parallel size.
	DataParallel *int32 `json:"data_parallel,omitempty"`
	// Expert parallel size.
	ExpertParallel *int32 `json:"expert_parallel,omitempty"`
	// Share of GPU memory the engine may use, from 0 to 1.
	GpuMemoryUtilization *float64 `json:"gpu_memory_utilization,omitempty"`
	// GPU model.
	GpuModel *string `json:"gpu_model,omitempty"`
	// GPUs per replica.
	GpusPerReplica *int32 `json:"gpus_per_replica,omitempty"`
	// Container image of the engine.
	Image *string `json:"image,omitempty"`
	// Cloud instance type.
	InstanceType *string `json:"instance_type,omitempty"`
	// Data type of the KV cache.
	KvCacheDtype *string `json:"kv_cache_dtype,omitempty"`
	// KV cache capacity, in tokens.
	KvCacheSizeTokens *int64 `json:"kv_cache_size_tokens,omitempty"`
	// KV cache offloading.
	KvOffloading *string `json:"kv_offloading,omitempty"`
	// Maximum number of tokens per batch.
	MaxBatchedTokens *int32 `json:"max_batched_tokens,omitempty"`
	// Maximum model context length, in tokens.
	MaxModelLen *int32 `json:"max_model_len,omitempty"`
	// Maximum number of sequences per batch.
	MaxNumSeqs *int32 `json:"max_num_seqs,omitempty"`
	// Pipeline parallel size.
	PipelineParallel *int32 `json:"pipeline_parallel,omitempty"`
	// Whether prefix caching is on.
	PrefixCaching *bool `json:"prefix_caching,omitempty"`
	// Quantization of the weights.
	Quantization *string `json:"quantization,omitempty"`
	// Number of replicas.
	Replicas *int32 `json:"replicas,omitempty"`
	// Role of a group of workers of the deployment.
	Role GpuBenchmarkConfigGroupRole `json:"role"`
	// Other settings of the engine.
	Settings []GpuBenchmarkConfigSetting `json:"settings"`
	// Speculative decoding method.
	SpeculativeDecoding *string `json:"speculative_decoding,omitempty"`
	// Tensor parallel size.
	TensorParallel *int32 `json:"tensor_parallel,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGpuBenchmarkConfigGroup instantiates a new GpuBenchmarkConfigGroup object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGpuBenchmarkConfigGroup(role GpuBenchmarkConfigGroupRole, settings []GpuBenchmarkConfigSetting) *GpuBenchmarkConfigGroup {
	this := GpuBenchmarkConfigGroup{}
	this.Role = role
	this.Settings = settings
	return &this
}

// NewGpuBenchmarkConfigGroupWithDefaults instantiates a new GpuBenchmarkConfigGroup object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGpuBenchmarkConfigGroupWithDefaults() *GpuBenchmarkConfigGroup {
	this := GpuBenchmarkConfigGroup{}
	return &this
}

// GetBlockSize returns the BlockSize field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetBlockSize() int32 {
	if o == nil || o.BlockSize == nil {
		var ret int32
		return ret
	}
	return *o.BlockSize
}

// GetBlockSizeOk returns a tuple with the BlockSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetBlockSizeOk() (*int32, bool) {
	if o == nil || o.BlockSize == nil {
		return nil, false
	}
	return o.BlockSize, true
}

// HasBlockSize returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasBlockSize() bool {
	return o != nil && o.BlockSize != nil
}

// SetBlockSize gets a reference to the given int32 and assigns it to the BlockSize field.
func (o *GpuBenchmarkConfigGroup) SetBlockSize(v int32) {
	o.BlockSize = &v
}

// GetDataParallel returns the DataParallel field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetDataParallel() int32 {
	if o == nil || o.DataParallel == nil {
		var ret int32
		return ret
	}
	return *o.DataParallel
}

// GetDataParallelOk returns a tuple with the DataParallel field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetDataParallelOk() (*int32, bool) {
	if o == nil || o.DataParallel == nil {
		return nil, false
	}
	return o.DataParallel, true
}

// HasDataParallel returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasDataParallel() bool {
	return o != nil && o.DataParallel != nil
}

// SetDataParallel gets a reference to the given int32 and assigns it to the DataParallel field.
func (o *GpuBenchmarkConfigGroup) SetDataParallel(v int32) {
	o.DataParallel = &v
}

// GetExpertParallel returns the ExpertParallel field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetExpertParallel() int32 {
	if o == nil || o.ExpertParallel == nil {
		var ret int32
		return ret
	}
	return *o.ExpertParallel
}

// GetExpertParallelOk returns a tuple with the ExpertParallel field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetExpertParallelOk() (*int32, bool) {
	if o == nil || o.ExpertParallel == nil {
		return nil, false
	}
	return o.ExpertParallel, true
}

// HasExpertParallel returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasExpertParallel() bool {
	return o != nil && o.ExpertParallel != nil
}

// SetExpertParallel gets a reference to the given int32 and assigns it to the ExpertParallel field.
func (o *GpuBenchmarkConfigGroup) SetExpertParallel(v int32) {
	o.ExpertParallel = &v
}

// GetGpuMemoryUtilization returns the GpuMemoryUtilization field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetGpuMemoryUtilization() float64 {
	if o == nil || o.GpuMemoryUtilization == nil {
		var ret float64
		return ret
	}
	return *o.GpuMemoryUtilization
}

// GetGpuMemoryUtilizationOk returns a tuple with the GpuMemoryUtilization field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetGpuMemoryUtilizationOk() (*float64, bool) {
	if o == nil || o.GpuMemoryUtilization == nil {
		return nil, false
	}
	return o.GpuMemoryUtilization, true
}

// HasGpuMemoryUtilization returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasGpuMemoryUtilization() bool {
	return o != nil && o.GpuMemoryUtilization != nil
}

// SetGpuMemoryUtilization gets a reference to the given float64 and assigns it to the GpuMemoryUtilization field.
func (o *GpuBenchmarkConfigGroup) SetGpuMemoryUtilization(v float64) {
	o.GpuMemoryUtilization = &v
}

// GetGpuModel returns the GpuModel field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetGpuModel() string {
	if o == nil || o.GpuModel == nil {
		var ret string
		return ret
	}
	return *o.GpuModel
}

// GetGpuModelOk returns a tuple with the GpuModel field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetGpuModelOk() (*string, bool) {
	if o == nil || o.GpuModel == nil {
		return nil, false
	}
	return o.GpuModel, true
}

// HasGpuModel returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasGpuModel() bool {
	return o != nil && o.GpuModel != nil
}

// SetGpuModel gets a reference to the given string and assigns it to the GpuModel field.
func (o *GpuBenchmarkConfigGroup) SetGpuModel(v string) {
	o.GpuModel = &v
}

// GetGpusPerReplica returns the GpusPerReplica field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetGpusPerReplica() int32 {
	if o == nil || o.GpusPerReplica == nil {
		var ret int32
		return ret
	}
	return *o.GpusPerReplica
}

// GetGpusPerReplicaOk returns a tuple with the GpusPerReplica field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetGpusPerReplicaOk() (*int32, bool) {
	if o == nil || o.GpusPerReplica == nil {
		return nil, false
	}
	return o.GpusPerReplica, true
}

// HasGpusPerReplica returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasGpusPerReplica() bool {
	return o != nil && o.GpusPerReplica != nil
}

// SetGpusPerReplica gets a reference to the given int32 and assigns it to the GpusPerReplica field.
func (o *GpuBenchmarkConfigGroup) SetGpusPerReplica(v int32) {
	o.GpusPerReplica = &v
}

// GetImage returns the Image field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetImage() string {
	if o == nil || o.Image == nil {
		var ret string
		return ret
	}
	return *o.Image
}

// GetImageOk returns a tuple with the Image field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetImageOk() (*string, bool) {
	if o == nil || o.Image == nil {
		return nil, false
	}
	return o.Image, true
}

// HasImage returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasImage() bool {
	return o != nil && o.Image != nil
}

// SetImage gets a reference to the given string and assigns it to the Image field.
func (o *GpuBenchmarkConfigGroup) SetImage(v string) {
	o.Image = &v
}

// GetInstanceType returns the InstanceType field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetInstanceType() string {
	if o == nil || o.InstanceType == nil {
		var ret string
		return ret
	}
	return *o.InstanceType
}

// GetInstanceTypeOk returns a tuple with the InstanceType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetInstanceTypeOk() (*string, bool) {
	if o == nil || o.InstanceType == nil {
		return nil, false
	}
	return o.InstanceType, true
}

// HasInstanceType returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasInstanceType() bool {
	return o != nil && o.InstanceType != nil
}

// SetInstanceType gets a reference to the given string and assigns it to the InstanceType field.
func (o *GpuBenchmarkConfigGroup) SetInstanceType(v string) {
	o.InstanceType = &v
}

// GetKvCacheDtype returns the KvCacheDtype field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetKvCacheDtype() string {
	if o == nil || o.KvCacheDtype == nil {
		var ret string
		return ret
	}
	return *o.KvCacheDtype
}

// GetKvCacheDtypeOk returns a tuple with the KvCacheDtype field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetKvCacheDtypeOk() (*string, bool) {
	if o == nil || o.KvCacheDtype == nil {
		return nil, false
	}
	return o.KvCacheDtype, true
}

// HasKvCacheDtype returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasKvCacheDtype() bool {
	return o != nil && o.KvCacheDtype != nil
}

// SetKvCacheDtype gets a reference to the given string and assigns it to the KvCacheDtype field.
func (o *GpuBenchmarkConfigGroup) SetKvCacheDtype(v string) {
	o.KvCacheDtype = &v
}

// GetKvCacheSizeTokens returns the KvCacheSizeTokens field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetKvCacheSizeTokens() int64 {
	if o == nil || o.KvCacheSizeTokens == nil {
		var ret int64
		return ret
	}
	return *o.KvCacheSizeTokens
}

// GetKvCacheSizeTokensOk returns a tuple with the KvCacheSizeTokens field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetKvCacheSizeTokensOk() (*int64, bool) {
	if o == nil || o.KvCacheSizeTokens == nil {
		return nil, false
	}
	return o.KvCacheSizeTokens, true
}

// HasKvCacheSizeTokens returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasKvCacheSizeTokens() bool {
	return o != nil && o.KvCacheSizeTokens != nil
}

// SetKvCacheSizeTokens gets a reference to the given int64 and assigns it to the KvCacheSizeTokens field.
func (o *GpuBenchmarkConfigGroup) SetKvCacheSizeTokens(v int64) {
	o.KvCacheSizeTokens = &v
}

// GetKvOffloading returns the KvOffloading field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetKvOffloading() string {
	if o == nil || o.KvOffloading == nil {
		var ret string
		return ret
	}
	return *o.KvOffloading
}

// GetKvOffloadingOk returns a tuple with the KvOffloading field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetKvOffloadingOk() (*string, bool) {
	if o == nil || o.KvOffloading == nil {
		return nil, false
	}
	return o.KvOffloading, true
}

// HasKvOffloading returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasKvOffloading() bool {
	return o != nil && o.KvOffloading != nil
}

// SetKvOffloading gets a reference to the given string and assigns it to the KvOffloading field.
func (o *GpuBenchmarkConfigGroup) SetKvOffloading(v string) {
	o.KvOffloading = &v
}

// GetMaxBatchedTokens returns the MaxBatchedTokens field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetMaxBatchedTokens() int32 {
	if o == nil || o.MaxBatchedTokens == nil {
		var ret int32
		return ret
	}
	return *o.MaxBatchedTokens
}

// GetMaxBatchedTokensOk returns a tuple with the MaxBatchedTokens field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetMaxBatchedTokensOk() (*int32, bool) {
	if o == nil || o.MaxBatchedTokens == nil {
		return nil, false
	}
	return o.MaxBatchedTokens, true
}

// HasMaxBatchedTokens returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasMaxBatchedTokens() bool {
	return o != nil && o.MaxBatchedTokens != nil
}

// SetMaxBatchedTokens gets a reference to the given int32 and assigns it to the MaxBatchedTokens field.
func (o *GpuBenchmarkConfigGroup) SetMaxBatchedTokens(v int32) {
	o.MaxBatchedTokens = &v
}

// GetMaxModelLen returns the MaxModelLen field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetMaxModelLen() int32 {
	if o == nil || o.MaxModelLen == nil {
		var ret int32
		return ret
	}
	return *o.MaxModelLen
}

// GetMaxModelLenOk returns a tuple with the MaxModelLen field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetMaxModelLenOk() (*int32, bool) {
	if o == nil || o.MaxModelLen == nil {
		return nil, false
	}
	return o.MaxModelLen, true
}

// HasMaxModelLen returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasMaxModelLen() bool {
	return o != nil && o.MaxModelLen != nil
}

// SetMaxModelLen gets a reference to the given int32 and assigns it to the MaxModelLen field.
func (o *GpuBenchmarkConfigGroup) SetMaxModelLen(v int32) {
	o.MaxModelLen = &v
}

// GetMaxNumSeqs returns the MaxNumSeqs field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetMaxNumSeqs() int32 {
	if o == nil || o.MaxNumSeqs == nil {
		var ret int32
		return ret
	}
	return *o.MaxNumSeqs
}

// GetMaxNumSeqsOk returns a tuple with the MaxNumSeqs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetMaxNumSeqsOk() (*int32, bool) {
	if o == nil || o.MaxNumSeqs == nil {
		return nil, false
	}
	return o.MaxNumSeqs, true
}

// HasMaxNumSeqs returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasMaxNumSeqs() bool {
	return o != nil && o.MaxNumSeqs != nil
}

// SetMaxNumSeqs gets a reference to the given int32 and assigns it to the MaxNumSeqs field.
func (o *GpuBenchmarkConfigGroup) SetMaxNumSeqs(v int32) {
	o.MaxNumSeqs = &v
}

// GetPipelineParallel returns the PipelineParallel field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetPipelineParallel() int32 {
	if o == nil || o.PipelineParallel == nil {
		var ret int32
		return ret
	}
	return *o.PipelineParallel
}

// GetPipelineParallelOk returns a tuple with the PipelineParallel field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetPipelineParallelOk() (*int32, bool) {
	if o == nil || o.PipelineParallel == nil {
		return nil, false
	}
	return o.PipelineParallel, true
}

// HasPipelineParallel returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasPipelineParallel() bool {
	return o != nil && o.PipelineParallel != nil
}

// SetPipelineParallel gets a reference to the given int32 and assigns it to the PipelineParallel field.
func (o *GpuBenchmarkConfigGroup) SetPipelineParallel(v int32) {
	o.PipelineParallel = &v
}

// GetPrefixCaching returns the PrefixCaching field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetPrefixCaching() bool {
	if o == nil || o.PrefixCaching == nil {
		var ret bool
		return ret
	}
	return *o.PrefixCaching
}

// GetPrefixCachingOk returns a tuple with the PrefixCaching field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetPrefixCachingOk() (*bool, bool) {
	if o == nil || o.PrefixCaching == nil {
		return nil, false
	}
	return o.PrefixCaching, true
}

// HasPrefixCaching returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasPrefixCaching() bool {
	return o != nil && o.PrefixCaching != nil
}

// SetPrefixCaching gets a reference to the given bool and assigns it to the PrefixCaching field.
func (o *GpuBenchmarkConfigGroup) SetPrefixCaching(v bool) {
	o.PrefixCaching = &v
}

// GetQuantization returns the Quantization field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetQuantization() string {
	if o == nil || o.Quantization == nil {
		var ret string
		return ret
	}
	return *o.Quantization
}

// GetQuantizationOk returns a tuple with the Quantization field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetQuantizationOk() (*string, bool) {
	if o == nil || o.Quantization == nil {
		return nil, false
	}
	return o.Quantization, true
}

// HasQuantization returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasQuantization() bool {
	return o != nil && o.Quantization != nil
}

// SetQuantization gets a reference to the given string and assigns it to the Quantization field.
func (o *GpuBenchmarkConfigGroup) SetQuantization(v string) {
	o.Quantization = &v
}

// GetReplicas returns the Replicas field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetReplicas() int32 {
	if o == nil || o.Replicas == nil {
		var ret int32
		return ret
	}
	return *o.Replicas
}

// GetReplicasOk returns a tuple with the Replicas field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetReplicasOk() (*int32, bool) {
	if o == nil || o.Replicas == nil {
		return nil, false
	}
	return o.Replicas, true
}

// HasReplicas returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasReplicas() bool {
	return o != nil && o.Replicas != nil
}

// SetReplicas gets a reference to the given int32 and assigns it to the Replicas field.
func (o *GpuBenchmarkConfigGroup) SetReplicas(v int32) {
	o.Replicas = &v
}

// GetRole returns the Role field value.
func (o *GpuBenchmarkConfigGroup) GetRole() GpuBenchmarkConfigGroupRole {
	if o == nil {
		var ret GpuBenchmarkConfigGroupRole
		return ret
	}
	return o.Role
}

// GetRoleOk returns a tuple with the Role field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetRoleOk() (*GpuBenchmarkConfigGroupRole, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Role, true
}

// SetRole sets field value.
func (o *GpuBenchmarkConfigGroup) SetRole(v GpuBenchmarkConfigGroupRole) {
	o.Role = v
}

// GetSettings returns the Settings field value.
func (o *GpuBenchmarkConfigGroup) GetSettings() []GpuBenchmarkConfigSetting {
	if o == nil {
		var ret []GpuBenchmarkConfigSetting
		return ret
	}
	return o.Settings
}

// GetSettingsOk returns a tuple with the Settings field value
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetSettingsOk() (*[]GpuBenchmarkConfigSetting, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Settings, true
}

// SetSettings sets field value.
func (o *GpuBenchmarkConfigGroup) SetSettings(v []GpuBenchmarkConfigSetting) {
	o.Settings = v
}

// GetSpeculativeDecoding returns the SpeculativeDecoding field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetSpeculativeDecoding() string {
	if o == nil || o.SpeculativeDecoding == nil {
		var ret string
		return ret
	}
	return *o.SpeculativeDecoding
}

// GetSpeculativeDecodingOk returns a tuple with the SpeculativeDecoding field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetSpeculativeDecodingOk() (*string, bool) {
	if o == nil || o.SpeculativeDecoding == nil {
		return nil, false
	}
	return o.SpeculativeDecoding, true
}

// HasSpeculativeDecoding returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasSpeculativeDecoding() bool {
	return o != nil && o.SpeculativeDecoding != nil
}

// SetSpeculativeDecoding gets a reference to the given string and assigns it to the SpeculativeDecoding field.
func (o *GpuBenchmarkConfigGroup) SetSpeculativeDecoding(v string) {
	o.SpeculativeDecoding = &v
}

// GetTensorParallel returns the TensorParallel field value if set, zero value otherwise.
func (o *GpuBenchmarkConfigGroup) GetTensorParallel() int32 {
	if o == nil || o.TensorParallel == nil {
		var ret int32
		return ret
	}
	return *o.TensorParallel
}

// GetTensorParallelOk returns a tuple with the TensorParallel field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GpuBenchmarkConfigGroup) GetTensorParallelOk() (*int32, bool) {
	if o == nil || o.TensorParallel == nil {
		return nil, false
	}
	return o.TensorParallel, true
}

// HasTensorParallel returns a boolean if a field has been set.
func (o *GpuBenchmarkConfigGroup) HasTensorParallel() bool {
	return o != nil && o.TensorParallel != nil
}

// SetTensorParallel gets a reference to the given int32 and assigns it to the TensorParallel field.
func (o *GpuBenchmarkConfigGroup) SetTensorParallel(v int32) {
	o.TensorParallel = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o GpuBenchmarkConfigGroup) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.BlockSize != nil {
		toSerialize["block_size"] = o.BlockSize
	}
	if o.DataParallel != nil {
		toSerialize["data_parallel"] = o.DataParallel
	}
	if o.ExpertParallel != nil {
		toSerialize["expert_parallel"] = o.ExpertParallel
	}
	if o.GpuMemoryUtilization != nil {
		toSerialize["gpu_memory_utilization"] = o.GpuMemoryUtilization
	}
	if o.GpuModel != nil {
		toSerialize["gpu_model"] = o.GpuModel
	}
	if o.GpusPerReplica != nil {
		toSerialize["gpus_per_replica"] = o.GpusPerReplica
	}
	if o.Image != nil {
		toSerialize["image"] = o.Image
	}
	if o.InstanceType != nil {
		toSerialize["instance_type"] = o.InstanceType
	}
	if o.KvCacheDtype != nil {
		toSerialize["kv_cache_dtype"] = o.KvCacheDtype
	}
	if o.KvCacheSizeTokens != nil {
		toSerialize["kv_cache_size_tokens"] = o.KvCacheSizeTokens
	}
	if o.KvOffloading != nil {
		toSerialize["kv_offloading"] = o.KvOffloading
	}
	if o.MaxBatchedTokens != nil {
		toSerialize["max_batched_tokens"] = o.MaxBatchedTokens
	}
	if o.MaxModelLen != nil {
		toSerialize["max_model_len"] = o.MaxModelLen
	}
	if o.MaxNumSeqs != nil {
		toSerialize["max_num_seqs"] = o.MaxNumSeqs
	}
	if o.PipelineParallel != nil {
		toSerialize["pipeline_parallel"] = o.PipelineParallel
	}
	if o.PrefixCaching != nil {
		toSerialize["prefix_caching"] = o.PrefixCaching
	}
	if o.Quantization != nil {
		toSerialize["quantization"] = o.Quantization
	}
	if o.Replicas != nil {
		toSerialize["replicas"] = o.Replicas
	}
	toSerialize["role"] = o.Role
	toSerialize["settings"] = o.Settings
	if o.SpeculativeDecoding != nil {
		toSerialize["speculative_decoding"] = o.SpeculativeDecoding
	}
	if o.TensorParallel != nil {
		toSerialize["tensor_parallel"] = o.TensorParallel
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GpuBenchmarkConfigGroup) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		BlockSize            *int32                       `json:"block_size,omitempty"`
		DataParallel         *int32                       `json:"data_parallel,omitempty"`
		ExpertParallel       *int32                       `json:"expert_parallel,omitempty"`
		GpuMemoryUtilization *float64                     `json:"gpu_memory_utilization,omitempty"`
		GpuModel             *string                      `json:"gpu_model,omitempty"`
		GpusPerReplica       *int32                       `json:"gpus_per_replica,omitempty"`
		Image                *string                      `json:"image,omitempty"`
		InstanceType         *string                      `json:"instance_type,omitempty"`
		KvCacheDtype         *string                      `json:"kv_cache_dtype,omitempty"`
		KvCacheSizeTokens    *int64                       `json:"kv_cache_size_tokens,omitempty"`
		KvOffloading         *string                      `json:"kv_offloading,omitempty"`
		MaxBatchedTokens     *int32                       `json:"max_batched_tokens,omitempty"`
		MaxModelLen          *int32                       `json:"max_model_len,omitempty"`
		MaxNumSeqs           *int32                       `json:"max_num_seqs,omitempty"`
		PipelineParallel     *int32                       `json:"pipeline_parallel,omitempty"`
		PrefixCaching        *bool                        `json:"prefix_caching,omitempty"`
		Quantization         *string                      `json:"quantization,omitempty"`
		Replicas             *int32                       `json:"replicas,omitempty"`
		Role                 *GpuBenchmarkConfigGroupRole `json:"role"`
		Settings             *[]GpuBenchmarkConfigSetting `json:"settings"`
		SpeculativeDecoding  *string                      `json:"speculative_decoding,omitempty"`
		TensorParallel       *int32                       `json:"tensor_parallel,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Role == nil {
		return fmt.Errorf("required field role missing")
	}
	if all.Settings == nil {
		return fmt.Errorf("required field settings missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"block_size", "data_parallel", "expert_parallel", "gpu_memory_utilization", "gpu_model", "gpus_per_replica", "image", "instance_type", "kv_cache_dtype", "kv_cache_size_tokens", "kv_offloading", "max_batched_tokens", "max_model_len", "max_num_seqs", "pipeline_parallel", "prefix_caching", "quantization", "replicas", "role", "settings", "speculative_decoding", "tensor_parallel"})
	} else {
		return err
	}

	hasInvalidField := false
	o.BlockSize = all.BlockSize
	o.DataParallel = all.DataParallel
	o.ExpertParallel = all.ExpertParallel
	o.GpuMemoryUtilization = all.GpuMemoryUtilization
	o.GpuModel = all.GpuModel
	o.GpusPerReplica = all.GpusPerReplica
	o.Image = all.Image
	o.InstanceType = all.InstanceType
	o.KvCacheDtype = all.KvCacheDtype
	o.KvCacheSizeTokens = all.KvCacheSizeTokens
	o.KvOffloading = all.KvOffloading
	o.MaxBatchedTokens = all.MaxBatchedTokens
	o.MaxModelLen = all.MaxModelLen
	o.MaxNumSeqs = all.MaxNumSeqs
	o.PipelineParallel = all.PipelineParallel
	o.PrefixCaching = all.PrefixCaching
	o.Quantization = all.Quantization
	o.Replicas = all.Replicas
	if !all.Role.IsValid() {
		hasInvalidField = true
	} else {
		o.Role = *all.Role
	}
	o.Settings = *all.Settings
	o.SpeculativeDecoding = all.SpeculativeDecoding
	o.TensorParallel = all.TensorParallel

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
