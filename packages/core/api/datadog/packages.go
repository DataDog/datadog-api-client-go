// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadog

import (
	"context"
)

// PackageUserAgent returns the User-Agent product token of a client package.
// Generated packages call this; it keeps backward compatibility within a core major and is not meant for direct use.
func PackageUserAgent(packageID, packageVersion string) string {
	return "datadog-api-client-go/" + packageID + "/" + packageVersion
}

// ServerURLWithDefaults returns a server URL given an endpoint, from OperationServers, then the package defaults, then Servers.
// A nil OperationServers sends every endpoint to Servers.
// Generated packages call this; it keeps backward compatibility within a core major and is not meant for direct use.
func (c *Configuration) ServerURLWithDefaults(ctx context.Context, endpoint string, defaults map[string]ServerConfigurations) (string, error) {
	sc, ok := defaults[endpoint]
	if _, overridden := c.OperationServers[endpoint]; !ok || overridden || c.OperationServers == nil {
		return c.ServerURLWithContext(ctx, endpoint)
	}

	if ctx == nil {
		return sc.URL(0, nil)
	}

	index, err := getServerOperationIndex(ctx, endpoint)
	if err != nil {
		return "", err
	}

	variables, err := getServerOperationVariables(ctx, endpoint)
	if err != nil {
		return "", err
	}

	return sc.URL(index, variables)
}
