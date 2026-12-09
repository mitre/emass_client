# ContainerScanRequestPostBodyItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ContainerId** | **string** | [Required] Unique identifier of the container | 
**ContainerName** | **string** | [Required] Friendly name of the container | 
**Time** | **int64** | [Required] Datetime of scan/result. Unix date format | 
**PodName** | Pointer to **string** | [Optional] Name of pod (e.g. Kubernetes pod) | [optional] 
**PodIp** | Pointer to **string** | [Optional] IP address of pod | [optional] 
**Namespace** | Pointer to **string** | [Optional] Namespace of container in container orchestration (e.g. Kubernetes namespace) | [optional] 
**Tags** | Pointer to [**CloudResourcesRequestPostBodyItemTags**](CloudResourcesRequestPostBodyItemTags.md) |  | [optional] 
**Benchmarks** | Pointer to [**[]ContainerScanRequestPostBodyItemBenchmarksInner**](ContainerScanRequestPostBodyItemBenchmarksInner.md) |  | [optional] 

## Methods

### NewContainerScanRequestPostBodyItem

`func NewContainerScanRequestPostBodyItem(containerId string, containerName string, time int64, ) *ContainerScanRequestPostBodyItem`

NewContainerScanRequestPostBodyItem instantiates a new ContainerScanRequestPostBodyItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerScanRequestPostBodyItemWithDefaults

`func NewContainerScanRequestPostBodyItemWithDefaults() *ContainerScanRequestPostBodyItem`

NewContainerScanRequestPostBodyItemWithDefaults instantiates a new ContainerScanRequestPostBodyItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContainerId

`func (o *ContainerScanRequestPostBodyItem) GetContainerId() string`

GetContainerId returns the ContainerId field if non-nil, zero value otherwise.

### GetContainerIdOk

`func (o *ContainerScanRequestPostBodyItem) GetContainerIdOk() (*string, bool)`

GetContainerIdOk returns a tuple with the ContainerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainerId

`func (o *ContainerScanRequestPostBodyItem) SetContainerId(v string)`

SetContainerId sets ContainerId field to given value.


### GetContainerName

`func (o *ContainerScanRequestPostBodyItem) GetContainerName() string`

GetContainerName returns the ContainerName field if non-nil, zero value otherwise.

### GetContainerNameOk

`func (o *ContainerScanRequestPostBodyItem) GetContainerNameOk() (*string, bool)`

GetContainerNameOk returns a tuple with the ContainerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainerName

`func (o *ContainerScanRequestPostBodyItem) SetContainerName(v string)`

SetContainerName sets ContainerName field to given value.


### GetTime

`func (o *ContainerScanRequestPostBodyItem) GetTime() int64`

GetTime returns the Time field if non-nil, zero value otherwise.

### GetTimeOk

`func (o *ContainerScanRequestPostBodyItem) GetTimeOk() (*int64, bool)`

GetTimeOk returns a tuple with the Time field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTime

`func (o *ContainerScanRequestPostBodyItem) SetTime(v int64)`

SetTime sets Time field to given value.


### GetPodName

`func (o *ContainerScanRequestPostBodyItem) GetPodName() string`

GetPodName returns the PodName field if non-nil, zero value otherwise.

### GetPodNameOk

`func (o *ContainerScanRequestPostBodyItem) GetPodNameOk() (*string, bool)`

GetPodNameOk returns a tuple with the PodName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPodName

`func (o *ContainerScanRequestPostBodyItem) SetPodName(v string)`

SetPodName sets PodName field to given value.

### HasPodName

`func (o *ContainerScanRequestPostBodyItem) HasPodName() bool`

HasPodName returns a boolean if a field has been set.

### GetPodIp

`func (o *ContainerScanRequestPostBodyItem) GetPodIp() string`

GetPodIp returns the PodIp field if non-nil, zero value otherwise.

### GetPodIpOk

`func (o *ContainerScanRequestPostBodyItem) GetPodIpOk() (*string, bool)`

GetPodIpOk returns a tuple with the PodIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPodIp

`func (o *ContainerScanRequestPostBodyItem) SetPodIp(v string)`

SetPodIp sets PodIp field to given value.

### HasPodIp

`func (o *ContainerScanRequestPostBodyItem) HasPodIp() bool`

HasPodIp returns a boolean if a field has been set.

### GetNamespace

`func (o *ContainerScanRequestPostBodyItem) GetNamespace() string`

GetNamespace returns the Namespace field if non-nil, zero value otherwise.

### GetNamespaceOk

`func (o *ContainerScanRequestPostBodyItem) GetNamespaceOk() (*string, bool)`

GetNamespaceOk returns a tuple with the Namespace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNamespace

`func (o *ContainerScanRequestPostBodyItem) SetNamespace(v string)`

SetNamespace sets Namespace field to given value.

### HasNamespace

`func (o *ContainerScanRequestPostBodyItem) HasNamespace() bool`

HasNamespace returns a boolean if a field has been set.

### GetTags

`func (o *ContainerScanRequestPostBodyItem) GetTags() CloudResourcesRequestPostBodyItemTags`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ContainerScanRequestPostBodyItem) GetTagsOk() (*CloudResourcesRequestPostBodyItemTags, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ContainerScanRequestPostBodyItem) SetTags(v CloudResourcesRequestPostBodyItemTags)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ContainerScanRequestPostBodyItem) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetBenchmarks

`func (o *ContainerScanRequestPostBodyItem) GetBenchmarks() []ContainerScanRequestPostBodyItemBenchmarksInner`

GetBenchmarks returns the Benchmarks field if non-nil, zero value otherwise.

### GetBenchmarksOk

`func (o *ContainerScanRequestPostBodyItem) GetBenchmarksOk() (*[]ContainerScanRequestPostBodyItemBenchmarksInner, bool)`

GetBenchmarksOk returns a tuple with the Benchmarks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBenchmarks

`func (o *ContainerScanRequestPostBodyItem) SetBenchmarks(v []ContainerScanRequestPostBodyItemBenchmarksInner)`

SetBenchmarks sets Benchmarks field to given value.

### HasBenchmarks

`func (o *ContainerScanRequestPostBodyItem) HasBenchmarks() bool`

HasBenchmarks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


