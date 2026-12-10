// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GpuBenchmarkVerdict A run against the run it is compared with: a `regression` if a headline number got significantly worse, an `improvement` if at least one got better and none worse, `neutral` if all are within noise, `not_comparable` if a run has no results or the settings differ.
type GpuBenchmarkVerdict string

// List of GpuBenchmarkVerdict.
const (
	GPUBENCHMARKVERDICT_IMPROVEMENT    GpuBenchmarkVerdict = "improvement"
	GPUBENCHMARKVERDICT_REGRESSION     GpuBenchmarkVerdict = "regression"
	GPUBENCHMARKVERDICT_NEUTRAL        GpuBenchmarkVerdict = "neutral"
	GPUBENCHMARKVERDICT_NOT_COMPARABLE GpuBenchmarkVerdict = "not_comparable"
)

var allowedGpuBenchmarkVerdictEnumValues = []GpuBenchmarkVerdict{
	GPUBENCHMARKVERDICT_IMPROVEMENT,
	GPUBENCHMARKVERDICT_REGRESSION,
	GPUBENCHMARKVERDICT_NEUTRAL,
	GPUBENCHMARKVERDICT_NOT_COMPARABLE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GpuBenchmarkVerdict) GetAllowedValues() []GpuBenchmarkVerdict {
	return allowedGpuBenchmarkVerdictEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GpuBenchmarkVerdict) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GpuBenchmarkVerdict(value)
	return nil
}

// NewGpuBenchmarkVerdictFromValue returns a pointer to a valid GpuBenchmarkVerdict
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGpuBenchmarkVerdictFromValue(v string) (*GpuBenchmarkVerdict, error) {
	ev := GpuBenchmarkVerdict(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GpuBenchmarkVerdict: valid values are %v", v, allowedGpuBenchmarkVerdictEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GpuBenchmarkVerdict) IsValid() bool {
	for _, existing := range allowedGpuBenchmarkVerdictEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GpuBenchmarkVerdict value.
func (v GpuBenchmarkVerdict) Ptr() *GpuBenchmarkVerdict {
	return &v
}
