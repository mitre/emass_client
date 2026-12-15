# ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RuleId** | **string** | [Required] Identifier for the compliance result, vulnerability, etc. the result is for | 
**Status** | **string** | [Required] Benchmark result status | 
**LastSeen** | **int64** | Date last seen, Unix date format | 
**Message** | Pointer to **string** | [Optional] Comments for the result | [optional] 

## Methods

### NewContainerScanRequestPostBodyItemBenchmarksInnerResultsInner

`func NewContainerScanRequestPostBodyItemBenchmarksInnerResultsInner(ruleId string, status string, lastSeen int64, ) *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner`

NewContainerScanRequestPostBodyItemBenchmarksInnerResultsInner instantiates a new ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerScanRequestPostBodyItemBenchmarksInnerResultsInnerWithDefaults

`func NewContainerScanRequestPostBodyItemBenchmarksInnerResultsInnerWithDefaults() *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner`

NewContainerScanRequestPostBodyItemBenchmarksInnerResultsInnerWithDefaults instantiates a new ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.


### GetStatus

`func (o *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetLastSeen

`func (o *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner) GetLastSeen() int64`

GetLastSeen returns the LastSeen field if non-nil, zero value otherwise.

### GetLastSeenOk

`func (o *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner) GetLastSeenOk() (*int64, bool)`

GetLastSeenOk returns a tuple with the LastSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeen

`func (o *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner) SetLastSeen(v int64)`

SetLastSeen sets LastSeen field to given value.


### GetMessage

`func (o *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner) HasMessage() bool`

HasMessage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


