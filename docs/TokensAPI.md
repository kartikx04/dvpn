# \TokensAPI

All URIs are relative to *http://localhost:8080/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PricingCurrentGet**](TokensAPI.md#PricingCurrentGet) | **Get** /pricing/current | Get current dynamic pricing &amp; peak info
[**TokensBalanceUserIdGet**](TokensAPI.md#TokensBalanceUserIdGet) | **Get** /tokens/balance/{userId} | Get token balance for a user
[**TokensMintPost**](TokensAPI.md#TokensMintPost) | **Post** /tokens/mint | Mint tokens to a wallet/user (admin)
[**TokensTransferPost**](TokensAPI.md#TokensTransferPost) | **Post** /tokens/transfer | Transfer tokens between users (on-chain or internal)



## PricingCurrentGet

> PricingCurrentGet200Response PricingCurrentGet(ctx).Execute()

Get current dynamic pricing & peak info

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
	resp, r, err := apiClient.TokensAPI.PricingCurrentGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TokensAPI.PricingCurrentGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PricingCurrentGet`: PricingCurrentGet200Response
	fmt.Fprintf(os.Stdout, "Response from `TokensAPI.PricingCurrentGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiPricingCurrentGetRequest struct via the builder pattern


### Return type

[**PricingCurrentGet200Response**](PricingCurrentGet200Response.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TokensBalanceUserIdGet

> BalanceResponse TokensBalanceUserIdGet(ctx, userId).Execute()

Get token balance for a user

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
	userId := "userId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TokensAPI.TokensBalanceUserIdGet(context.Background(), userId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TokensAPI.TokensBalanceUserIdGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TokensBalanceUserIdGet`: BalanceResponse
	fmt.Fprintf(os.Stdout, "Response from `TokensAPI.TokensBalanceUserIdGet`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**userId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiTokensBalanceUserIdGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**BalanceResponse**](BalanceResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TokensMintPost

> TokenMintResponse TokensMintPost(ctx).TokenMintRequest(tokenMintRequest).Execute()

Mint tokens to a wallet/user (admin)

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
	tokenMintRequest := *openapiclient.NewTokenMintRequest("To_example", float32(1000)) // TokenMintRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TokensAPI.TokensMintPost(context.Background()).TokenMintRequest(tokenMintRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TokensAPI.TokensMintPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TokensMintPost`: TokenMintResponse
	fmt.Fprintf(os.Stdout, "Response from `TokensAPI.TokensMintPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTokensMintPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **tokenMintRequest** | [**TokenMintRequest**](TokenMintRequest.md) |  | 

### Return type

[**TokenMintResponse**](TokenMintResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TokensTransferPost

> TokenTransferResponse TokensTransferPost(ctx).TokenTransferRequest(tokenTransferRequest).Execute()

Transfer tokens between users (on-chain or internal)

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
	tokenTransferRequest := *openapiclient.NewTokenTransferRequest("From_example", "To_example", float32(10)) // TokenTransferRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TokensAPI.TokensTransferPost(context.Background()).TokenTransferRequest(tokenTransferRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TokensAPI.TokensTransferPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TokensTransferPost`: TokenTransferResponse
	fmt.Fprintf(os.Stdout, "Response from `TokensAPI.TokensTransferPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiTokensTransferPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **tokenTransferRequest** | [**TokenTransferRequest**](TokenTransferRequest.md) |  | 

### Return type

[**TokenTransferResponse**](TokenTransferResponse.md)

### Authorization

[bearerAuth](../README.md#bearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

