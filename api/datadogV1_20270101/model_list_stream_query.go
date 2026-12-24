// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ListStreamQuery - Query union for event-list stream widget requests.
type ListStreamQuery struct {
	EventsPlatformListStreamQuery_20270101 *EventsPlatformListStreamQuery
	LogsStreamQuery_20270101               *LogsStreamQuery
	LogsPatternStreamQuery_20270101        *LogsPatternStreamQuery
	LogsTransactionStreamQuery_20270101    *LogsTransactionStreamQuery
	AuditStreamQuery_20270101              *AuditStreamQuery
	TraceStreamQuery_20270101              *TraceStreamQuery
	IndexedListStreamQuery_20270101        *IndexedListStreamQuery
	EventStreamQuery_20270101              *EventStreamQuery
	PatternListStreamQuery_20270101        *PatternListStreamQuery
	RumStreamQuery_20270101                *RumStreamQuery
	BasicListStreamQuery_20270101          *BasicListStreamQuery
	ApmRecommendationsStreamQuery_20270101 *ApmRecommendationsStreamQuery
	DoraListStreamQuery_20270101           *DoraListStreamQuery

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// EventsPlatformListStreamQuery_20270101AsListStreamQuery is a convenience function that returns EventsPlatformListStreamQuery wrapped in ListStreamQuery.
func EventsPlatformListStreamQuery_20270101AsListStreamQuery(v *EventsPlatformListStreamQuery) ListStreamQuery {
	return ListStreamQuery{EventsPlatformListStreamQuery_20270101: v}
}

// LogsStreamQuery_20270101AsListStreamQuery is a convenience function that returns LogsStreamQuery wrapped in ListStreamQuery.
func LogsStreamQuery_20270101AsListStreamQuery(v *LogsStreamQuery) ListStreamQuery {
	return ListStreamQuery{LogsStreamQuery_20270101: v}
}

// LogsPatternStreamQuery_20270101AsListStreamQuery is a convenience function that returns LogsPatternStreamQuery wrapped in ListStreamQuery.
func LogsPatternStreamQuery_20270101AsListStreamQuery(v *LogsPatternStreamQuery) ListStreamQuery {
	return ListStreamQuery{LogsPatternStreamQuery_20270101: v}
}

// LogsTransactionStreamQuery_20270101AsListStreamQuery is a convenience function that returns LogsTransactionStreamQuery wrapped in ListStreamQuery.
func LogsTransactionStreamQuery_20270101AsListStreamQuery(v *LogsTransactionStreamQuery) ListStreamQuery {
	return ListStreamQuery{LogsTransactionStreamQuery_20270101: v}
}

// AuditStreamQuery_20270101AsListStreamQuery is a convenience function that returns AuditStreamQuery wrapped in ListStreamQuery.
func AuditStreamQuery_20270101AsListStreamQuery(v *AuditStreamQuery) ListStreamQuery {
	return ListStreamQuery{AuditStreamQuery_20270101: v}
}

// TraceStreamQuery_20270101AsListStreamQuery is a convenience function that returns TraceStreamQuery wrapped in ListStreamQuery.
func TraceStreamQuery_20270101AsListStreamQuery(v *TraceStreamQuery) ListStreamQuery {
	return ListStreamQuery{TraceStreamQuery_20270101: v}
}

// IndexedListStreamQuery_20270101AsListStreamQuery is a convenience function that returns IndexedListStreamQuery wrapped in ListStreamQuery.
func IndexedListStreamQuery_20270101AsListStreamQuery(v *IndexedListStreamQuery) ListStreamQuery {
	return ListStreamQuery{IndexedListStreamQuery_20270101: v}
}

// EventStreamQuery_20270101AsListStreamQuery is a convenience function that returns EventStreamQuery wrapped in ListStreamQuery.
func EventStreamQuery_20270101AsListStreamQuery(v *EventStreamQuery) ListStreamQuery {
	return ListStreamQuery{EventStreamQuery_20270101: v}
}

// PatternListStreamQuery_20270101AsListStreamQuery is a convenience function that returns PatternListStreamQuery wrapped in ListStreamQuery.
func PatternListStreamQuery_20270101AsListStreamQuery(v *PatternListStreamQuery) ListStreamQuery {
	return ListStreamQuery{PatternListStreamQuery_20270101: v}
}

// RumStreamQuery_20270101AsListStreamQuery is a convenience function that returns RumStreamQuery wrapped in ListStreamQuery.
func RumStreamQuery_20270101AsListStreamQuery(v *RumStreamQuery) ListStreamQuery {
	return ListStreamQuery{RumStreamQuery_20270101: v}
}

// BasicListStreamQuery_20270101AsListStreamQuery is a convenience function that returns BasicListStreamQuery wrapped in ListStreamQuery.
func BasicListStreamQuery_20270101AsListStreamQuery(v *BasicListStreamQuery) ListStreamQuery {
	return ListStreamQuery{BasicListStreamQuery_20270101: v}
}

// ApmRecommendationsStreamQuery_20270101AsListStreamQuery is a convenience function that returns ApmRecommendationsStreamQuery wrapped in ListStreamQuery.
func ApmRecommendationsStreamQuery_20270101AsListStreamQuery(v *ApmRecommendationsStreamQuery) ListStreamQuery {
	return ListStreamQuery{ApmRecommendationsStreamQuery_20270101: v}
}

// DoraListStreamQuery_20270101AsListStreamQuery is a convenience function that returns DoraListStreamQuery wrapped in ListStreamQuery.
func DoraListStreamQuery_20270101AsListStreamQuery(v *DoraListStreamQuery) ListStreamQuery {
	return ListStreamQuery{DoraListStreamQuery_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ListStreamQuery) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into EventsPlatformListStreamQuery_20270101
	err = datadog.Unmarshal(data, &obj.EventsPlatformListStreamQuery_20270101)
	if err == nil {
		if obj.EventsPlatformListStreamQuery_20270101 != nil && obj.EventsPlatformListStreamQuery_20270101.UnparsedObject == nil {
			jsonEventsPlatformListStreamQuery_20270101, _ := datadog.Marshal(obj.EventsPlatformListStreamQuery_20270101)
			if string(jsonEventsPlatformListStreamQuery_20270101) == "{}" { // empty struct
				obj.EventsPlatformListStreamQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.EventsPlatformListStreamQuery_20270101 = nil
		}
	} else {
		obj.EventsPlatformListStreamQuery_20270101 = nil
	}

	// try to unmarshal data into LogsStreamQuery_20270101
	err = datadog.Unmarshal(data, &obj.LogsStreamQuery_20270101)
	if err == nil {
		if obj.LogsStreamQuery_20270101 != nil && obj.LogsStreamQuery_20270101.UnparsedObject == nil {
			jsonLogsStreamQuery_20270101, _ := datadog.Marshal(obj.LogsStreamQuery_20270101)
			if string(jsonLogsStreamQuery_20270101) == "{}" { // empty struct
				obj.LogsStreamQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.LogsStreamQuery_20270101 = nil
		}
	} else {
		obj.LogsStreamQuery_20270101 = nil
	}

	// try to unmarshal data into LogsPatternStreamQuery_20270101
	err = datadog.Unmarshal(data, &obj.LogsPatternStreamQuery_20270101)
	if err == nil {
		if obj.LogsPatternStreamQuery_20270101 != nil && obj.LogsPatternStreamQuery_20270101.UnparsedObject == nil {
			jsonLogsPatternStreamQuery_20270101, _ := datadog.Marshal(obj.LogsPatternStreamQuery_20270101)
			if string(jsonLogsPatternStreamQuery_20270101) == "{}" { // empty struct
				obj.LogsPatternStreamQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.LogsPatternStreamQuery_20270101 = nil
		}
	} else {
		obj.LogsPatternStreamQuery_20270101 = nil
	}

	// try to unmarshal data into LogsTransactionStreamQuery_20270101
	err = datadog.Unmarshal(data, &obj.LogsTransactionStreamQuery_20270101)
	if err == nil {
		if obj.LogsTransactionStreamQuery_20270101 != nil && obj.LogsTransactionStreamQuery_20270101.UnparsedObject == nil {
			jsonLogsTransactionStreamQuery_20270101, _ := datadog.Marshal(obj.LogsTransactionStreamQuery_20270101)
			if string(jsonLogsTransactionStreamQuery_20270101) == "{}" { // empty struct
				obj.LogsTransactionStreamQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.LogsTransactionStreamQuery_20270101 = nil
		}
	} else {
		obj.LogsTransactionStreamQuery_20270101 = nil
	}

	// try to unmarshal data into AuditStreamQuery_20270101
	err = datadog.Unmarshal(data, &obj.AuditStreamQuery_20270101)
	if err == nil {
		if obj.AuditStreamQuery_20270101 != nil && obj.AuditStreamQuery_20270101.UnparsedObject == nil {
			jsonAuditStreamQuery_20270101, _ := datadog.Marshal(obj.AuditStreamQuery_20270101)
			if string(jsonAuditStreamQuery_20270101) == "{}" { // empty struct
				obj.AuditStreamQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.AuditStreamQuery_20270101 = nil
		}
	} else {
		obj.AuditStreamQuery_20270101 = nil
	}

	// try to unmarshal data into TraceStreamQuery_20270101
	err = datadog.Unmarshal(data, &obj.TraceStreamQuery_20270101)
	if err == nil {
		if obj.TraceStreamQuery_20270101 != nil && obj.TraceStreamQuery_20270101.UnparsedObject == nil {
			jsonTraceStreamQuery_20270101, _ := datadog.Marshal(obj.TraceStreamQuery_20270101)
			if string(jsonTraceStreamQuery_20270101) == "{}" { // empty struct
				obj.TraceStreamQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TraceStreamQuery_20270101 = nil
		}
	} else {
		obj.TraceStreamQuery_20270101 = nil
	}

	// try to unmarshal data into IndexedListStreamQuery_20270101
	err = datadog.Unmarshal(data, &obj.IndexedListStreamQuery_20270101)
	if err == nil {
		if obj.IndexedListStreamQuery_20270101 != nil && obj.IndexedListStreamQuery_20270101.UnparsedObject == nil {
			jsonIndexedListStreamQuery_20270101, _ := datadog.Marshal(obj.IndexedListStreamQuery_20270101)
			if string(jsonIndexedListStreamQuery_20270101) == "{}" { // empty struct
				obj.IndexedListStreamQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.IndexedListStreamQuery_20270101 = nil
		}
	} else {
		obj.IndexedListStreamQuery_20270101 = nil
	}

	// try to unmarshal data into EventStreamQuery_20270101
	err = datadog.Unmarshal(data, &obj.EventStreamQuery_20270101)
	if err == nil {
		if obj.EventStreamQuery_20270101 != nil && obj.EventStreamQuery_20270101.UnparsedObject == nil {
			jsonEventStreamQuery_20270101, _ := datadog.Marshal(obj.EventStreamQuery_20270101)
			if string(jsonEventStreamQuery_20270101) == "{}" { // empty struct
				obj.EventStreamQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.EventStreamQuery_20270101 = nil
		}
	} else {
		obj.EventStreamQuery_20270101 = nil
	}

	// try to unmarshal data into PatternListStreamQuery_20270101
	err = datadog.Unmarshal(data, &obj.PatternListStreamQuery_20270101)
	if err == nil {
		if obj.PatternListStreamQuery_20270101 != nil && obj.PatternListStreamQuery_20270101.UnparsedObject == nil {
			jsonPatternListStreamQuery_20270101, _ := datadog.Marshal(obj.PatternListStreamQuery_20270101)
			if string(jsonPatternListStreamQuery_20270101) == "{}" { // empty struct
				obj.PatternListStreamQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.PatternListStreamQuery_20270101 = nil
		}
	} else {
		obj.PatternListStreamQuery_20270101 = nil
	}

	// try to unmarshal data into RumStreamQuery_20270101
	err = datadog.Unmarshal(data, &obj.RumStreamQuery_20270101)
	if err == nil {
		if obj.RumStreamQuery_20270101 != nil && obj.RumStreamQuery_20270101.UnparsedObject == nil {
			jsonRumStreamQuery_20270101, _ := datadog.Marshal(obj.RumStreamQuery_20270101)
			if string(jsonRumStreamQuery_20270101) == "{}" { // empty struct
				obj.RumStreamQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.RumStreamQuery_20270101 = nil
		}
	} else {
		obj.RumStreamQuery_20270101 = nil
	}

	// try to unmarshal data into BasicListStreamQuery_20270101
	err = datadog.Unmarshal(data, &obj.BasicListStreamQuery_20270101)
	if err == nil {
		if obj.BasicListStreamQuery_20270101 != nil && obj.BasicListStreamQuery_20270101.UnparsedObject == nil {
			jsonBasicListStreamQuery_20270101, _ := datadog.Marshal(obj.BasicListStreamQuery_20270101)
			if string(jsonBasicListStreamQuery_20270101) == "{}" { // empty struct
				obj.BasicListStreamQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.BasicListStreamQuery_20270101 = nil
		}
	} else {
		obj.BasicListStreamQuery_20270101 = nil
	}

	// try to unmarshal data into ApmRecommendationsStreamQuery_20270101
	err = datadog.Unmarshal(data, &obj.ApmRecommendationsStreamQuery_20270101)
	if err == nil {
		if obj.ApmRecommendationsStreamQuery_20270101 != nil && obj.ApmRecommendationsStreamQuery_20270101.UnparsedObject == nil {
			jsonApmRecommendationsStreamQuery_20270101, _ := datadog.Marshal(obj.ApmRecommendationsStreamQuery_20270101)
			if string(jsonApmRecommendationsStreamQuery_20270101) == "{}" { // empty struct
				obj.ApmRecommendationsStreamQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ApmRecommendationsStreamQuery_20270101 = nil
		}
	} else {
		obj.ApmRecommendationsStreamQuery_20270101 = nil
	}

	// try to unmarshal data into DoraListStreamQuery_20270101
	err = datadog.Unmarshal(data, &obj.DoraListStreamQuery_20270101)
	if err == nil {
		if obj.DoraListStreamQuery_20270101 != nil && obj.DoraListStreamQuery_20270101.UnparsedObject == nil {
			jsonDoraListStreamQuery_20270101, _ := datadog.Marshal(obj.DoraListStreamQuery_20270101)
			if string(jsonDoraListStreamQuery_20270101) == "{}" { // empty struct
				obj.DoraListStreamQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DoraListStreamQuery_20270101 = nil
		}
	} else {
		obj.DoraListStreamQuery_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.EventsPlatformListStreamQuery_20270101 = nil
		obj.LogsStreamQuery_20270101 = nil
		obj.LogsPatternStreamQuery_20270101 = nil
		obj.LogsTransactionStreamQuery_20270101 = nil
		obj.AuditStreamQuery_20270101 = nil
		obj.TraceStreamQuery_20270101 = nil
		obj.IndexedListStreamQuery_20270101 = nil
		obj.EventStreamQuery_20270101 = nil
		obj.PatternListStreamQuery_20270101 = nil
		obj.RumStreamQuery_20270101 = nil
		obj.BasicListStreamQuery_20270101 = nil
		obj.ApmRecommendationsStreamQuery_20270101 = nil
		obj.DoraListStreamQuery_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ListStreamQuery) MarshalJSON() ([]byte, error) {
	if obj.EventsPlatformListStreamQuery_20270101 != nil {
		return datadog.Marshal(&obj.EventsPlatformListStreamQuery_20270101)
	}

	if obj.LogsStreamQuery_20270101 != nil {
		return datadog.Marshal(&obj.LogsStreamQuery_20270101)
	}

	if obj.LogsPatternStreamQuery_20270101 != nil {
		return datadog.Marshal(&obj.LogsPatternStreamQuery_20270101)
	}

	if obj.LogsTransactionStreamQuery_20270101 != nil {
		return datadog.Marshal(&obj.LogsTransactionStreamQuery_20270101)
	}

	if obj.AuditStreamQuery_20270101 != nil {
		return datadog.Marshal(&obj.AuditStreamQuery_20270101)
	}

	if obj.TraceStreamQuery_20270101 != nil {
		return datadog.Marshal(&obj.TraceStreamQuery_20270101)
	}

	if obj.IndexedListStreamQuery_20270101 != nil {
		return datadog.Marshal(&obj.IndexedListStreamQuery_20270101)
	}

	if obj.EventStreamQuery_20270101 != nil {
		return datadog.Marshal(&obj.EventStreamQuery_20270101)
	}

	if obj.PatternListStreamQuery_20270101 != nil {
		return datadog.Marshal(&obj.PatternListStreamQuery_20270101)
	}

	if obj.RumStreamQuery_20270101 != nil {
		return datadog.Marshal(&obj.RumStreamQuery_20270101)
	}

	if obj.BasicListStreamQuery_20270101 != nil {
		return datadog.Marshal(&obj.BasicListStreamQuery_20270101)
	}

	if obj.ApmRecommendationsStreamQuery_20270101 != nil {
		return datadog.Marshal(&obj.ApmRecommendationsStreamQuery_20270101)
	}

	if obj.DoraListStreamQuery_20270101 != nil {
		return datadog.Marshal(&obj.DoraListStreamQuery_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ListStreamQuery) GetActualInstance() interface{} {
	if obj.EventsPlatformListStreamQuery_20270101 != nil {
		return obj.EventsPlatformListStreamQuery_20270101
	}

	if obj.LogsStreamQuery_20270101 != nil {
		return obj.LogsStreamQuery_20270101
	}

	if obj.LogsPatternStreamQuery_20270101 != nil {
		return obj.LogsPatternStreamQuery_20270101
	}

	if obj.LogsTransactionStreamQuery_20270101 != nil {
		return obj.LogsTransactionStreamQuery_20270101
	}

	if obj.AuditStreamQuery_20270101 != nil {
		return obj.AuditStreamQuery_20270101
	}

	if obj.TraceStreamQuery_20270101 != nil {
		return obj.TraceStreamQuery_20270101
	}

	if obj.IndexedListStreamQuery_20270101 != nil {
		return obj.IndexedListStreamQuery_20270101
	}

	if obj.EventStreamQuery_20270101 != nil {
		return obj.EventStreamQuery_20270101
	}

	if obj.PatternListStreamQuery_20270101 != nil {
		return obj.PatternListStreamQuery_20270101
	}

	if obj.RumStreamQuery_20270101 != nil {
		return obj.RumStreamQuery_20270101
	}

	if obj.BasicListStreamQuery_20270101 != nil {
		return obj.BasicListStreamQuery_20270101
	}

	if obj.ApmRecommendationsStreamQuery_20270101 != nil {
		return obj.ApmRecommendationsStreamQuery_20270101
	}

	if obj.DoraListStreamQuery_20270101 != nil {
		return obj.DoraListStreamQuery_20270101
	}

	// all schemas are nil
	return nil
}
