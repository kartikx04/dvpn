# PeakInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IsPeak** | Pointer to **bool** |  | [optional] 
**PeakWindow** | Pointer to **string** | human-readable window or rule that triggered (e.g., \&quot;weekdays 18:00-23:00\&quot;) | [optional] 
**DemandRatio** | Pointer to **float32** | consumers / providers | [optional] 
**Multiplier** | Pointer to **float32** |  | [optional] 

## Methods

### NewPeakInfo

`func NewPeakInfo() *PeakInfo`

NewPeakInfo instantiates a new PeakInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPeakInfoWithDefaults

`func NewPeakInfoWithDefaults() *PeakInfo`

NewPeakInfoWithDefaults instantiates a new PeakInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIsPeak

`func (o *PeakInfo) GetIsPeak() bool`

GetIsPeak returns the IsPeak field if non-nil, zero value otherwise.

### GetIsPeakOk

`func (o *PeakInfo) GetIsPeakOk() (*bool, bool)`

GetIsPeakOk returns a tuple with the IsPeak field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPeak

`func (o *PeakInfo) SetIsPeak(v bool)`

SetIsPeak sets IsPeak field to given value.

### HasIsPeak

`func (o *PeakInfo) HasIsPeak() bool`

HasIsPeak returns a boolean if a field has been set.

### GetPeakWindow

`func (o *PeakInfo) GetPeakWindow() string`

GetPeakWindow returns the PeakWindow field if non-nil, zero value otherwise.

### GetPeakWindowOk

`func (o *PeakInfo) GetPeakWindowOk() (*string, bool)`

GetPeakWindowOk returns a tuple with the PeakWindow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeakWindow

`func (o *PeakInfo) SetPeakWindow(v string)`

SetPeakWindow sets PeakWindow field to given value.

### HasPeakWindow

`func (o *PeakInfo) HasPeakWindow() bool`

HasPeakWindow returns a boolean if a field has been set.

### GetDemandRatio

`func (o *PeakInfo) GetDemandRatio() float32`

GetDemandRatio returns the DemandRatio field if non-nil, zero value otherwise.

### GetDemandRatioOk

`func (o *PeakInfo) GetDemandRatioOk() (*float32, bool)`

GetDemandRatioOk returns a tuple with the DemandRatio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDemandRatio

`func (o *PeakInfo) SetDemandRatio(v float32)`

SetDemandRatio sets DemandRatio field to given value.

### HasDemandRatio

`func (o *PeakInfo) HasDemandRatio() bool`

HasDemandRatio returns a boolean if a field has been set.

### GetMultiplier

`func (o *PeakInfo) GetMultiplier() float32`

GetMultiplier returns the Multiplier field if non-nil, zero value otherwise.

### GetMultiplierOk

`func (o *PeakInfo) GetMultiplierOk() (*float32, bool)`

GetMultiplierOk returns a tuple with the Multiplier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMultiplier

`func (o *PeakInfo) SetMultiplier(v float32)`

SetMultiplier sets Multiplier field to given value.

### HasMultiplier

`func (o *PeakInfo) HasMultiplier() bool`

HasMultiplier returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


