# TokenMintRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**To** | **string** | wallet address or userId mapped on server | 
**Amount** | **float32** |  | 
**Reason** | Pointer to **string** |  | [optional] 

## Methods

### NewTokenMintRequest

`func NewTokenMintRequest(to string, amount float32, ) *TokenMintRequest`

NewTokenMintRequest instantiates a new TokenMintRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTokenMintRequestWithDefaults

`func NewTokenMintRequestWithDefaults() *TokenMintRequest`

NewTokenMintRequestWithDefaults instantiates a new TokenMintRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTo

`func (o *TokenMintRequest) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *TokenMintRequest) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *TokenMintRequest) SetTo(v string)`

SetTo sets To field to given value.


### GetAmount

`func (o *TokenMintRequest) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *TokenMintRequest) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *TokenMintRequest) SetAmount(v float32)`

SetAmount sets Amount field to given value.


### GetReason

`func (o *TokenMintRequest) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *TokenMintRequest) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *TokenMintRequest) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *TokenMintRequest) HasReason() bool`

HasReason returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


