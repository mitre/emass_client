# WorkflowInstancesApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getSystemWorkflowInstances**](#getsystemworkflowinstances) | **GET** /api/workflows/instances | Get workflow instances in a site|
|[**getSystemWorkflowInstancesByWorkflowInstanceId**](#getsystemworkflowinstancesbyworkflowinstanceid) | **GET** /api/workflows/instances/{workflowInstanceId} | Get workflow instance by ID|

# **getSystemWorkflowInstances**
> WorkflowInstancesResponseGet getSystemWorkflowInstances()

View detailed information on all active and historical workflows filtered by provided parameters.

### Example

```typescript
import {
    WorkflowInstancesApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new WorkflowInstancesApi(configuration);

let includeComments: boolean; //**Include Comments**: If no value is specified, the default returns true to not include transition comments. Note: Corresponds to the Comments textbox that is required at most workflow transitions. Does not include other text input fields such as Terms / Conditions for Authorization.  (optional) (default to true)
let includeDecommissionSystems: boolean; //**Include Decommission Systems**: If no value is specified, the default returns false to exclude decommissioned systems.  (optional) (default to false)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0. **Note:** Pages contain 1000 workflow instances.  (optional) (default to 0)
let sinceDate: string; //**Date**: Filter on authorization/assessment date (Unix date format). Note: Filters off the lastEditedDate field. Note: The authorization/assessment decisions on completed workflows can be edited for up to 30 days after the initial decision is made.  (optional) (default to undefined)
let status: 'active' | 'inactive' | 'all'; //**Status**: Filter by status. If no value is specified, the default returns all to include both active and inactive workflows. Note: Any workflows at a current stage of Complete or Cancelled are inactive. Ongoing workflows currently at other stages are active.  (optional) (default to 'all')

const { status, data } = await apiInstance.getSystemWorkflowInstances(
    includeComments,
    includeDecommissionSystems,
    pageIndex,
    sinceDate,
    status
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **includeComments** | [**boolean**] | **Include Comments**: If no value is specified, the default returns true to not include transition comments. Note: Corresponds to the Comments textbox that is required at most workflow transitions. Does not include other text input fields such as Terms / Conditions for Authorization.  | (optional) defaults to true|
| **includeDecommissionSystems** | [**boolean**] | **Include Decommission Systems**: If no value is specified, the default returns false to exclude decommissioned systems.  | (optional) defaults to false|
| **pageIndex** | [**number**] | **Page Index**: If no value is specified, the default returns results from the first page with an index of 0. **Note:** Pages contain 1000 workflow instances.  | (optional) defaults to 0|
| **sinceDate** | [**string**] | **Date**: Filter on authorization/assessment date (Unix date format). Note: Filters off the lastEditedDate field. Note: The authorization/assessment decisions on completed workflows can be edited for up to 30 days after the initial decision is made.  | (optional) defaults to undefined|
| **status** | [**&#39;active&#39; | &#39;inactive&#39; | &#39;all&#39;**]**Array<&#39;active&#39; &#124; &#39;inactive&#39; &#124; &#39;all&#39; &#124; &#39;11184809&#39;>** | **Status**: Filter by status. If no value is specified, the default returns all to include both active and inactive workflows. Note: Any workflows at a current stage of Complete or Cancelled are inactive. Ongoing workflows currently at other stages are active.  | (optional) defaults to 'all'|


### Return type

**WorkflowInstancesResponseGet**

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Bad Request |  -  |
|**401** | Unauthorized |  -  |
|**403** | Forbidden |  -  |
|**404** | Not Found |  -  |
|**405** | Method Not Allowed |  -  |
|**490** | API Rule Failed |  -  |
|**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getSystemWorkflowInstancesByWorkflowInstanceId**
> WorkflowInstanceResponseGet getSystemWorkflowInstancesByWorkflowInstanceId()

View detailed historical workflow information for `workflowInstanceId`.

### Example

```typescript
import {
    WorkflowInstancesApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new WorkflowInstancesApi(configuration);

let workflowInstanceId: number; //**Workflow Instance Id**: The unique workflow definition identifier. (default to undefined)

const { status, data } = await apiInstance.getSystemWorkflowInstancesByWorkflowInstanceId(
    workflowInstanceId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **workflowInstanceId** | [**number**] | **Workflow Instance Id**: The unique workflow definition identifier. | defaults to undefined|


### Return type

**WorkflowInstanceResponseGet**

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Bad Request |  -  |
|**401** | Unauthorized |  -  |
|**403** | Forbidden |  -  |
|**404** | Not Found |  -  |
|**405** | Method Not Allowed |  -  |
|**490** | API Rule Failed |  -  |
|**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

