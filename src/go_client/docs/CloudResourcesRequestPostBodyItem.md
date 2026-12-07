# CloudResourcesRequestPostBodyItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Provider** | **string** | [Required] Cloud service provider name | 
**ResourceId** | **string** | [Required] Unique identifier/resource namespace for policy compliance result | 
**ResourceName** | **string** | [Required] Friendly name of Cloud resource | 
**ResourceType** | **string** | [Required] Type of Cloud resource | 
**InitiatedBy** | Pointer to **string** | [Optional] Email of POC | [optional] 
**CspAccountId** | Pointer to **string** | [Optional] System/owner&#39;s CSP account ID/number | [optional] 
**CspRegion** | Pointer to **string** | [Optional] CSP region of system | [optional] 
**IsBaseline** | Pointer to **bool** | [Optional] True/false flag for providing results as baseline. If true, all existing compliance results for the resourceId will be replaced by results in the current call | [optional] 
**Tags** | Pointer to [**CloudResourcesRequestPostBodyItemTags**](CloudResourcesRequestPostBodyItemTags.md) |  | [optional] 
**ComplianceResults** | Pointer to [**[]CloudResourcesRequestPostBodyItemComplianceResultsInner**](CloudResourcesRequestPostBodyItemComplianceResultsInner.md) |  | [optional] 

## Methods

### NewCloudResourcesRequestPostBodyItem

`func NewCloudResourcesRequestPostBodyItem(provider string, resourceId string, resourceName string, resourceType string, ) *CloudResourcesRequestPostBodyItem`

NewCloudResourcesRequestPostBodyItem instantiates a new CloudResourcesRequestPostBodyItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudResourcesRequestPostBodyItemWithDefaults

`func NewCloudResourcesRequestPostBodyItemWithDefaults() *CloudResourcesRequestPostBodyItem`

NewCloudResourcesRequestPostBodyItemWithDefaults instantiates a new CloudResourcesRequestPostBodyItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProvider

`func (o *CloudResourcesRequestPostBodyItem) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *CloudResourcesRequestPostBodyItem) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *CloudResourcesRequestPostBodyItem) SetProvider(v string)`

SetProvider sets Provider field to given value.


### GetResourceId

`func (o *CloudResourcesRequestPostBodyItem) GetResourceId() string`

GetResourceId returns the ResourceId field if non-nil, zero value otherwise.

### GetResourceIdOk

`func (o *CloudResourcesRequestPostBodyItem) GetResourceIdOk() (*string, bool)`

GetResourceIdOk returns a tuple with the ResourceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceId

`func (o *CloudResourcesRequestPostBodyItem) SetResourceId(v string)`

SetResourceId sets ResourceId field to given value.


### GetResourceName

`func (o *CloudResourcesRequestPostBodyItem) GetResourceName() string`

GetResourceName returns the ResourceName field if non-nil, zero value otherwise.

### GetResourceNameOk

`func (o *CloudResourcesRequestPostBodyItem) GetResourceNameOk() (*string, bool)`

GetResourceNameOk returns a tuple with the ResourceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceName

`func (o *CloudResourcesRequestPostBodyItem) SetResourceName(v string)`

SetResourceName sets ResourceName field to given value.


### GetResourceType

`func (o *CloudResourcesRequestPostBodyItem) GetResourceType() string`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *CloudResourcesRequestPostBodyItem) GetResourceTypeOk() (*string, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *CloudResourcesRequestPostBodyItem) SetResourceType(v string)`

SetResourceType sets ResourceType field to given value.


### GetInitiatedBy

`func (o *CloudResourcesRequestPostBodyItem) GetInitiatedBy() string`

GetInitiatedBy returns the InitiatedBy field if non-nil, zero value otherwise.

### GetInitiatedByOk

`func (o *CloudResourcesRequestPostBodyItem) GetInitiatedByOk() (*string, bool)`

GetInitiatedByOk returns a tuple with the InitiatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInitiatedBy

`func (o *CloudResourcesRequestPostBodyItem) SetInitiatedBy(v string)`

SetInitiatedBy sets InitiatedBy field to given value.

### HasInitiatedBy

`func (o *CloudResourcesRequestPostBodyItem) HasInitiatedBy() bool`

HasInitiatedBy returns a boolean if a field has been set.

### GetCspAccountId

`func (o *CloudResourcesRequestPostBodyItem) GetCspAccountId() string`

GetCspAccountId returns the CspAccountId field if non-nil, zero value otherwise.

### GetCspAccountIdOk

`func (o *CloudResourcesRequestPostBodyItem) GetCspAccountIdOk() (*string, bool)`

GetCspAccountIdOk returns a tuple with the CspAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCspAccountId

`func (o *CloudResourcesRequestPostBodyItem) SetCspAccountId(v string)`

SetCspAccountId sets CspAccountId field to given value.

### HasCspAccountId

`func (o *CloudResourcesRequestPostBodyItem) HasCspAccountId() bool`

HasCspAccountId returns a boolean if a field has been set.

### GetCspRegion

`func (o *CloudResourcesRequestPostBodyItem) GetCspRegion() string`

GetCspRegion returns the CspRegion field if non-nil, zero value otherwise.

### GetCspRegionOk

`func (o *CloudResourcesRequestPostBodyItem) GetCspRegionOk() (*string, bool)`

GetCspRegionOk returns a tuple with the CspRegion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCspRegion

`func (o *CloudResourcesRequestPostBodyItem) SetCspRegion(v string)`

SetCspRegion sets CspRegion field to given value.

### HasCspRegion

`func (o *CloudResourcesRequestPostBodyItem) HasCspRegion() bool`

HasCspRegion returns a boolean if a field has been set.

### GetIsBaseline

`func (o *CloudResourcesRequestPostBodyItem) GetIsBaseline() bool`

GetIsBaseline returns the IsBaseline field if non-nil, zero value otherwise.

### GetIsBaselineOk

`func (o *CloudResourcesRequestPostBodyItem) GetIsBaselineOk() (*bool, bool)`

GetIsBaselineOk returns a tuple with the IsBaseline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsBaseline

`func (o *CloudResourcesRequestPostBodyItem) SetIsBaseline(v bool)`

SetIsBaseline sets IsBaseline field to given value.

### HasIsBaseline

`func (o *CloudResourcesRequestPostBodyItem) HasIsBaseline() bool`

HasIsBaseline returns a boolean if a field has been set.

### GetTags

`func (o *CloudResourcesRequestPostBodyItem) GetTags() CloudResourcesRequestPostBodyItemTags`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CloudResourcesRequestPostBodyItem) GetTagsOk() (*CloudResourcesRequestPostBodyItemTags, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CloudResourcesRequestPostBodyItem) SetTags(v CloudResourcesRequestPostBodyItemTags)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CloudResourcesRequestPostBodyItem) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetComplianceResults

`func (o *CloudResourcesRequestPostBodyItem) GetComplianceResults() []CloudResourcesRequestPostBodyItemComplianceResultsInner`

GetComplianceResults returns the ComplianceResults field if non-nil, zero value otherwise.

### GetComplianceResultsOk

`func (o *CloudResourcesRequestPostBodyItem) GetComplianceResultsOk() (*[]CloudResourcesRequestPostBodyItemComplianceResultsInner, bool)`

GetComplianceResultsOk returns a tuple with the ComplianceResults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplianceResults

`func (o *CloudResourcesRequestPostBodyItem) SetComplianceResults(v []CloudResourcesRequestPostBodyItemComplianceResultsInner)`

SetComplianceResults sets ComplianceResults field to given value.

### HasComplianceResults

`func (o *CloudResourcesRequestPostBodyItem) HasComplianceResults() bool`

HasComplianceResults returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


