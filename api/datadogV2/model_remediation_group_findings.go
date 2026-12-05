// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RemediationGroupFindings The group's findings: their counts and the query that selects them. The counts are of the group's open
// findings or, for a closed group with no open findings, of its auto-closed findings. The counts include every
// finding in the group, including findings that don't match `filter[query]`.
type RemediationGroupFindings struct {
	// Number of the group's findings for each value of their `@severity` attribute. The response includes every
	// level, including levels with a count of zero.
	BySeverity RemediationGroupFindingsBySeverity `json:"by_severity"`
	// Query that selects exactly the findings that the counts cover, to use with the
	// [search security findings endpoint](https://docs.datadoghq.com/api/latest/security-monitoring/#search-security-findings).
	// It contains the grouping definition's search, the `@finding_type` it covers, and one exact term for each
	// field that identifies the group, such as `repository_id`, `ecosystem`, and `package_name` for
	// `package_update`. It searches for `@status:auto_closed` findings when the counts are of auto-closed
	// findings. For `cloudvm.image_update`, it matches findings with no `@git.repository_id` when
	// `repository_id` is `unknown`, and matches `grouping_location` against `@code_location.filename`, or
	// against `@container_image.repository` for findings with no file.
	Query string `json:"query"`
	// Number of findings in the group that the counts cover.
	Total int64 `json:"total"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRemediationGroupFindings instantiates a new RemediationGroupFindings object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRemediationGroupFindings(bySeverity RemediationGroupFindingsBySeverity, query string, total int64) *RemediationGroupFindings {
	this := RemediationGroupFindings{}
	this.BySeverity = bySeverity
	this.Query = query
	this.Total = total
	return &this
}

// NewRemediationGroupFindingsWithDefaults instantiates a new RemediationGroupFindings object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRemediationGroupFindingsWithDefaults() *RemediationGroupFindings {
	this := RemediationGroupFindings{}
	return &this
}

// GetBySeverity returns the BySeverity field value.
func (o *RemediationGroupFindings) GetBySeverity() RemediationGroupFindingsBySeverity {
	if o == nil {
		var ret RemediationGroupFindingsBySeverity
		return ret
	}
	return o.BySeverity
}

// GetBySeverityOk returns a tuple with the BySeverity field value
// and a boolean to check if the value has been set.
func (o *RemediationGroupFindings) GetBySeverityOk() (*RemediationGroupFindingsBySeverity, bool) {
	if o == nil {
		return nil, false
	}
	return &o.BySeverity, true
}

// SetBySeverity sets field value.
func (o *RemediationGroupFindings) SetBySeverity(v RemediationGroupFindingsBySeverity) {
	o.BySeverity = v
}

// GetQuery returns the Query field value.
func (o *RemediationGroupFindings) GetQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *RemediationGroupFindings) GetQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *RemediationGroupFindings) SetQuery(v string) {
	o.Query = v
}

// GetTotal returns the Total field value.
func (o *RemediationGroupFindings) GetTotal() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Total
}

// GetTotalOk returns a tuple with the Total field value
// and a boolean to check if the value has been set.
func (o *RemediationGroupFindings) GetTotalOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Total, true
}

// SetTotal sets field value.
func (o *RemediationGroupFindings) SetTotal(v int64) {
	o.Total = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RemediationGroupFindings) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["by_severity"] = o.BySeverity
	toSerialize["query"] = o.Query
	toSerialize["total"] = o.Total

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RemediationGroupFindings) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		BySeverity *RemediationGroupFindingsBySeverity `json:"by_severity"`
		Query      *string                             `json:"query"`
		Total      *int64                              `json:"total"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.BySeverity == nil {
		return fmt.Errorf("required field by_severity missing")
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if all.Total == nil {
		return fmt.Errorf("required field total missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"by_severity", "query", "total"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.BySeverity.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.BySeverity = *all.BySeverity
	o.Query = *all.Query
	o.Total = *all.Total

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
