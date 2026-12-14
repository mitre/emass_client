# SystemSecurityControlsDashboardsApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getSystemAssessmentProceduresDetails**](#getsystemassessmentproceduresdetails) | **GET** /api/dashboards/system-assessment-procedures-details | System Assessment Procedures Details|
|[**getSystemControlComplianceSummary**](#getsystemcontrolcompliancesummary) | **GET** /api/dashboards/system-control-compliance-summary | System Control Compliance Summary|
|[**getSystemSecurityControlDetails**](#getsystemsecuritycontroldetails) | **GET** /api/dashboards/system-security-controls-details | System Control Compliance Details|

# **getSystemAssessmentProceduresDetails**
> GetSystemStatusDetails200Response getSystemAssessmentProceduresDetails()

Get systems assessment procedures details dashboard information.

### Example

```typescript
import {
    SystemSecurityControlsDashboardsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SystemSecurityControlsDashboardsApi(configuration);

let orgId: number; //**Organization Id**: The unique organization identifier. (default to undefined)
let excludeinherited: boolean; //**Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  (optional) (default to false)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  (optional) (default to 0)
let pageSize: number; //**Page Size**: If no value is specified, the default returns 20000 per page.  (optional) (default to 20000)

const { status, data } = await apiInstance.getSystemAssessmentProceduresDetails(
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

# **getSystemControlComplianceSummary**
> GetSystemStatusDetails200Response getSystemControlComplianceSummary()

Get systems control compliance summary dashboard information.

### Example

```typescript
import {
    SystemSecurityControlsDashboardsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SystemSecurityControlsDashboardsApi(configuration);

let orgId: number; //**Organization Id**: The unique organization identifier. (default to undefined)
let excludeinherited: boolean; //**Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  (optional) (default to false)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  (optional) (default to 0)
let pageSize: number; //**Page Size**: If no value is specified, the default returns 20000 per page.  (optional) (default to 20000)

const { status, data } = await apiInstance.getSystemControlComplianceSummary(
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

# **getSystemSecurityControlDetails**
> GetSystemStatusDetails200Response getSystemSecurityControlDetails()

Get systems security control details dashboard information.

### Example

```typescript
import {
    SystemSecurityControlsDashboardsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SystemSecurityControlsDashboardsApi(configuration);

let orgId: number; //**Organization Id**: The unique organization identifier. (default to undefined)
let excludeinherited: boolean; //**Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  (optional) (default to false)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  (optional) (default to 0)
let pageSize: number; //**Page Size**: If no value is specified, the default returns 20000 per page.  (optional) (default to 20000)

const { status, data } = await apiInstance.getSystemSecurityControlDetails(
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

