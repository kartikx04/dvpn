# \ExternalAPI

All URIs are relative to *http://localhost:8080/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ExternalProvidersGet**](ExternalAPI.md#ExternalProvidersGet) | **Get** /external/providers | List configured external providers (third-party)
[**ExternalProvidersProviderIdBridgePost**](ExternalAPI.md#ExternalProvidersProviderIdBridgePost) | **Post** /external/providers/{providerId}/bridge | Request bridging capacity from external provider for an assignment



## ExternalProvidersGet

> []ExternalProvider ExternalProvidersGet(ctx).Execute()

List configured external providers (third-party)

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ExternalAPI.ExternalProvidersGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ExternalAPI.ExternalProvidersGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExternalProvidersGet`: []ExternalProvider
	fmt.Fprintf(os.Stdout, "Response from `ExternalAPI.ExternalProvidersGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiExternalProvidersGetRequest struct via the builder pattern


### Return type

[**[]ExternalProvider**](ExternalProvider.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ExternalProvidersProviderIdBridgePost

> ExternalProvidersProviderIdBridgePost200Response ExternalProvidersProviderIdBridgePost(ctx, providerId).ExternalBridgeRequest(externalBridgeRequest).Execute()

Request bridging capacity from external provider for an assignment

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
	providerId := "providerId_example" // string | 
	externalBridgeRequest := *openapiclient.NewExternalBridgeRequest("AssignmentId_example", "ProviderId_example", float32(123)) // ExternalBridgeRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ExternalAPI.ExternalProvidersProviderIdBridgePost(context.Background(), providerId).ExternalBridgeRequest(externalBridgeRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ExternalAPI.ExternalProvidersProviderIdBridgePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExternalProvidersProviderIdBridgePost`: ExternalProvidersProviderIdBridgePost200Response
	fmt.Fprintf(os.Stdout, "Response from `ExternalAPI.ExternalProvidersProviderIdBridgePost`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiExternalProvidersProviderIdBridgePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **externalBridgeRequest** | [**ExternalBridgeRequest**](ExternalBridgeRequest.md) |  | 

### Return type

[**ExternalProvidersProviderIdBridgePost200Response**](ExternalProvidersProviderIdBridgePost200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

