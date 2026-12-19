// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineDatabaseSourceEngineAuthCredential - Azure credential used to get Microsoft Entra ID tokens. Required when `strategy` is `entra_id`, and not allowed when `strategy` is `sql`. The `azure_credential_kind` field selects the credential type.
type ObservabilityPipelineDatabaseSourceEngineAuthCredential struct {
	ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli          *ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli
	ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret      *ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret
	ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate *ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate
	ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity   *ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity
	ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion   *ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion
	ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity  *ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCliAsObservabilityPipelineDatabaseSourceEngineAuthCredential is a convenience function that returns ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli wrapped in ObservabilityPipelineDatabaseSourceEngineAuthCredential.
func ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCliAsObservabilityPipelineDatabaseSourceEngineAuthCredential(v *ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli) ObservabilityPipelineDatabaseSourceEngineAuthCredential {
	return ObservabilityPipelineDatabaseSourceEngineAuthCredential{ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli: v}
}

// ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecretAsObservabilityPipelineDatabaseSourceEngineAuthCredential is a convenience function that returns ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret wrapped in ObservabilityPipelineDatabaseSourceEngineAuthCredential.
func ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecretAsObservabilityPipelineDatabaseSourceEngineAuthCredential(v *ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret) ObservabilityPipelineDatabaseSourceEngineAuthCredential {
	return ObservabilityPipelineDatabaseSourceEngineAuthCredential{ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret: v}
}

// ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificateAsObservabilityPipelineDatabaseSourceEngineAuthCredential is a convenience function that returns ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate wrapped in ObservabilityPipelineDatabaseSourceEngineAuthCredential.
func ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificateAsObservabilityPipelineDatabaseSourceEngineAuthCredential(v *ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate) ObservabilityPipelineDatabaseSourceEngineAuthCredential {
	return ObservabilityPipelineDatabaseSourceEngineAuthCredential{ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate: v}
}

// ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentityAsObservabilityPipelineDatabaseSourceEngineAuthCredential is a convenience function that returns ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity wrapped in ObservabilityPipelineDatabaseSourceEngineAuthCredential.
func ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentityAsObservabilityPipelineDatabaseSourceEngineAuthCredential(v *ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity) ObservabilityPipelineDatabaseSourceEngineAuthCredential {
	return ObservabilityPipelineDatabaseSourceEngineAuthCredential{ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity: v}
}

// ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertionAsObservabilityPipelineDatabaseSourceEngineAuthCredential is a convenience function that returns ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion wrapped in ObservabilityPipelineDatabaseSourceEngineAuthCredential.
func ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertionAsObservabilityPipelineDatabaseSourceEngineAuthCredential(v *ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion) ObservabilityPipelineDatabaseSourceEngineAuthCredential {
	return ObservabilityPipelineDatabaseSourceEngineAuthCredential{ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion: v}
}

// ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentityAsObservabilityPipelineDatabaseSourceEngineAuthCredential is a convenience function that returns ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity wrapped in ObservabilityPipelineDatabaseSourceEngineAuthCredential.
func ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentityAsObservabilityPipelineDatabaseSourceEngineAuthCredential(v *ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity) ObservabilityPipelineDatabaseSourceEngineAuthCredential {
	return ObservabilityPipelineDatabaseSourceEngineAuthCredential{ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ObservabilityPipelineDatabaseSourceEngineAuthCredential) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli
	err = datadog.Unmarshal(data, &obj.ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli)
	if err == nil {
		if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli != nil && obj.ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli.UnparsedObject == nil {
			jsonObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli, _ := datadog.Marshal(obj.ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli)
			if string(jsonObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli) == "{}" { // empty struct
				obj.ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli = nil
			} else {
				match++
			}
		} else {
			obj.ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli = nil
		}
	} else {
		obj.ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli = nil
	}

	// try to unmarshal data into ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret
	err = datadog.Unmarshal(data, &obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret)
	if err == nil {
		if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret != nil && obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret.UnparsedObject == nil {
			jsonObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret, _ := datadog.Marshal(obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret)
			if string(jsonObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret) == "{}" { // empty struct
				obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret = nil
			} else {
				match++
			}
		} else {
			obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret = nil
		}
	} else {
		obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret = nil
	}

	// try to unmarshal data into ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate
	err = datadog.Unmarshal(data, &obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate)
	if err == nil {
		if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate != nil && obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate.UnparsedObject == nil {
			jsonObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate, _ := datadog.Marshal(obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate)
			if string(jsonObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate) == "{}" { // empty struct
				obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate = nil
			} else {
				match++
			}
		} else {
			obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate = nil
		}
	} else {
		obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate = nil
	}

	// try to unmarshal data into ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity
	err = datadog.Unmarshal(data, &obj.ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity)
	if err == nil {
		if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity != nil && obj.ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity.UnparsedObject == nil {
			jsonObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity, _ := datadog.Marshal(obj.ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity)
			if string(jsonObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity) == "{}" { // empty struct
				obj.ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity = nil
			} else {
				match++
			}
		} else {
			obj.ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity = nil
		}
	} else {
		obj.ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity = nil
	}

	// try to unmarshal data into ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion
	err = datadog.Unmarshal(data, &obj.ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion)
	if err == nil {
		if obj.ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion != nil && obj.ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion.UnparsedObject == nil {
			jsonObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion, _ := datadog.Marshal(obj.ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion)
			if string(jsonObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion) == "{}" { // empty struct
				obj.ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion = nil
			} else {
				match++
			}
		} else {
			obj.ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion = nil
		}
	} else {
		obj.ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion = nil
	}

	// try to unmarshal data into ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity
	err = datadog.Unmarshal(data, &obj.ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity)
	if err == nil {
		if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity != nil && obj.ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity.UnparsedObject == nil {
			jsonObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity, _ := datadog.Marshal(obj.ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity)
			if string(jsonObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity) == "{}" { // empty struct
				obj.ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity = nil
			} else {
				match++
			}
		} else {
			obj.ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity = nil
		}
	} else {
		obj.ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli = nil
		obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret = nil
		obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate = nil
		obj.ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity = nil
		obj.ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion = nil
		obj.ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ObservabilityPipelineDatabaseSourceEngineAuthCredential) MarshalJSON() ([]byte, error) {
	if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli != nil {
		return datadog.Marshal(&obj.ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli)
	}

	if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret != nil {
		return datadog.Marshal(&obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret)
	}

	if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate != nil {
		return datadog.Marshal(&obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate)
	}

	if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity != nil {
		return datadog.Marshal(&obj.ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity)
	}

	if obj.ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion != nil {
		return datadog.Marshal(&obj.ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion)
	}

	if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity != nil {
		return datadog.Marshal(&obj.ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ObservabilityPipelineDatabaseSourceEngineAuthCredential) GetActualInstance() interface{} {
	if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli != nil {
		return obj.ObservabilityPipelineAzureDataExplorerDestinationAuthAzureCli
	}

	if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret != nil {
		return obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientSecret
	}

	if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate != nil {
		return obj.ObservabilityPipelineAzureDataExplorerDestinationAuthClientCertificate
	}

	if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity != nil {
		return obj.ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity
	}

	if obj.ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion != nil {
		return obj.ObservabilityPipelineAzureDataExplorerManagedIdentityClientAssertion
	}

	if obj.ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity != nil {
		return obj.ObservabilityPipelineAzureDataExplorerDestinationAuthWorkloadIdentity
	}

	// all schemas are nil
	return nil
}
