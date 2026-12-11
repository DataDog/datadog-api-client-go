// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ClusterAutoscalingRecommendationAttributes The recommended and current capacity for one node pool.
type ClusterAutoscalingRecommendationAttributes struct {
	// The instance type allocations in the recommendation.
	Allocations []ClusterAutoscalingRecommendationAllocation `json:"allocations"`
	// The cloud provider of the cluster.
	CloudProvider string `json:"cloud_provider"`
	// The Kubernetes cluster ID.
	ClusterId string `json:"cluster_id"`
	// The Kubernetes cluster name.
	ClusterName string `json:"cluster_name"`
	// Cost, utilization, and capacity values for a node pool configuration.
	Current ClusterAutoscalingRecommendationResources `json:"current"`
	// The recommended node pool name.
	Nodepool string `json:"nodepool"`
	// A Karpenter `karpenter.sh/v1` NodePool manifest encoded as JSON. The top-level `metadata` of the NodePool includes the recommendation version.
	NodepoolSpec string `json:"nodepool_spec"`
	// The parent node pool name, when this recommendation was derived from another node pool.
	ParentNodepool *string `json:"parent_nodepool,omitempty"`
	// Cost, utilization, and capacity values for a node pool configuration.
	Recommended ClusterAutoscalingRecommendationResources `json:"recommended"`
	// The cloud region of the cluster.
	Region string `json:"region"`
	// The cloud availability zones used by the node pool.
	Zones []string `json:"zones"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewClusterAutoscalingRecommendationAttributes instantiates a new ClusterAutoscalingRecommendationAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewClusterAutoscalingRecommendationAttributes(allocations []ClusterAutoscalingRecommendationAllocation, cloudProvider string, clusterId string, clusterName string, current ClusterAutoscalingRecommendationResources, nodepool string, nodepoolSpec string, recommended ClusterAutoscalingRecommendationResources, region string, zones []string) *ClusterAutoscalingRecommendationAttributes {
	this := ClusterAutoscalingRecommendationAttributes{}
	this.Allocations = allocations
	this.CloudProvider = cloudProvider
	this.ClusterId = clusterId
	this.ClusterName = clusterName
	this.Current = current
	this.Nodepool = nodepool
	this.NodepoolSpec = nodepoolSpec
	this.Recommended = recommended
	this.Region = region
	this.Zones = zones
	return &this
}

// NewClusterAutoscalingRecommendationAttributesWithDefaults instantiates a new ClusterAutoscalingRecommendationAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewClusterAutoscalingRecommendationAttributesWithDefaults() *ClusterAutoscalingRecommendationAttributes {
	this := ClusterAutoscalingRecommendationAttributes{}
	return &this
}

// GetAllocations returns the Allocations field value.
func (o *ClusterAutoscalingRecommendationAttributes) GetAllocations() []ClusterAutoscalingRecommendationAllocation {
	if o == nil {
		var ret []ClusterAutoscalingRecommendationAllocation
		return ret
	}
	return o.Allocations
}

// GetAllocationsOk returns a tuple with the Allocations field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAttributes) GetAllocationsOk() (*[]ClusterAutoscalingRecommendationAllocation, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Allocations, true
}

// SetAllocations sets field value.
func (o *ClusterAutoscalingRecommendationAttributes) SetAllocations(v []ClusterAutoscalingRecommendationAllocation) {
	o.Allocations = v
}

// GetCloudProvider returns the CloudProvider field value.
func (o *ClusterAutoscalingRecommendationAttributes) GetCloudProvider() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CloudProvider
}

// GetCloudProviderOk returns a tuple with the CloudProvider field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAttributes) GetCloudProviderOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CloudProvider, true
}

// SetCloudProvider sets field value.
func (o *ClusterAutoscalingRecommendationAttributes) SetCloudProvider(v string) {
	o.CloudProvider = v
}

// GetClusterId returns the ClusterId field value.
func (o *ClusterAutoscalingRecommendationAttributes) GetClusterId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ClusterId
}

// GetClusterIdOk returns a tuple with the ClusterId field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAttributes) GetClusterIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClusterId, true
}

// SetClusterId sets field value.
func (o *ClusterAutoscalingRecommendationAttributes) SetClusterId(v string) {
	o.ClusterId = v
}

// GetClusterName returns the ClusterName field value.
func (o *ClusterAutoscalingRecommendationAttributes) GetClusterName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ClusterName
}

// GetClusterNameOk returns a tuple with the ClusterName field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAttributes) GetClusterNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ClusterName, true
}

// SetClusterName sets field value.
func (o *ClusterAutoscalingRecommendationAttributes) SetClusterName(v string) {
	o.ClusterName = v
}

// GetCurrent returns the Current field value.
func (o *ClusterAutoscalingRecommendationAttributes) GetCurrent() ClusterAutoscalingRecommendationResources {
	if o == nil {
		var ret ClusterAutoscalingRecommendationResources
		return ret
	}
	return o.Current
}

// GetCurrentOk returns a tuple with the Current field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAttributes) GetCurrentOk() (*ClusterAutoscalingRecommendationResources, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Current, true
}

// SetCurrent sets field value.
func (o *ClusterAutoscalingRecommendationAttributes) SetCurrent(v ClusterAutoscalingRecommendationResources) {
	o.Current = v
}

// GetNodepool returns the Nodepool field value.
func (o *ClusterAutoscalingRecommendationAttributes) GetNodepool() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Nodepool
}

// GetNodepoolOk returns a tuple with the Nodepool field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAttributes) GetNodepoolOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Nodepool, true
}

// SetNodepool sets field value.
func (o *ClusterAutoscalingRecommendationAttributes) SetNodepool(v string) {
	o.Nodepool = v
}

// GetNodepoolSpec returns the NodepoolSpec field value.
func (o *ClusterAutoscalingRecommendationAttributes) GetNodepoolSpec() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.NodepoolSpec
}

// GetNodepoolSpecOk returns a tuple with the NodepoolSpec field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAttributes) GetNodepoolSpecOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.NodepoolSpec, true
}

// SetNodepoolSpec sets field value.
func (o *ClusterAutoscalingRecommendationAttributes) SetNodepoolSpec(v string) {
	o.NodepoolSpec = v
}

// GetParentNodepool returns the ParentNodepool field value if set, zero value otherwise.
func (o *ClusterAutoscalingRecommendationAttributes) GetParentNodepool() string {
	if o == nil || o.ParentNodepool == nil {
		var ret string
		return ret
	}
	return *o.ParentNodepool
}

// GetParentNodepoolOk returns a tuple with the ParentNodepool field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAttributes) GetParentNodepoolOk() (*string, bool) {
	if o == nil || o.ParentNodepool == nil {
		return nil, false
	}
	return o.ParentNodepool, true
}

// HasParentNodepool returns a boolean if a field has been set.
func (o *ClusterAutoscalingRecommendationAttributes) HasParentNodepool() bool {
	return o != nil && o.ParentNodepool != nil
}

// SetParentNodepool gets a reference to the given string and assigns it to the ParentNodepool field.
func (o *ClusterAutoscalingRecommendationAttributes) SetParentNodepool(v string) {
	o.ParentNodepool = &v
}

// GetRecommended returns the Recommended field value.
func (o *ClusterAutoscalingRecommendationAttributes) GetRecommended() ClusterAutoscalingRecommendationResources {
	if o == nil {
		var ret ClusterAutoscalingRecommendationResources
		return ret
	}
	return o.Recommended
}

// GetRecommendedOk returns a tuple with the Recommended field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAttributes) GetRecommendedOk() (*ClusterAutoscalingRecommendationResources, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Recommended, true
}

// SetRecommended sets field value.
func (o *ClusterAutoscalingRecommendationAttributes) SetRecommended(v ClusterAutoscalingRecommendationResources) {
	o.Recommended = v
}

// GetRegion returns the Region field value.
func (o *ClusterAutoscalingRecommendationAttributes) GetRegion() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Region
}

// GetRegionOk returns a tuple with the Region field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAttributes) GetRegionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Region, true
}

// SetRegion sets field value.
func (o *ClusterAutoscalingRecommendationAttributes) SetRegion(v string) {
	o.Region = v
}

// GetZones returns the Zones field value.
func (o *ClusterAutoscalingRecommendationAttributes) GetZones() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Zones
}

// GetZonesOk returns a tuple with the Zones field value
// and a boolean to check if the value has been set.
func (o *ClusterAutoscalingRecommendationAttributes) GetZonesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Zones, true
}

// SetZones sets field value.
func (o *ClusterAutoscalingRecommendationAttributes) SetZones(v []string) {
	o.Zones = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ClusterAutoscalingRecommendationAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["allocations"] = o.Allocations
	toSerialize["cloud_provider"] = o.CloudProvider
	toSerialize["cluster_id"] = o.ClusterId
	toSerialize["cluster_name"] = o.ClusterName
	toSerialize["current"] = o.Current
	toSerialize["nodepool"] = o.Nodepool
	toSerialize["nodepool_spec"] = o.NodepoolSpec
	if o.ParentNodepool != nil {
		toSerialize["parent_nodepool"] = o.ParentNodepool
	}
	toSerialize["recommended"] = o.Recommended
	toSerialize["region"] = o.Region
	toSerialize["zones"] = o.Zones

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ClusterAutoscalingRecommendationAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Allocations    *[]ClusterAutoscalingRecommendationAllocation `json:"allocations"`
		CloudProvider  *string                                       `json:"cloud_provider"`
		ClusterId      *string                                       `json:"cluster_id"`
		ClusterName    *string                                       `json:"cluster_name"`
		Current        *ClusterAutoscalingRecommendationResources    `json:"current"`
		Nodepool       *string                                       `json:"nodepool"`
		NodepoolSpec   *string                                       `json:"nodepool_spec"`
		ParentNodepool *string                                       `json:"parent_nodepool,omitempty"`
		Recommended    *ClusterAutoscalingRecommendationResources    `json:"recommended"`
		Region         *string                                       `json:"region"`
		Zones          *[]string                                     `json:"zones"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Allocations == nil {
		return fmt.Errorf("required field allocations missing")
	}
	if all.CloudProvider == nil {
		return fmt.Errorf("required field cloud_provider missing")
	}
	if all.ClusterId == nil {
		return fmt.Errorf("required field cluster_id missing")
	}
	if all.ClusterName == nil {
		return fmt.Errorf("required field cluster_name missing")
	}
	if all.Current == nil {
		return fmt.Errorf("required field current missing")
	}
	if all.Nodepool == nil {
		return fmt.Errorf("required field nodepool missing")
	}
	if all.NodepoolSpec == nil {
		return fmt.Errorf("required field nodepool_spec missing")
	}
	if all.Recommended == nil {
		return fmt.Errorf("required field recommended missing")
	}
	if all.Region == nil {
		return fmt.Errorf("required field region missing")
	}
	if all.Zones == nil {
		return fmt.Errorf("required field zones missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"allocations", "cloud_provider", "cluster_id", "cluster_name", "current", "nodepool", "nodepool_spec", "parent_nodepool", "recommended", "region", "zones"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Allocations = *all.Allocations
	o.CloudProvider = *all.CloudProvider
	o.ClusterId = *all.ClusterId
	o.ClusterName = *all.ClusterName
	if all.Current.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Current = *all.Current
	o.Nodepool = *all.Nodepool
	o.NodepoolSpec = *all.NodepoolSpec
	o.ParentNodepool = all.ParentNodepool
	if all.Recommended.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Recommended = *all.Recommended
	o.Region = *all.Region
	o.Zones = *all.Zones

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
