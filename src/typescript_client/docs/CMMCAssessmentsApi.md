# CMMCAssessmentsApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getCmmcAssessments**](#getcmmcassessments) | **GET** /api/cmmc-assessments | Get CMMC assessment information|

# **getCmmcAssessments**
> CmmcResponseGet getCmmcAssessments()

Get all CMMC assessment after the given date `sinceDate` parameter. It is available to CMMC eMASS only.

### Example

```typescript
import {
    CMMCAssessmentsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new CMMCAssessmentsApi(configuration);

let sinceDate: string; //**Date** CMMC date (Unix date format) (default to undefined)

const { status, data } = await apiInstance.getCmmcAssessments(
    sinceDate
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **sinceDate** | [**string**] | **Date** CMMC date (Unix date format) | defaults to undefined|


### Return type

**CmmcResponseGet**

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

