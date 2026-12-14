# CMMCAssessmentDashboardsApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getCmmcAssessmentRequirementObjectivesDetails**](#getcmmcassessmentrequirementobjectivesdetails) | **GET** /api/dashboards/cmmc-assessment-requirement-objectives-details | CMMC Assessment Requirement Objectives Details|
|[**getCmmcAssessmentRequirementsComplianceSummary**](#getcmmcassessmentrequirementscompliancesummary) | **GET** /api/dashboards/cmmc-assessment-requirements-compliance-summary | CMMC Assessment Requirements Compliance Summary|
|[**getCmmcAssessmentSecurityRequirementsDetails**](#getcmmcassessmentsecurityrequirementsdetails) | **GET** /api/dashboards/cmmc-assessment-security-requirements-details | CMMC Assessment Security Requirements Details|
|[**getCmmcAssessmentStatusSummary**](#getcmmcassessmentstatussummary) | **GET** /api/dashboards/cmmc-assessment-status-summary | CMMC Assessment Status Summary|

# **getCmmcAssessmentRequirementObjectivesDetails**
> GetSystemStatusDetails200Response getCmmcAssessmentRequirementObjectivesDetails()

Get CMMC assessment requirement objectives details dashboard information.

### Example

```typescript
import {
    CMMCAssessmentDashboardsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new CMMCAssessmentDashboardsApi(configuration);

let orgId: number; //**Organization Id**: The unique organization identifier. (default to undefined)
let excludeinherited: boolean; //**Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  (optional) (default to false)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  (optional) (default to 0)
let pageSize: number; //**Page Size**: If no value is specified, the default returns 20000 per page.  (optional) (default to 20000)

const { status, data } = await apiInstance.getCmmcAssessmentRequirementObjectivesDetails(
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

# **getCmmcAssessmentRequirementsComplianceSummary**
> GetSystemStatusDetails200Response getCmmcAssessmentRequirementsComplianceSummary()

Get CMMC assessment requirements compliance summary dashboard information.

### Example

```typescript
import {
    CMMCAssessmentDashboardsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new CMMCAssessmentDashboardsApi(configuration);

let orgId: number; //**Organization Id**: The unique organization identifier. (default to undefined)
let excludeinherited: boolean; //**Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  (optional) (default to false)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  (optional) (default to 0)
let pageSize: number; //**Page Size**: If no value is specified, the default returns 20000 per page.  (optional) (default to 20000)

const { status, data } = await apiInstance.getCmmcAssessmentRequirementsComplianceSummary(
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

# **getCmmcAssessmentSecurityRequirementsDetails**
> GetSystemStatusDetails200Response getCmmcAssessmentSecurityRequirementsDetails()

Get CMMC assessment security requirements details dashboard information.

### Example

```typescript
import {
    CMMCAssessmentDashboardsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new CMMCAssessmentDashboardsApi(configuration);

let orgId: number; //**Organization Id**: The unique organization identifier. (default to undefined)
let excludeinherited: boolean; //**Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  (optional) (default to false)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  (optional) (default to 0)
let pageSize: number; //**Page Size**: If no value is specified, the default returns 20000 per page.  (optional) (default to 20000)

const { status, data } = await apiInstance.getCmmcAssessmentSecurityRequirementsDetails(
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

# **getCmmcAssessmentStatusSummary**
> GetSystemStatusDetails200Response getCmmcAssessmentStatusSummary()

Get CMMC assessment status summary dashboard information.

### Example

```typescript
import {
    CMMCAssessmentDashboardsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new CMMCAssessmentDashboardsApi(configuration);

let orgId: number; //**Organization Id**: The unique organization identifier. (default to undefined)
let excludeinherited: boolean; //**Exclude Inherited**: If no value is specified, the default returns false to include inherited data.  (optional) (default to false)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  (optional) (default to 0)
let pageSize: number; //**Page Size**: If no value is specified, the default returns 20000 per page.  (optional) (default to 20000)

const { status, data } = await apiInstance.getCmmcAssessmentStatusSummary(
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

