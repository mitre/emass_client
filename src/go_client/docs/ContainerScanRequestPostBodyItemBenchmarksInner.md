# ContainerScanRequestPostBodyItemBenchmarksInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Benchmark** | **string** | [Required] Identifier of the benchmark/grouping of compliance results. (e.g. for STIG results, provide the benchmark id for the STIG technology) | 
**IsBaseline** | Pointer to **bool** | [Optional] True/false flag for providing results as baseline. If true, all existing compliance results for the provided benchmark within the container will be replaced by results in the current call | [optional] 
**Version** | Pointer to **NullableInt64** | [Optional] The benchmark version. | [optional] 
**Release** | Pointer to **NullableInt64** | [Optional] The benchmark release. | [optional] 
**Results** | Pointer to [**[]ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner**](ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner.md) |  | [optional] 

## Methods

### NewContainerScanRequestPostBodyItemBenchmarksInner

`func NewContainerScanRequestPostBodyItemBenchmarksInner(benchmark string, ) *ContainerScanRequestPostBodyItemBenchmarksInner`

NewContainerScanRequestPostBodyItemBenchmarksInner instantiates a new ContainerScanRequestPostBodyItemBenchmarksInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerScanRequestPostBodyItemBenchmarksInnerWithDefaults

`func NewContainerScanRequestPostBodyItemBenchmarksInnerWithDefaults() *ContainerScanRequestPostBodyItemBenchmarksInner`

NewContainerScanRequestPostBodyItemBenchmarksInnerWithDefaults instantiates a new ContainerScanRequestPostBodyItemBenchmarksInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBenchmark

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) GetBenchmark() string`

GetBenchmark returns the Benchmark field if non-nil, zero value otherwise.

### GetBenchmarkOk

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) GetBenchmarkOk() (*string, bool)`

GetBenchmarkOk returns a tuple with the Benchmark field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBenchmark

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) SetBenchmark(v string)`

SetBenchmark sets Benchmark field to given value.


### GetIsBaseline

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) GetIsBaseline() bool`

GetIsBaseline returns the IsBaseline field if non-nil, zero value otherwise.

### GetIsBaselineOk

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) GetIsBaselineOk() (*bool, bool)`

GetIsBaselineOk returns a tuple with the IsBaseline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsBaseline

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) SetIsBaseline(v bool)`

SetIsBaseline sets IsBaseline field to given value.

### HasIsBaseline

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) HasIsBaseline() bool`

HasIsBaseline returns a boolean if a field has been set.

### GetVersion

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) GetVersion() int64`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) GetVersionOk() (*int64, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) SetVersion(v int64)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### SetVersionNil

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) SetVersionNil(b bool)`

 SetVersionNil sets the value for Version to be an explicit nil

### UnsetVersion
`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) UnsetVersion()`

UnsetVersion ensures that no value is present for Version, not even an explicit nil
### GetRelease

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) GetRelease() int64`

GetRelease returns the Release field if non-nil, zero value otherwise.

### GetReleaseOk

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) GetReleaseOk() (*int64, bool)`

GetReleaseOk returns a tuple with the Release field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelease

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) SetRelease(v int64)`

SetRelease sets Release field to given value.

### HasRelease

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) HasRelease() bool`

HasRelease returns a boolean if a field has been set.

### SetReleaseNil

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) SetReleaseNil(b bool)`

 SetReleaseNil sets the value for Release to be an explicit nil

### UnsetRelease
`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) UnsetRelease()`

UnsetRelease ensures that no value is present for Release, not even an explicit nil
### GetResults

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) GetResults() []ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) GetResultsOk() (*[]ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) SetResults(v []ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner)`

SetResults sets Results field to given value.

### HasResults

`func (o *ContainerScanRequestPostBodyItemBenchmarksInner) HasResults() bool`

HasResults returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


