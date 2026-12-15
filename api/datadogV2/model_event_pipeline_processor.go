// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EventPipelineProcessor - Definition of an event processor. The `type` property identifies the processor.
// The two lookup processor variants share the `lookup-processor` type and differ by
// their required `lookup_table` or `lookup_enrichment_table` property.
type EventPipelineProcessor struct {
	EventPipelineAggregationKeyProcessor       *EventPipelineAggregationKeyProcessor
	EventPipelineArithmeticProcessor           *EventPipelineArithmeticProcessor
	EventPipelineAttributeRemapper             *EventPipelineAttributeRemapper
	EventPipelineCategoryProcessor             *EventPipelineCategoryProcessor
	EventPipelineDateRemapper                  *EventPipelineDateRemapper
	EventPipelineGrokParser                    *EventPipelineGrokParser
	EventPipelineLookupProcessor               *EventPipelineLookupProcessor
	EventPipelineReferenceTableLookupProcessor *EventPipelineReferenceTableLookupProcessor
	EventPipelineServiceRemapper               *EventPipelineServiceRemapper
	EventPipelineStatusRemapper                *EventPipelineStatusRemapper
	EventPipelineStringBuilderProcessor        *EventPipelineStringBuilderProcessor
	EventPipelineVrlProcessor                  *EventPipelineVrlProcessor

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// EventPipelineAggregationKeyProcessorAsEventPipelineProcessor is a convenience function that returns EventPipelineAggregationKeyProcessor wrapped in EventPipelineProcessor.
func EventPipelineAggregationKeyProcessorAsEventPipelineProcessor(v *EventPipelineAggregationKeyProcessor) EventPipelineProcessor {
	return EventPipelineProcessor{EventPipelineAggregationKeyProcessor: v}
}

// EventPipelineArithmeticProcessorAsEventPipelineProcessor is a convenience function that returns EventPipelineArithmeticProcessor wrapped in EventPipelineProcessor.
func EventPipelineArithmeticProcessorAsEventPipelineProcessor(v *EventPipelineArithmeticProcessor) EventPipelineProcessor {
	return EventPipelineProcessor{EventPipelineArithmeticProcessor: v}
}

// EventPipelineAttributeRemapperAsEventPipelineProcessor is a convenience function that returns EventPipelineAttributeRemapper wrapped in EventPipelineProcessor.
func EventPipelineAttributeRemapperAsEventPipelineProcessor(v *EventPipelineAttributeRemapper) EventPipelineProcessor {
	return EventPipelineProcessor{EventPipelineAttributeRemapper: v}
}

// EventPipelineCategoryProcessorAsEventPipelineProcessor is a convenience function that returns EventPipelineCategoryProcessor wrapped in EventPipelineProcessor.
func EventPipelineCategoryProcessorAsEventPipelineProcessor(v *EventPipelineCategoryProcessor) EventPipelineProcessor {
	return EventPipelineProcessor{EventPipelineCategoryProcessor: v}
}

// EventPipelineDateRemapperAsEventPipelineProcessor is a convenience function that returns EventPipelineDateRemapper wrapped in EventPipelineProcessor.
func EventPipelineDateRemapperAsEventPipelineProcessor(v *EventPipelineDateRemapper) EventPipelineProcessor {
	return EventPipelineProcessor{EventPipelineDateRemapper: v}
}

// EventPipelineGrokParserAsEventPipelineProcessor is a convenience function that returns EventPipelineGrokParser wrapped in EventPipelineProcessor.
func EventPipelineGrokParserAsEventPipelineProcessor(v *EventPipelineGrokParser) EventPipelineProcessor {
	return EventPipelineProcessor{EventPipelineGrokParser: v}
}

// EventPipelineLookupProcessorAsEventPipelineProcessor is a convenience function that returns EventPipelineLookupProcessor wrapped in EventPipelineProcessor.
func EventPipelineLookupProcessorAsEventPipelineProcessor(v *EventPipelineLookupProcessor) EventPipelineProcessor {
	return EventPipelineProcessor{EventPipelineLookupProcessor: v}
}

// EventPipelineReferenceTableLookupProcessorAsEventPipelineProcessor is a convenience function that returns EventPipelineReferenceTableLookupProcessor wrapped in EventPipelineProcessor.
func EventPipelineReferenceTableLookupProcessorAsEventPipelineProcessor(v *EventPipelineReferenceTableLookupProcessor) EventPipelineProcessor {
	return EventPipelineProcessor{EventPipelineReferenceTableLookupProcessor: v}
}

// EventPipelineServiceRemapperAsEventPipelineProcessor is a convenience function that returns EventPipelineServiceRemapper wrapped in EventPipelineProcessor.
func EventPipelineServiceRemapperAsEventPipelineProcessor(v *EventPipelineServiceRemapper) EventPipelineProcessor {
	return EventPipelineProcessor{EventPipelineServiceRemapper: v}
}

// EventPipelineStatusRemapperAsEventPipelineProcessor is a convenience function that returns EventPipelineStatusRemapper wrapped in EventPipelineProcessor.
func EventPipelineStatusRemapperAsEventPipelineProcessor(v *EventPipelineStatusRemapper) EventPipelineProcessor {
	return EventPipelineProcessor{EventPipelineStatusRemapper: v}
}

// EventPipelineStringBuilderProcessorAsEventPipelineProcessor is a convenience function that returns EventPipelineStringBuilderProcessor wrapped in EventPipelineProcessor.
func EventPipelineStringBuilderProcessorAsEventPipelineProcessor(v *EventPipelineStringBuilderProcessor) EventPipelineProcessor {
	return EventPipelineProcessor{EventPipelineStringBuilderProcessor: v}
}

// EventPipelineVrlProcessorAsEventPipelineProcessor is a convenience function that returns EventPipelineVrlProcessor wrapped in EventPipelineProcessor.
func EventPipelineVrlProcessorAsEventPipelineProcessor(v *EventPipelineVrlProcessor) EventPipelineProcessor {
	return EventPipelineProcessor{EventPipelineVrlProcessor: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *EventPipelineProcessor) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into EventPipelineAggregationKeyProcessor
	err = datadog.Unmarshal(data, &obj.EventPipelineAggregationKeyProcessor)
	if err == nil {
		if obj.EventPipelineAggregationKeyProcessor != nil && obj.EventPipelineAggregationKeyProcessor.UnparsedObject == nil {
			jsonEventPipelineAggregationKeyProcessor, _ := datadog.Marshal(obj.EventPipelineAggregationKeyProcessor)
			if string(jsonEventPipelineAggregationKeyProcessor) == "{}" { // empty struct
				obj.EventPipelineAggregationKeyProcessor = nil
			} else {
				match++
			}
		} else {
			obj.EventPipelineAggregationKeyProcessor = nil
		}
	} else {
		obj.EventPipelineAggregationKeyProcessor = nil
	}

	// try to unmarshal data into EventPipelineArithmeticProcessor
	err = datadog.Unmarshal(data, &obj.EventPipelineArithmeticProcessor)
	if err == nil {
		if obj.EventPipelineArithmeticProcessor != nil && obj.EventPipelineArithmeticProcessor.UnparsedObject == nil {
			jsonEventPipelineArithmeticProcessor, _ := datadog.Marshal(obj.EventPipelineArithmeticProcessor)
			if string(jsonEventPipelineArithmeticProcessor) == "{}" { // empty struct
				obj.EventPipelineArithmeticProcessor = nil
			} else {
				match++
			}
		} else {
			obj.EventPipelineArithmeticProcessor = nil
		}
	} else {
		obj.EventPipelineArithmeticProcessor = nil
	}

	// try to unmarshal data into EventPipelineAttributeRemapper
	err = datadog.Unmarshal(data, &obj.EventPipelineAttributeRemapper)
	if err == nil {
		if obj.EventPipelineAttributeRemapper != nil && obj.EventPipelineAttributeRemapper.UnparsedObject == nil {
			jsonEventPipelineAttributeRemapper, _ := datadog.Marshal(obj.EventPipelineAttributeRemapper)
			if string(jsonEventPipelineAttributeRemapper) == "{}" { // empty struct
				obj.EventPipelineAttributeRemapper = nil
			} else {
				match++
			}
		} else {
			obj.EventPipelineAttributeRemapper = nil
		}
	} else {
		obj.EventPipelineAttributeRemapper = nil
	}

	// try to unmarshal data into EventPipelineCategoryProcessor
	err = datadog.Unmarshal(data, &obj.EventPipelineCategoryProcessor)
	if err == nil {
		if obj.EventPipelineCategoryProcessor != nil && obj.EventPipelineCategoryProcessor.UnparsedObject == nil {
			jsonEventPipelineCategoryProcessor, _ := datadog.Marshal(obj.EventPipelineCategoryProcessor)
			if string(jsonEventPipelineCategoryProcessor) == "{}" { // empty struct
				obj.EventPipelineCategoryProcessor = nil
			} else {
				match++
			}
		} else {
			obj.EventPipelineCategoryProcessor = nil
		}
	} else {
		obj.EventPipelineCategoryProcessor = nil
	}

	// try to unmarshal data into EventPipelineDateRemapper
	err = datadog.Unmarshal(data, &obj.EventPipelineDateRemapper)
	if err == nil {
		if obj.EventPipelineDateRemapper != nil && obj.EventPipelineDateRemapper.UnparsedObject == nil {
			jsonEventPipelineDateRemapper, _ := datadog.Marshal(obj.EventPipelineDateRemapper)
			if string(jsonEventPipelineDateRemapper) == "{}" { // empty struct
				obj.EventPipelineDateRemapper = nil
			} else {
				match++
			}
		} else {
			obj.EventPipelineDateRemapper = nil
		}
	} else {
		obj.EventPipelineDateRemapper = nil
	}

	// try to unmarshal data into EventPipelineGrokParser
	err = datadog.Unmarshal(data, &obj.EventPipelineGrokParser)
	if err == nil {
		if obj.EventPipelineGrokParser != nil && obj.EventPipelineGrokParser.UnparsedObject == nil {
			jsonEventPipelineGrokParser, _ := datadog.Marshal(obj.EventPipelineGrokParser)
			if string(jsonEventPipelineGrokParser) == "{}" { // empty struct
				obj.EventPipelineGrokParser = nil
			} else {
				match++
			}
		} else {
			obj.EventPipelineGrokParser = nil
		}
	} else {
		obj.EventPipelineGrokParser = nil
	}

	// try to unmarshal data into EventPipelineLookupProcessor
	err = datadog.Unmarshal(data, &obj.EventPipelineLookupProcessor)
	if err == nil {
		if obj.EventPipelineLookupProcessor != nil && obj.EventPipelineLookupProcessor.UnparsedObject == nil {
			jsonEventPipelineLookupProcessor, _ := datadog.Marshal(obj.EventPipelineLookupProcessor)
			if string(jsonEventPipelineLookupProcessor) == "{}" { // empty struct
				obj.EventPipelineLookupProcessor = nil
			} else {
				match++
			}
		} else {
			obj.EventPipelineLookupProcessor = nil
		}
	} else {
		obj.EventPipelineLookupProcessor = nil
	}

	// try to unmarshal data into EventPipelineReferenceTableLookupProcessor
	err = datadog.Unmarshal(data, &obj.EventPipelineReferenceTableLookupProcessor)
	if err == nil {
		if obj.EventPipelineReferenceTableLookupProcessor != nil && obj.EventPipelineReferenceTableLookupProcessor.UnparsedObject == nil {
			jsonEventPipelineReferenceTableLookupProcessor, _ := datadog.Marshal(obj.EventPipelineReferenceTableLookupProcessor)
			if string(jsonEventPipelineReferenceTableLookupProcessor) == "{}" { // empty struct
				obj.EventPipelineReferenceTableLookupProcessor = nil
			} else {
				match++
			}
		} else {
			obj.EventPipelineReferenceTableLookupProcessor = nil
		}
	} else {
		obj.EventPipelineReferenceTableLookupProcessor = nil
	}

	// try to unmarshal data into EventPipelineServiceRemapper
	err = datadog.Unmarshal(data, &obj.EventPipelineServiceRemapper)
	if err == nil {
		if obj.EventPipelineServiceRemapper != nil && obj.EventPipelineServiceRemapper.UnparsedObject == nil {
			jsonEventPipelineServiceRemapper, _ := datadog.Marshal(obj.EventPipelineServiceRemapper)
			if string(jsonEventPipelineServiceRemapper) == "{}" { // empty struct
				obj.EventPipelineServiceRemapper = nil
			} else {
				match++
			}
		} else {
			obj.EventPipelineServiceRemapper = nil
		}
	} else {
		obj.EventPipelineServiceRemapper = nil
	}

	// try to unmarshal data into EventPipelineStatusRemapper
	err = datadog.Unmarshal(data, &obj.EventPipelineStatusRemapper)
	if err == nil {
		if obj.EventPipelineStatusRemapper != nil && obj.EventPipelineStatusRemapper.UnparsedObject == nil {
			jsonEventPipelineStatusRemapper, _ := datadog.Marshal(obj.EventPipelineStatusRemapper)
			if string(jsonEventPipelineStatusRemapper) == "{}" { // empty struct
				obj.EventPipelineStatusRemapper = nil
			} else {
				match++
			}
		} else {
			obj.EventPipelineStatusRemapper = nil
		}
	} else {
		obj.EventPipelineStatusRemapper = nil
	}

	// try to unmarshal data into EventPipelineStringBuilderProcessor
	err = datadog.Unmarshal(data, &obj.EventPipelineStringBuilderProcessor)
	if err == nil {
		if obj.EventPipelineStringBuilderProcessor != nil && obj.EventPipelineStringBuilderProcessor.UnparsedObject == nil {
			jsonEventPipelineStringBuilderProcessor, _ := datadog.Marshal(obj.EventPipelineStringBuilderProcessor)
			if string(jsonEventPipelineStringBuilderProcessor) == "{}" { // empty struct
				obj.EventPipelineStringBuilderProcessor = nil
			} else {
				match++
			}
		} else {
			obj.EventPipelineStringBuilderProcessor = nil
		}
	} else {
		obj.EventPipelineStringBuilderProcessor = nil
	}

	// try to unmarshal data into EventPipelineVrlProcessor
	err = datadog.Unmarshal(data, &obj.EventPipelineVrlProcessor)
	if err == nil {
		if obj.EventPipelineVrlProcessor != nil && obj.EventPipelineVrlProcessor.UnparsedObject == nil {
			jsonEventPipelineVrlProcessor, _ := datadog.Marshal(obj.EventPipelineVrlProcessor)
			if string(jsonEventPipelineVrlProcessor) == "{}" { // empty struct
				obj.EventPipelineVrlProcessor = nil
			} else {
				match++
			}
		} else {
			obj.EventPipelineVrlProcessor = nil
		}
	} else {
		obj.EventPipelineVrlProcessor = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.EventPipelineAggregationKeyProcessor = nil
		obj.EventPipelineArithmeticProcessor = nil
		obj.EventPipelineAttributeRemapper = nil
		obj.EventPipelineCategoryProcessor = nil
		obj.EventPipelineDateRemapper = nil
		obj.EventPipelineGrokParser = nil
		obj.EventPipelineLookupProcessor = nil
		obj.EventPipelineReferenceTableLookupProcessor = nil
		obj.EventPipelineServiceRemapper = nil
		obj.EventPipelineStatusRemapper = nil
		obj.EventPipelineStringBuilderProcessor = nil
		obj.EventPipelineVrlProcessor = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj EventPipelineProcessor) MarshalJSON() ([]byte, error) {
	if obj.EventPipelineAggregationKeyProcessor != nil {
		return datadog.Marshal(&obj.EventPipelineAggregationKeyProcessor)
	}

	if obj.EventPipelineArithmeticProcessor != nil {
		return datadog.Marshal(&obj.EventPipelineArithmeticProcessor)
	}

	if obj.EventPipelineAttributeRemapper != nil {
		return datadog.Marshal(&obj.EventPipelineAttributeRemapper)
	}

	if obj.EventPipelineCategoryProcessor != nil {
		return datadog.Marshal(&obj.EventPipelineCategoryProcessor)
	}

	if obj.EventPipelineDateRemapper != nil {
		return datadog.Marshal(&obj.EventPipelineDateRemapper)
	}

	if obj.EventPipelineGrokParser != nil {
		return datadog.Marshal(&obj.EventPipelineGrokParser)
	}

	if obj.EventPipelineLookupProcessor != nil {
		return datadog.Marshal(&obj.EventPipelineLookupProcessor)
	}

	if obj.EventPipelineReferenceTableLookupProcessor != nil {
		return datadog.Marshal(&obj.EventPipelineReferenceTableLookupProcessor)
	}

	if obj.EventPipelineServiceRemapper != nil {
		return datadog.Marshal(&obj.EventPipelineServiceRemapper)
	}

	if obj.EventPipelineStatusRemapper != nil {
		return datadog.Marshal(&obj.EventPipelineStatusRemapper)
	}

	if obj.EventPipelineStringBuilderProcessor != nil {
		return datadog.Marshal(&obj.EventPipelineStringBuilderProcessor)
	}

	if obj.EventPipelineVrlProcessor != nil {
		return datadog.Marshal(&obj.EventPipelineVrlProcessor)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *EventPipelineProcessor) GetActualInstance() interface{} {
	if obj.EventPipelineAggregationKeyProcessor != nil {
		return obj.EventPipelineAggregationKeyProcessor
	}

	if obj.EventPipelineArithmeticProcessor != nil {
		return obj.EventPipelineArithmeticProcessor
	}

	if obj.EventPipelineAttributeRemapper != nil {
		return obj.EventPipelineAttributeRemapper
	}

	if obj.EventPipelineCategoryProcessor != nil {
		return obj.EventPipelineCategoryProcessor
	}

	if obj.EventPipelineDateRemapper != nil {
		return obj.EventPipelineDateRemapper
	}

	if obj.EventPipelineGrokParser != nil {
		return obj.EventPipelineGrokParser
	}

	if obj.EventPipelineLookupProcessor != nil {
		return obj.EventPipelineLookupProcessor
	}

	if obj.EventPipelineReferenceTableLookupProcessor != nil {
		return obj.EventPipelineReferenceTableLookupProcessor
	}

	if obj.EventPipelineServiceRemapper != nil {
		return obj.EventPipelineServiceRemapper
	}

	if obj.EventPipelineStatusRemapper != nil {
		return obj.EventPipelineStatusRemapper
	}

	if obj.EventPipelineStringBuilderProcessor != nil {
		return obj.EventPipelineStringBuilderProcessor
	}

	if obj.EventPipelineVrlProcessor != nil {
		return obj.EventPipelineVrlProcessor
	}

	// all schemas are nil
	return nil
}
