// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"

	client "github.com/DataDog/datadog-api-client-go/packages/feature-flags"
)

var userAgent = datadog.PackageUserAgent("feature-flags", client.Version)

var operationServers = map[string]datadog.ServerConfigurations{}
