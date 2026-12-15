// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"

	client "github.com/DataDog/datadog-api-client-go/packages/incident-response"
)

var userAgent = datadog.PackageUserAgent("incident-response", client.Version)

var operationServers = map[string]datadog.ServerConfigurations{
	"v2.OnCallPagingApi.AcknowledgeOnCallPage": {
		{
			URL:         "https://{site}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"site": {
					Description:  "The globally available endpoint for On-Call.",
					DefaultValue: "navy.oncall.datadoghq.com",
					EnumValues: []string{
						"lava.oncall.datadoghq.com",
						"saffron.oncall.datadoghq.com",
						"navy.oncall.datadoghq.com",
						"coral.oncall.datadoghq.com",
						"teal.oncall.datadoghq.com",
						"beige.oncall.datadoghq.eu",
						"scarlet.oncall.datadoghq.com",
					},
				},
			},
		},
		{
			URL:         "{protocol}://{name}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"name": {
					Description:  "The full DNS name of the On-Call paging endpoint.",
					DefaultValue: "navy.oncall.datadoghq.com",
					EnumValues: []string{
						"lava.oncall.datadoghq.com",
						"saffron.oncall.datadoghq.com",
						"navy.oncall.datadoghq.com",
						"coral.oncall.datadoghq.com",
						"teal.oncall.datadoghq.com",
						"beige.oncall.datadoghq.eu",
						"scarlet.oncall.datadoghq.com",
					},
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
					Description:  "The Datadog site where the On-Call paging endpoint is deployed.",
					DefaultValue: "datadoghq.com",
					EnumValues: []string{
						"datadoghq.com",
						"datadoghq.eu",
					},
				},
				"subdomain": {
					Description:  "The On-Call paging subdomain.",
					DefaultValue: "navy.oncall",
					EnumValues: []string{
						"lava.oncall",
						"saffron.oncall",
						"navy.oncall",
						"coral.oncall",
						"teal.oncall",
						"beige.oncall",
						"scarlet.oncall",
					},
				},
			},
		},
	},
	"v2.OnCallPagingApi.CreateOnCallPage": {
		{
			URL:         "https://{site}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"site": {
					Description:  "The globally available endpoint for On-Call.",
					DefaultValue: "navy.oncall.datadoghq.com",
					EnumValues: []string{
						"lava.oncall.datadoghq.com",
						"saffron.oncall.datadoghq.com",
						"navy.oncall.datadoghq.com",
						"coral.oncall.datadoghq.com",
						"teal.oncall.datadoghq.com",
						"beige.oncall.datadoghq.eu",
						"scarlet.oncall.datadoghq.com",
					},
				},
			},
		},
		{
			URL:         "{protocol}://{name}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"name": {
					Description:  "The full DNS name of the On-Call paging endpoint.",
					DefaultValue: "navy.oncall.datadoghq.com",
					EnumValues: []string{
						"lava.oncall.datadoghq.com",
						"saffron.oncall.datadoghq.com",
						"navy.oncall.datadoghq.com",
						"coral.oncall.datadoghq.com",
						"teal.oncall.datadoghq.com",
						"beige.oncall.datadoghq.eu",
						"scarlet.oncall.datadoghq.com",
					},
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
					Description:  "The Datadog site where the On-Call paging endpoint is deployed.",
					DefaultValue: "datadoghq.com",
					EnumValues: []string{
						"datadoghq.com",
						"datadoghq.eu",
					},
				},
				"subdomain": {
					Description:  "The On-Call paging subdomain.",
					DefaultValue: "navy.oncall",
					EnumValues: []string{
						"lava.oncall",
						"saffron.oncall",
						"navy.oncall",
						"coral.oncall",
						"teal.oncall",
						"beige.oncall",
						"scarlet.oncall",
					},
				},
			},
		},
	},
	"v2.OnCallPagingApi.EscalateOnCallPage": {
		{
			URL:         "https://{site}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"site": {
					Description:  "The globally available endpoint for On-Call.",
					DefaultValue: "navy.oncall.datadoghq.com",
					EnumValues: []string{
						"lava.oncall.datadoghq.com",
						"saffron.oncall.datadoghq.com",
						"navy.oncall.datadoghq.com",
						"coral.oncall.datadoghq.com",
						"teal.oncall.datadoghq.com",
						"beige.oncall.datadoghq.eu",
						"scarlet.oncall.datadoghq.com",
					},
				},
			},
		},
		{
			URL:         "{protocol}://{name}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"name": {
					Description:  "The full DNS name of the On-Call paging endpoint.",
					DefaultValue: "navy.oncall.datadoghq.com",
					EnumValues: []string{
						"lava.oncall.datadoghq.com",
						"saffron.oncall.datadoghq.com",
						"navy.oncall.datadoghq.com",
						"coral.oncall.datadoghq.com",
						"teal.oncall.datadoghq.com",
						"beige.oncall.datadoghq.eu",
						"scarlet.oncall.datadoghq.com",
					},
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
					Description:  "The Datadog site where the On-Call paging endpoint is deployed.",
					DefaultValue: "datadoghq.com",
					EnumValues: []string{
						"datadoghq.com",
						"datadoghq.eu",
					},
				},
				"subdomain": {
					Description:  "The On-Call paging subdomain.",
					DefaultValue: "navy.oncall",
					EnumValues: []string{
						"lava.oncall",
						"saffron.oncall",
						"navy.oncall",
						"coral.oncall",
						"teal.oncall",
						"beige.oncall",
						"scarlet.oncall",
					},
				},
			},
		},
	},
	"v2.OnCallPagingApi.RerouteOnCallPage": {
		{
			URL:         "https://{site}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"site": {
					Description:  "The globally available endpoint for On-Call.",
					DefaultValue: "navy.oncall.datadoghq.com",
					EnumValues: []string{
						"lava.oncall.datadoghq.com",
						"saffron.oncall.datadoghq.com",
						"navy.oncall.datadoghq.com",
						"coral.oncall.datadoghq.com",
						"teal.oncall.datadoghq.com",
						"beige.oncall.datadoghq.eu",
						"scarlet.oncall.datadoghq.com",
					},
				},
			},
		},
		{
			URL:         "{protocol}://{name}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"name": {
					Description:  "The full DNS name of the On-Call paging endpoint.",
					DefaultValue: "navy.oncall.datadoghq.com",
					EnumValues: []string{
						"lava.oncall.datadoghq.com",
						"saffron.oncall.datadoghq.com",
						"navy.oncall.datadoghq.com",
						"coral.oncall.datadoghq.com",
						"teal.oncall.datadoghq.com",
						"beige.oncall.datadoghq.eu",
						"scarlet.oncall.datadoghq.com",
					},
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
					Description:  "The Datadog site where the On-Call paging endpoint is deployed.",
					DefaultValue: "datadoghq.com",
					EnumValues: []string{
						"datadoghq.com",
						"datadoghq.eu",
					},
				},
				"subdomain": {
					Description:  "The On-Call paging subdomain.",
					DefaultValue: "navy.oncall",
					EnumValues: []string{
						"lava.oncall",
						"saffron.oncall",
						"navy.oncall",
						"coral.oncall",
						"teal.oncall",
						"beige.oncall",
						"scarlet.oncall",
					},
				},
			},
		},
	},
	"v2.OnCallPagingApi.ResolveOnCallPage": {
		{
			URL:         "https://{site}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"site": {
					Description:  "The globally available endpoint for On-Call.",
					DefaultValue: "navy.oncall.datadoghq.com",
					EnumValues: []string{
						"lava.oncall.datadoghq.com",
						"saffron.oncall.datadoghq.com",
						"navy.oncall.datadoghq.com",
						"coral.oncall.datadoghq.com",
						"teal.oncall.datadoghq.com",
						"beige.oncall.datadoghq.eu",
						"scarlet.oncall.datadoghq.com",
					},
				},
			},
		},
		{
			URL:         "{protocol}://{name}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"name": {
					Description:  "The full DNS name of the On-Call paging endpoint.",
					DefaultValue: "navy.oncall.datadoghq.com",
					EnumValues: []string{
						"lava.oncall.datadoghq.com",
						"saffron.oncall.datadoghq.com",
						"navy.oncall.datadoghq.com",
						"coral.oncall.datadoghq.com",
						"teal.oncall.datadoghq.com",
						"beige.oncall.datadoghq.eu",
						"scarlet.oncall.datadoghq.com",
					},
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
					Description:  "The Datadog site where the On-Call paging endpoint is deployed.",
					DefaultValue: "datadoghq.com",
					EnumValues: []string{
						"datadoghq.com",
						"datadoghq.eu",
					},
				},
				"subdomain": {
					Description:  "The On-Call paging subdomain.",
					DefaultValue: "navy.oncall",
					EnumValues: []string{
						"lava.oncall",
						"saffron.oncall",
						"navy.oncall",
						"coral.oncall",
						"teal.oncall",
						"beige.oncall",
						"scarlet.oncall",
					},
				},
			},
		},
	},
}
