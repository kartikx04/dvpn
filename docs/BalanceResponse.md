# BalanceResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UserId** | Pointer to **string** |  | [optional] 
**WalletAddress** | Pointer to **string** |  | [optional] 
**TokenBalance** | Pointer to **float32** |  | [optional] 

## Methods

### NewBalanceResponse

`func NewBalanceResponse() *BalanceResponse`

NewBalanceResponse instantiates a new BalanceResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBalanceResponseWithDefaults

`func NewBalanceResponseWithDefaults() *BalanceResponse`

NewBalanceResponseWithDefaults instantiates a new BalanceResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUserId

`func (o *BalanceResponse) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *BalanceResponse) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *BalanceResponse) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *BalanceResponse) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### GetWalletAddress

`func (o *BalanceResponse) GetWalletAddress() string`

GetWalletAddress returns the WalletAddress field if non-nil, zero value otherwise.

### GetWalletAddressOk

`func (o *BalanceResponse) GetWalletAddressOk() (*string, bool)`

GetWalletAddressOk returns a tuple with the WalletAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWalletAddress

`func (o *BalanceResponse) SetWalletAddress(v string)`

SetWalletAddress sets WalletAddress field to given value.

### HasWalletAddress

`func (o *BalanceResponse) HasWalletAddress() bool`

HasWalletAddress returns a boolean if a field has been set.

### GetTokenBalance

`func (o *BalanceResponse) GetTokenBalance() float32`

GetTokenBalance returns the TokenBalance field if non-nil, zero value otherwise.

### GetTokenBalanceOk

`func (o *BalanceResponse) GetTokenBalanceOk() (*float32, bool)`

GetTokenBalanceOk returns a tuple with the TokenBalance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenBalance

`func (o *BalanceResponse) SetTokenBalance(v float32)`

SetTokenBalance sets TokenBalance field to given value.

### HasTokenBalance

`func (o *BalanceResponse) HasTokenBalance() bool`

HasTokenBalance returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


