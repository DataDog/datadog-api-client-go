// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TextMatch - Text Match.
type TextMatch struct {
	TextMatchIs_20270101             *TextMatchIs
	TextMatchIsNot_20270101          *TextMatchIsNot
	TextMatchContains_20270101       *TextMatchContains
	TextMatchDoesNotContain_20270101 *TextMatchDoesNotContain
	TextMatchStartsWith_20270101     *TextMatchStartsWith
	TextMatchEndsWith_20270101       *TextMatchEndsWith

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// TextMatchIs_20270101AsTextMatch is a convenience function that returns TextMatchIs wrapped in TextMatch.
func TextMatchIs_20270101AsTextMatch(v *TextMatchIs) TextMatch {
	return TextMatch{TextMatchIs_20270101: v}
}

// TextMatchIsNot_20270101AsTextMatch is a convenience function that returns TextMatchIsNot wrapped in TextMatch.
func TextMatchIsNot_20270101AsTextMatch(v *TextMatchIsNot) TextMatch {
	return TextMatch{TextMatchIsNot_20270101: v}
}

// TextMatchContains_20270101AsTextMatch is a convenience function that returns TextMatchContains wrapped in TextMatch.
func TextMatchContains_20270101AsTextMatch(v *TextMatchContains) TextMatch {
	return TextMatch{TextMatchContains_20270101: v}
}

// TextMatchDoesNotContain_20270101AsTextMatch is a convenience function that returns TextMatchDoesNotContain wrapped in TextMatch.
func TextMatchDoesNotContain_20270101AsTextMatch(v *TextMatchDoesNotContain) TextMatch {
	return TextMatch{TextMatchDoesNotContain_20270101: v}
}

// TextMatchStartsWith_20270101AsTextMatch is a convenience function that returns TextMatchStartsWith wrapped in TextMatch.
func TextMatchStartsWith_20270101AsTextMatch(v *TextMatchStartsWith) TextMatch {
	return TextMatch{TextMatchStartsWith_20270101: v}
}

// TextMatchEndsWith_20270101AsTextMatch is a convenience function that returns TextMatchEndsWith wrapped in TextMatch.
func TextMatchEndsWith_20270101AsTextMatch(v *TextMatchEndsWith) TextMatch {
	return TextMatch{TextMatchEndsWith_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *TextMatch) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into TextMatchIs_20270101
	err = datadog.Unmarshal(data, &obj.TextMatchIs_20270101)
	if err == nil {
		if obj.TextMatchIs_20270101 != nil && obj.TextMatchIs_20270101.UnparsedObject == nil {
			jsonTextMatchIs_20270101, _ := datadog.Marshal(obj.TextMatchIs_20270101)
			if string(jsonTextMatchIs_20270101) == "{}" { // empty struct
				obj.TextMatchIs_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TextMatchIs_20270101 = nil
		}
	} else {
		obj.TextMatchIs_20270101 = nil
	}

	// try to unmarshal data into TextMatchIsNot_20270101
	err = datadog.Unmarshal(data, &obj.TextMatchIsNot_20270101)
	if err == nil {
		if obj.TextMatchIsNot_20270101 != nil && obj.TextMatchIsNot_20270101.UnparsedObject == nil {
			jsonTextMatchIsNot_20270101, _ := datadog.Marshal(obj.TextMatchIsNot_20270101)
			if string(jsonTextMatchIsNot_20270101) == "{}" { // empty struct
				obj.TextMatchIsNot_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TextMatchIsNot_20270101 = nil
		}
	} else {
		obj.TextMatchIsNot_20270101 = nil
	}

	// try to unmarshal data into TextMatchContains_20270101
	err = datadog.Unmarshal(data, &obj.TextMatchContains_20270101)
	if err == nil {
		if obj.TextMatchContains_20270101 != nil && obj.TextMatchContains_20270101.UnparsedObject == nil {
			jsonTextMatchContains_20270101, _ := datadog.Marshal(obj.TextMatchContains_20270101)
			if string(jsonTextMatchContains_20270101) == "{}" { // empty struct
				obj.TextMatchContains_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TextMatchContains_20270101 = nil
		}
	} else {
		obj.TextMatchContains_20270101 = nil
	}

	// try to unmarshal data into TextMatchDoesNotContain_20270101
	err = datadog.Unmarshal(data, &obj.TextMatchDoesNotContain_20270101)
	if err == nil {
		if obj.TextMatchDoesNotContain_20270101 != nil && obj.TextMatchDoesNotContain_20270101.UnparsedObject == nil {
			jsonTextMatchDoesNotContain_20270101, _ := datadog.Marshal(obj.TextMatchDoesNotContain_20270101)
			if string(jsonTextMatchDoesNotContain_20270101) == "{}" { // empty struct
				obj.TextMatchDoesNotContain_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TextMatchDoesNotContain_20270101 = nil
		}
	} else {
		obj.TextMatchDoesNotContain_20270101 = nil
	}

	// try to unmarshal data into TextMatchStartsWith_20270101
	err = datadog.Unmarshal(data, &obj.TextMatchStartsWith_20270101)
	if err == nil {
		if obj.TextMatchStartsWith_20270101 != nil && obj.TextMatchStartsWith_20270101.UnparsedObject == nil {
			jsonTextMatchStartsWith_20270101, _ := datadog.Marshal(obj.TextMatchStartsWith_20270101)
			if string(jsonTextMatchStartsWith_20270101) == "{}" { // empty struct
				obj.TextMatchStartsWith_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TextMatchStartsWith_20270101 = nil
		}
	} else {
		obj.TextMatchStartsWith_20270101 = nil
	}

	// try to unmarshal data into TextMatchEndsWith_20270101
	err = datadog.Unmarshal(data, &obj.TextMatchEndsWith_20270101)
	if err == nil {
		if obj.TextMatchEndsWith_20270101 != nil && obj.TextMatchEndsWith_20270101.UnparsedObject == nil {
			jsonTextMatchEndsWith_20270101, _ := datadog.Marshal(obj.TextMatchEndsWith_20270101)
			if string(jsonTextMatchEndsWith_20270101) == "{}" { // empty struct
				obj.TextMatchEndsWith_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TextMatchEndsWith_20270101 = nil
		}
	} else {
		obj.TextMatchEndsWith_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.TextMatchIs_20270101 = nil
		obj.TextMatchIsNot_20270101 = nil
		obj.TextMatchContains_20270101 = nil
		obj.TextMatchDoesNotContain_20270101 = nil
		obj.TextMatchStartsWith_20270101 = nil
		obj.TextMatchEndsWith_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj TextMatch) MarshalJSON() ([]byte, error) {
	if obj.TextMatchIs_20270101 != nil {
		return datadog.Marshal(&obj.TextMatchIs_20270101)
	}

	if obj.TextMatchIsNot_20270101 != nil {
		return datadog.Marshal(&obj.TextMatchIsNot_20270101)
	}

	if obj.TextMatchContains_20270101 != nil {
		return datadog.Marshal(&obj.TextMatchContains_20270101)
	}

	if obj.TextMatchDoesNotContain_20270101 != nil {
		return datadog.Marshal(&obj.TextMatchDoesNotContain_20270101)
	}

	if obj.TextMatchStartsWith_20270101 != nil {
		return datadog.Marshal(&obj.TextMatchStartsWith_20270101)
	}

	if obj.TextMatchEndsWith_20270101 != nil {
		return datadog.Marshal(&obj.TextMatchEndsWith_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *TextMatch) GetActualInstance() interface{} {
	if obj.TextMatchIs_20270101 != nil {
		return obj.TextMatchIs_20270101
	}

	if obj.TextMatchIsNot_20270101 != nil {
		return obj.TextMatchIsNot_20270101
	}

	if obj.TextMatchContains_20270101 != nil {
		return obj.TextMatchContains_20270101
	}

	if obj.TextMatchDoesNotContain_20270101 != nil {
		return obj.TextMatchDoesNotContain_20270101
	}

	if obj.TextMatchStartsWith_20270101 != nil {
		return obj.TextMatchStartsWith_20270101
	}

	if obj.TextMatchEndsWith_20270101 != nil {
		return obj.TextMatchEndsWith_20270101
	}

	// all schemas are nil
	return nil
}
