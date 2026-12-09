# OrganizationMigrationStatusDashboardApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getOrganizationMigrationStatusSummary**](#getorganizationmigrationstatussummary) | **GET** /api/dashboards/organization-migration-status-summary | Organization Migration Status Summary|

# **getOrganizationMigrationStatusSummary**
> GetSystemStatusDetails200Response getOrganizationMigrationStatusSummary()

Get organization migration status summary dashboard information.

### Example

```typescript
import {
    OrganizationMigrationStatusDashboardApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new OrganizationMigrationStatusDashboardApi(configuration);

let orgId: number; //**Organization Id**: The unique organization identifier. (default to undefined)
let excludeinherited: boolean; //**Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  (optional) (default to false)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  (optional) (default to 0)
let pageSize: number; //**Page Size**: If no value is specified, the default returns 20000 per page.  (optional) (default to 20000)

const { status, data } = await apiInstance.getOrganizationMigrationStatusSummary(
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

