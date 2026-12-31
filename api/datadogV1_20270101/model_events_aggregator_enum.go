// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventsAggregatorEnum Events Aggregator Enum.
type EventsAggregatorEnum string

// List of EventsAggregatorEnum.
const (
	EVENTSAGGREGATORENUM_MIN           EventsAggregatorEnum = "min"
	EVENTSAGGREGATORENUM_AVG           EventsAggregatorEnum = "avg"
	EVENTSAGGREGATORENUM_SUM           EventsAggregatorEnum = "sum"
	EVENTSAGGREGATORENUM_MAX           EventsAggregatorEnum = "max"
	EVENTSAGGREGATORENUM_MEDIAN        EventsAggregatorEnum = "median"
	EVENTSAGGREGATORENUM_DELTA         EventsAggregatorEnum = "delta"
	EVENTSAGGREGATORENUM_LATEST        EventsAggregatorEnum = "latest"
	EVENTSAGGREGATORENUM_CARDINALITY   EventsAggregatorEnum = "cardinality"
	EVENTSAGGREGATORENUM_EARLIEST      EventsAggregatorEnum = "earliest"
	EVENTSAGGREGATORENUM_MOST_FREQUENT EventsAggregatorEnum = "most_frequent"
	EVENTSAGGREGATORENUM_COUNT         EventsAggregatorEnum = "count"
	EVENTSAGGREGATORENUM_ANY           EventsAggregatorEnum = "any"
)

var allowedEventsAggregatorEnumEnumValues = []EventsAggregatorEnum{
	EVENTSAGGREGATORENUM_MIN,
	EVENTSAGGREGATORENUM_AVG,
	EVENTSAGGREGATORENUM_SUM,
	EVENTSAGGREGATORENUM_MAX,
	EVENTSAGGREGATORENUM_MEDIAN,
	EVENTSAGGREGATORENUM_DELTA,
	EVENTSAGGREGATORENUM_LATEST,
	EVENTSAGGREGATORENUM_CARDINALITY,
	EVENTSAGGREGATORENUM_EARLIEST,
	EVENTSAGGREGATORENUM_MOST_FREQUENT,
	EVENTSAGGREGATORENUM_COUNT,
	EVENTSAGGREGATORENUM_ANY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EventsAggregatorEnum) GetAllowedValues() []EventsAggregatorEnum {
	return allowedEventsAggregatorEnumEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EventsAggregatorEnum) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EventsAggregatorEnum(value)
	return nil
}

// NewEventsAggregatorEnumFromValue returns a pointer to a valid EventsAggregatorEnum
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEventsAggregatorEnumFromValue(v string) (*EventsAggregatorEnum, error) {
	ev := EventsAggregatorEnum(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EventsAggregatorEnum: valid values are %v", v, allowedEventsAggregatorEnumEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EventsAggregatorEnum) IsValid() bool {
	for _, existing := range allowedEventsAggregatorEnumEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EventsAggregatorEnum value.
func (v EventsAggregatorEnum) Ptr() *EventsAggregatorEnum {
	return &v
}
