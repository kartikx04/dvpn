# \BandwidthAPI

All URIs are relative to *http://localhost:8080/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BandwidthAssignmentsAssignmentIdGet**](BandwidthAPI.md#BandwidthAssignmentsAssignmentIdGet) | **Get** /bandwidth/assignments/{assignmentId} | Get assignment details (providers assigned, total estimate)
[**BandwidthRequestPost**](BandwidthAPI.md#BandwidthRequestPost) | **Post** /bandwidth/request | User requests bandwidth (MB)
[**BandwidthUsageReportPost**](BandwidthAPI.md#BandwidthUsageReportPost) | **Post** /bandwidth/usage/report | Provider reports usage (signed receipt)



## BandwidthAssignmentsAssignmentIdGet

> BandwidthAssignment BandwidthAssignmentsAssignmentIdGet(ctx, assignmentId).Execute()

Get assignment details (providers assigned, total estimate)

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/kartikx04/dvpn/pkg/api/gen"
)

func main() {
	assignmentId := "assignmentId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BandwidthAPI.BandwidthAssignmentsAssignmentIdGet(context.Background(), assignmentId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BandwidthAPI.BandwidthAssignmentsAssignmentIdGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BandwidthAssignmentsAssignmentIdGet`: BandwidthAssignment
	fmt.Fprintf(os.Stdout, "Response from `BandwidthAPI.BandwidthAssignmentsAssignmentIdGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**assignmentId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiBandwidthAssignmentsAssignmentIdGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**BandwidthAssignment**](BandwidthAssignment.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BandwidthRequestPost

> BandwidthAssignment BandwidthRequestPost(ctx).BandwidthRequest(bandwidthRequest).Execute()

User requests bandwidth (MB)

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/kartikx04/dvpn/pkg/api/gen"
)

func main() {
	bandwidthRequest := *openapiclient.NewBandwidthRequest("UserId_example", float32(500)) // BandwidthRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BandwidthAPI.BandwidthRequestPost(context.Background()).BandwidthRequest(bandwidthRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BandwidthAPI.BandwidthRequestPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BandwidthRequestPost`: BandwidthAssignment
	fmt.Fprintf(os.Stdout, "Response from `BandwidthAPI.BandwidthRequestPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiBandwidthRequestPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **bandwidthRequest** | [**BandwidthRequest**](BandwidthRequest.md) |  | 

### Return type

[**BandwidthAssignment**](BandwidthAssignment.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BandwidthUsageReportPost

> UsageReportResponse BandwidthUsageReportPost(ctx).UsageReport(usageReport).Execute()

Provider reports usage (signed receipt)

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/kartikx04/dvpn/pkg/api/gen"
)

func main() {
	usageReport := *openapiclient.NewUsageReport("AssignmentId_example", "NodeId_example", "UserId_example", float32(120.5), time.Now(), time.Now(), "ReceiptSignature_example") // UsageReport | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BandwidthAPI.BandwidthUsageReportPost(context.Background()).UsageReport(usageReport).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BandwidthAPI.BandwidthUsageReportPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BandwidthUsageReportPost`: UsageReportResponse
	fmt.Fprintf(os.Stdout, "Response from `BandwidthAPI.BandwidthUsageReportPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiBandwidthUsageReportPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **usageReport** | [**UsageReport**](UsageReport.md) |  | 

### Return type

[**UsageReportResponse**](UsageReportResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

