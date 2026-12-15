// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package oidcauth

import oidctoken "github.com/DataDog/datadog-api-client-go/packages/core/auth/oidc/token"

// WithTokenFile reads the workload token from path on every exchange, so rotated files are picked up.
func WithTokenFile(path string) Option {
	return withTokenOption(oidctoken.WithTokenFile(path))
}

// WithTokenEnv reads the workload token from the named environment variable on every exchange.
func WithTokenEnv(name string) Option {
	return withTokenOption(oidctoken.WithTokenEnv(name))
}
