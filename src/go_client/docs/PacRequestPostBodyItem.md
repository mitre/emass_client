# PacRequestPostBodyItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Workflow** | **string** | [Required] The PAC workflow | 
**Name** | **string** | [Required] Package name. 100 Characters. | 
**Comments** | **string** | [Required] Character Limit &#x3D; 4,000. | 

## Methods

### NewPacRequestPostBodyItem

`func NewPacRequestPostBodyItem(workflow string, name string, comments string, ) *PacRequestPostBodyItem`

NewPacRequestPostBodyItem instantiates a new PacRequestPostBodyItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPacRequestPostBodyItemWithDefaults

`func NewPacRequestPostBodyItemWithDefaults() *PacRequestPostBodyItem`

NewPacRequestPostBodyItemWithDefaults instantiates a new PacRequestPostBodyItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetWorkflow

`func (o *PacRequestPostBodyItem) GetWorkflow() string`

GetWorkflow returns the Workflow field if non-nil, zero value otherwise.

### GetWorkflowOk

`func (o *PacRequestPostBodyItem) GetWorkflowOk() (*string, bool)`

GetWorkflowOk returns a tuple with the Workflow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkflow

`func (o *PacRequestPostBodyItem) SetWorkflow(v string)`

SetWorkflow sets Workflow field to given value.


### GetName

`func (o *PacRequestPostBodyItem) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PacRequestPostBodyItem) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PacRequestPostBodyItem) SetName(v string)`

SetName sets Name field to given value.


### GetComments

`func (o *PacRequestPostBodyItem) GetComments() string`

GetComments returns the Comments field if non-nil, zero value otherwise.

### GetCommentsOk

`func (o *PacRequestPostBodyItem) GetCommentsOk() (*string, bool)`

GetCommentsOk returns a tuple with the Comments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComments

`func (o *PacRequestPostBodyItem) SetComments(v string)`

SetComments sets Comments field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


