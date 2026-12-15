// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"

	client "github.com/DataDog/datadog-api-client-go/packages/events"
)

var userAgent = datadog.PackageUserAgent("events", client.Version)

var operationServers = map[string]datadog.ServerConfigurations{
	"v2.EventsApi.CreateEvent": {
		{
			URL:         "https://{subdomain}.{site}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"site": {
					Description:  "The regional site for customers.",
					DefaultValue: "datadoghq.com",
					EnumValues: []string{
						"datadoghq.com",
						"us3.datadoghq.com",
						"us5.datadoghq.com",
						"ap1.datadoghq.com",
						"ap2.datadoghq.com",
						"uk1.datadoghq.com",
						"datadoghq.eu",
						"ddog-gov.com",
						"us2.ddog-gov.com",
					},
				},
				"subdomain": {
					Description:  "The subdomain where the API is deployed.",
					DefaultValue: "event-management-intake",
				},
			},
		},
		{
			URL:         "{protocol}://{name}",
			Description: "No description provided",
			Variables: map[string]datadog.ServerVariable{
				"name": {
					Description:  "Full site DNS name.",
					DefaultValue: "event-management-intake.datadoghq.com",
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
					DefaultValue: "event-management-intake",
				},
			},
		},
	},
}
