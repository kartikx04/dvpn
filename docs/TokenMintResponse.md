# TokenMintResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Minted** | Pointer to **bool** |  | [optional] 
**TxHash** | Pointer to **string** |  | [optional] 

## Methods

### NewTokenMintResponse

`func NewTokenMintResponse() *TokenMintResponse`

NewTokenMintResponse instantiates a new TokenMintResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTokenMintResponseWithDefaults

`func NewTokenMintResponseWithDefaults() *TokenMintResponse`

NewTokenMintResponseWithDefaults instantiates a new TokenMintResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMinted

`func (o *TokenMintResponse) GetMinted() bool`

GetMinted returns the Minted field if non-nil, zero value otherwise.

### GetMintedOk

`func (o *TokenMintResponse) GetMintedOk() (*bool, bool)`

GetMintedOk returns a tuple with the Minted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinted

`func (o *TokenMintResponse) SetMinted(v bool)`

SetMinted sets Minted field to given value.

### HasMinted

`func (o *TokenMintResponse) HasMinted() bool`

HasMinted returns a boolean if a field has been set.

### GetTxHash

`func (o *TokenMintResponse) GetTxHash() string`

GetTxHash returns the TxHash field if non-nil, zero value otherwise.

### GetTxHashOk

`func (o *TokenMintResponse) GetTxHashOk() (*string, bool)`

GetTxHashOk returns a tuple with the TxHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxHash

`func (o *TokenMintResponse) SetTxHash(v string)`

SetTxHash sets TxHash field to given value.

### HasTxHash

`func (o *TokenMintResponse) HasTxHash() bool`

HasTxHash returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


