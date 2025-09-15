package node

import openapi "github.com/kartikx04/dvpn/pkg/api/gen"

// Aliases for all node-related structs from gen folder
type NodeInfo = openapi.NodeInfo
type NodeRegisterRequest = openapi.NodeRegisterRequest
type NodeRegisterResponse = openapi.NodeRegisterResponse
type NodeStatusUpdate = openapi.NodeStatusUpdate
type PeakInfo = openapi.PeakInfo
type AssignedProvider = openapi.AssignedProvider

type BandwidthRequest = openapi.BandwidthRequest
type BandwidthAssignment = openapi.BandwidthAssignment
type UsageReport = openapi.UsageReport
type UsageReportResponse = openapi.UsageReportResponse
type BandwidthRequestPost402Response = openapi.BandwidthRequestPost402Response

type ExternalProvider = openapi.ExternalProvider
type ExternalBridgeRequest = openapi.ExternalBridgeRequest
type ExternalProvidersProviderIdBridgePost200Response = openapi.ExternalProvidersProviderIdBridgePost200Response
