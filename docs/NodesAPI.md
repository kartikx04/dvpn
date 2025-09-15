# \NodesAPI

All URIs are relative to *http://localhost:8080/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**NodesNodeIdGet**](NodesAPI.md#NodesNodeIdGet) | **Get** /nodes/{nodeId} | Get node info
[**NodesNodeIdStatusPost**](NodesAPI.md#NodesNodeIdStatusPost) | **Post** /nodes/{nodeId}/status | Update node status (available capacity, uptime)
[**NodesRegisterPost**](NodesAPI.md#NodesRegisterPost) | **Post** /nodes/register | Register a provider node



## NodesNodeIdGet

> NodeInfo NodesNodeIdGet(ctx, nodeId).Execute()

Get node info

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
	nodeId := "nodeId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NodesAPI.NodesNodeIdGet(context.Background(), nodeId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NodesAPI.NodesNodeIdGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `NodesNodeIdGet`: NodeInfo
	fmt.Fprintf(os.Stdout, "Response from `NodesAPI.NodesNodeIdGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**nodeId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiNodesNodeIdGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**NodeInfo**](NodeInfo.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## NodesNodeIdStatusPost

> NodesNodeIdStatusPost200Response NodesNodeIdStatusPost(ctx, nodeId).NodeStatusUpdate(nodeStatusUpdate).Execute()

Update node status (available capacity, uptime)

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
	nodeId := "nodeId_example" // string | 
	nodeStatusUpdate := *openapiclient.NewNodeStatusUpdate("NodeId_example", float32(123), float32(123)) // NodeStatusUpdate | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NodesAPI.NodesNodeIdStatusPost(context.Background(), nodeId).NodeStatusUpdate(nodeStatusUpdate).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NodesAPI.NodesNodeIdStatusPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `NodesNodeIdStatusPost`: NodesNodeIdStatusPost200Response
	fmt.Fprintf(os.Stdout, "Response from `NodesAPI.NodesNodeIdStatusPost`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**nodeId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiNodesNodeIdStatusPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **nodeStatusUpdate** | [**NodeStatusUpdate**](NodeStatusUpdate.md) |  | 

### Return type

[**NodesNodeIdStatusPost200Response**](NodesNodeIdStatusPost200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## NodesRegisterPost

> NodeRegisterResponse NodesRegisterPost(ctx).NodeRegisterRequest(nodeRegisterRequest).Execute()

Register a provider node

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
	nodeRegisterRequest := *openapiclient.NewNodeRegisterRequest("node_xyz_01", "/ip4/203.0.113.10/tcp/4001", "wgpubkey:AbC123...", float32(100)) // NodeRegisterRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NodesAPI.NodesRegisterPost(context.Background()).NodeRegisterRequest(nodeRegisterRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NodesAPI.NodesRegisterPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `NodesRegisterPost`: NodeRegisterResponse
	fmt.Fprintf(os.Stdout, "Response from `NodesAPI.NodesRegisterPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiNodesRegisterPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **nodeRegisterRequest** | [**NodeRegisterRequest**](NodeRegisterRequest.md) |  | 

### Return type

[**NodeRegisterResponse**](NodeRegisterResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

