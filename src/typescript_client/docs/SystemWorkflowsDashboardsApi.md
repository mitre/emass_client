# SystemWorkflowsDashboardsApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getSystemWorkflowsHistoryDetails**](#getsystemworkflowshistorydetails) | **GET** /api/dashboards/system-workflows-history-details | System Workflows History Details|
|[**getSystemWorkflowsHistoryStageDetails**](#getsystemworkflowshistorystagedetails) | **GET** /api/dashboards/system-workflows-history-stage-details | System Workflows History Stage Details|
|[**getSystemWorkflowsHistorySummary**](#getsystemworkflowshistorysummary) | **GET** /api/dashboards/system-workflows-history-summary | System Workflows History Summary|

# **getSystemWorkflowsHistoryDetails**
> GetSystemStatusDetails200Response getSystemWorkflowsHistoryDetails()

Get systems workflow history details dashboard information.

### Example

```typescript
import {
    SystemWorkflowsDashboardsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SystemWorkflowsDashboardsApi(configuration);

let orgId: number; //**Organization Id**: The unique organization identifier. (default to undefined)
let excludeinherited: boolean; //**Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  (optional) (default to false)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  (optional) (default to 0)
let pageSize: number; //**Page Size**: If no value is specified, the default returns 20000 per page.  (optional) (default to 20000)

const { status, data } = await apiInstance.getSystemWorkflowsHistoryDetails(
    orgId,
    excludeinherited,
    pageIndex,
    pageSize
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **orgId** | [**number**] | **Organization Id**: The unique organization identifier. | defaults to undefined|
| **excludeinherited** | [**boolean**] | **Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  | (optional) defaults to false|
| **pageIndex** | [**number**] | **Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  | (optional) defaults to 0|
| **pageSize** | [**number**] | **Page Size**: If no value is specified, the default returns 20000 per page.  | (optional) defaults to 20000|


### Return type

**GetSystemStatusDetails200Response**

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Pagination response schema |  -  |
|**400** | Bad Request |  -  |
|**401** | Unauthorized |  -  |
|**403** | Forbidden |  -  |
|**404** | Not Found |  -  |
|**405** | Method Not Allowed |  -  |
|**490** | API Rule Failed |  -  |
|**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getSystemWorkflowsHistoryStageDetails**
> GetSystemStatusDetails200Response getSystemWorkflowsHistoryStageDetails()

Get systems workflow history stage details dashboard information.

### Example

```typescript
import {
    SystemWorkflowsDashboardsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SystemWorkflowsDashboardsApi(configuration);

let orgId: number; //**Organization Id**: The unique organization identifier. (default to undefined)
let excludeinherited: boolean; //**Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  (optional) (default to false)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  (optional) (default to 0)
let pageSize: number; //**Page Size**: If no value is specified, the default returns 20000 per page.  (optional) (default to 20000)

const { status, data } = await apiInstance.getSystemWorkflowsHistoryStageDetails(
    orgId,
    excludeinherited,
    pageIndex,
    pageSize
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **orgId** | [**number**] | **Organization Id**: The unique organization identifier. | defaults to undefined|
| **excludeinherited** | [**boolean**] | **Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  | (optional) defaults to false|
| **pageIndex** | [**number**] | **Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  | (optional) defaults to 0|
| **pageSize** | [**number**] | **Page Size**: If no value is specified, the default returns 20000 per page.  | (optional) defaults to 20000|


### Return type

**GetSystemStatusDetails200Response**

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Pagination response schema |  -  |
|**400** | Bad Request |  -  |
|**401** | Unauthorized |  -  |
|**403** | Forbidden |  -  |
|**404** | Not Found |  -  |
|**405** | Method Not Allowed |  -  |
|**490** | API Rule Failed |  -  |
|**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getSystemWorkflowsHistorySummary**
> GetSystemStatusDetails200Response getSystemWorkflowsHistorySummary()

Get systems workflow history summary dashboard information.

### Example

```typescript
import {
    SystemWorkflowsDashboardsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SystemWorkflowsDashboardsApi(configuration);

let orgId: number; //**Organization Id**: The unique organization identifier. (default to undefined)
let excludeinherited: boolean; //**Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  (optional) (default to false)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  (optional) (default to 0)
let pageSize: number; //**Page Size**: If no value is specified, the default returns 20000 per page.  (optional) (default to 20000)

const { status, data } = await apiInstance.getSystemWorkflowsHistorySummary(
    orgId,
    excludeinherited,
    pageIndex,
    pageSize
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **orgId** | [**number**] | **Organization Id**: The unique organization identifier. | defaults to undefined|
| **excludeinherited** | [**boolean**] | **Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  | (optional) defaults to false|
| **pageIndex** | [**number**] | **Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  | (optional) defaults to 0|
| **pageSize** | [**number**] | **Page Size**: If no value is specified, the default returns 20000 per page.  | (optional) defaults to 20000|


### Return type

**GetSystemStatusDetails200Response**

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Pagination response schema |  -  |
|**400** | Bad Request |  -  |
|**401** | Unauthorized |  -  |
|**403** | Forbidden |  -  |
|**404** | Not Found |  -  |
|**405** | Method Not Allowed |  -  |
|**490** | API Rule Failed |  -  |
|**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

