// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"

	client "github.com/DataDog/datadog-api-client-go/packages/product-analytics"
)

var userAgent = datadog.PackageUserAgent("product-analytics", client.Version)

var operationServers = map[string]datadog.ServerConfigurations{
	"v2.ProductAnalyticsApi.SubmitProductAnalyticsEvent": {
		{
			URL:         "https://{site}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"site": {
					Description:  "The intake domain for the regional site.",
					DefaultValue: "browser-intake-datadoghq.com",
					EnumValues: []string{
						"browser-intake-datadoghq.com",
						"browser-intake-us3-datadoghq.com",
						"browser-intake-us5-datadoghq.com",
						"browser-intake-ap1-datadoghq.com",
						"browser-intake-ap2-datadoghq.com",
						"browser-intake-uk1-datadoghq.com",
						"browser-intake-datadoghq.eu",
					},
				},
			},
		},
		{
			URL:         "{protocol}://{name}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"name": {
					Description:  "Full site DNS name.",
					DefaultValue: "browser-intake-datadoghq.com",
				},
				"protocol": {
					Description:  "The protocol for accessing the API.",
					DefaultValue: "https",
				},
			},
		},
		{
			URL:         "https://{subdomain}.{site}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"site": {
					Description:  "Any Datadog deployment.",
					DefaultValue: "datadoghq.com",
				},
				"subdomain": {
					Description:  "The subdomain where the API is deployed.",
					DefaultValue: "api",
				},
			},
		},
	},
}
