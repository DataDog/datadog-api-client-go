// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGatesRuleRootCause - One cause of a failed Bits Deployment Analysis rule.
type DeploymentGatesRuleRootCause struct {
	DeploymentGatesRuleCodeChangeRootCause *DeploymentGatesRuleCodeChangeRootCause
	DeploymentGatesRuleInfraRootCause      *DeploymentGatesRuleInfraRootCause
	DeploymentGatesRuleServiceRootCause    *DeploymentGatesRuleServiceRootCause

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// DeploymentGatesRuleCodeChangeRootCauseAsDeploymentGatesRuleRootCause is a convenience function that returns DeploymentGatesRuleCodeChangeRootCause wrapped in DeploymentGatesRuleRootCause.
func DeploymentGatesRuleCodeChangeRootCauseAsDeploymentGatesRuleRootCause(v *DeploymentGatesRuleCodeChangeRootCause) DeploymentGatesRuleRootCause {
	return DeploymentGatesRuleRootCause{DeploymentGatesRuleCodeChangeRootCause: v}
}

// DeploymentGatesRuleInfraRootCauseAsDeploymentGatesRuleRootCause is a convenience function that returns DeploymentGatesRuleInfraRootCause wrapped in DeploymentGatesRuleRootCause.
func DeploymentGatesRuleInfraRootCauseAsDeploymentGatesRuleRootCause(v *DeploymentGatesRuleInfraRootCause) DeploymentGatesRuleRootCause {
	return DeploymentGatesRuleRootCause{DeploymentGatesRuleInfraRootCause: v}
}

// DeploymentGatesRuleServiceRootCauseAsDeploymentGatesRuleRootCause is a convenience function that returns DeploymentGatesRuleServiceRootCause wrapped in DeploymentGatesRuleRootCause.
func DeploymentGatesRuleServiceRootCauseAsDeploymentGatesRuleRootCause(v *DeploymentGatesRuleServiceRootCause) DeploymentGatesRuleRootCause {
	return DeploymentGatesRuleRootCause{DeploymentGatesRuleServiceRootCause: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *DeploymentGatesRuleRootCause) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into DeploymentGatesRuleCodeChangeRootCause
	err = datadog.Unmarshal(data, &obj.DeploymentGatesRuleCodeChangeRootCause)
	if err == nil {
		if obj.DeploymentGatesRuleCodeChangeRootCause != nil && obj.DeploymentGatesRuleCodeChangeRootCause.UnparsedObject == nil {
			jsonDeploymentGatesRuleCodeChangeRootCause, _ := datadog.Marshal(obj.DeploymentGatesRuleCodeChangeRootCause)
			if string(jsonDeploymentGatesRuleCodeChangeRootCause) == "{}" { // empty struct
				obj.DeploymentGatesRuleCodeChangeRootCause = nil
			} else {
				match++
			}
		} else {
			obj.DeploymentGatesRuleCodeChangeRootCause = nil
		}
	} else {
		obj.DeploymentGatesRuleCodeChangeRootCause = nil
	}

	// try to unmarshal data into DeploymentGatesRuleInfraRootCause
	err = datadog.Unmarshal(data, &obj.DeploymentGatesRuleInfraRootCause)
	if err == nil {
		if obj.DeploymentGatesRuleInfraRootCause != nil && obj.DeploymentGatesRuleInfraRootCause.UnparsedObject == nil {
			jsonDeploymentGatesRuleInfraRootCause, _ := datadog.Marshal(obj.DeploymentGatesRuleInfraRootCause)
			if string(jsonDeploymentGatesRuleInfraRootCause) == "{}" { // empty struct
				obj.DeploymentGatesRuleInfraRootCause = nil
			} else {
				match++
			}
		} else {
			obj.DeploymentGatesRuleInfraRootCause = nil
		}
	} else {
		obj.DeploymentGatesRuleInfraRootCause = nil
	}

	// try to unmarshal data into DeploymentGatesRuleServiceRootCause
	err = datadog.Unmarshal(data, &obj.DeploymentGatesRuleServiceRootCause)
	if err == nil {
		if obj.DeploymentGatesRuleServiceRootCause != nil && obj.DeploymentGatesRuleServiceRootCause.UnparsedObject == nil {
			jsonDeploymentGatesRuleServiceRootCause, _ := datadog.Marshal(obj.DeploymentGatesRuleServiceRootCause)
			if string(jsonDeploymentGatesRuleServiceRootCause) == "{}" { // empty struct
				obj.DeploymentGatesRuleServiceRootCause = nil
			} else {
				match++
			}
		} else {
			obj.DeploymentGatesRuleServiceRootCause = nil
		}
	} else {
		obj.DeploymentGatesRuleServiceRootCause = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.DeploymentGatesRuleCodeChangeRootCause = nil
		obj.DeploymentGatesRuleInfraRootCause = nil
		obj.DeploymentGatesRuleServiceRootCause = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj DeploymentGatesRuleRootCause) MarshalJSON() ([]byte, error) {
	if obj.DeploymentGatesRuleCodeChangeRootCause != nil {
		return datadog.Marshal(&obj.DeploymentGatesRuleCodeChangeRootCause)
	}

	if obj.DeploymentGatesRuleInfraRootCause != nil {
		return datadog.Marshal(&obj.DeploymentGatesRuleInfraRootCause)
	}

	if obj.DeploymentGatesRuleServiceRootCause != nil {
		return datadog.Marshal(&obj.DeploymentGatesRuleServiceRootCause)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *DeploymentGatesRuleRootCause) GetActualInstance() interface{} {
	if obj.DeploymentGatesRuleCodeChangeRootCause != nil {
		return obj.DeploymentGatesRuleCodeChangeRootCause
	}

	if obj.DeploymentGatesRuleInfraRootCause != nil {
		return obj.DeploymentGatesRuleInfraRootCause
	}

	if obj.DeploymentGatesRuleServiceRootCause != nil {
		return obj.DeploymentGatesRuleServiceRootCause
	}

	// all schemas are nil
	return nil
}
