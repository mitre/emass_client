# TestResultsApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**addTestResultsBySystemId**](#addtestresultsbysystemid) | **POST** /api/systems/{systemId}/test-results | Add one or many test results in a system|
|[**getSystemTestResults**](#getsystemtestresults) | **GET** /api/systems/{systemId}/test-results | Get one or many test results in a system|

# **addTestResultsBySystemId**
> TestResultsResponsePost addTestResultsBySystemId(testResultsRequestPostBodyItem)

Adds test results for given `systemId`  **Request Body Required Fields** - `testedBy` - `testDate` - `description` - `complianceStatus` - `assessmentProcedure`

### Example

```typescript
import {
    TestResultsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new TestResultsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let testResultsRequestPostBodyItem: Array<TestResultsRequestPostBodyItem>; //Example request body to add test results to a system (systemId)

const { status, data } = await apiInstance.addTestResultsBySystemId(
    systemId,
    testResultsRequestPostBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **testResultsRequestPostBodyItem** | **Array<TestResultsRequestPostBodyItem>**| Example request body to add test results to a system (systemId) | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**TestResultsResponsePost**

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**201** | Created |  -  |
|**400** | Bad Request |  -  |
|**401** | Unauthorized |  -  |
|**403** | Forbidden |  -  |
|**404** | Not Found |  -  |
|**405** | Method Not Allowed |  -  |
|**411** | Length Required |  -  |
|**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getSystemTestResults**
> TestResultsResponseGet getSystemTestResults()

Returns system test results information for matching parameters.<br>

### Example

```typescript
import {
    TestResultsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new TestResultsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let controlAcronyms: string; //**Control Acronym**: Filter query by given system acronym (single value or comma separated). (optional) (default to undefined)
let assessmentProcedures: string; //**Assessment Procedure**: Filter query by given Security Control Assessment Procedure (single value or comma separated). (optional) (default to undefined)
let ccis: string; //**CCI System**: Filter query by Control Correlation Identifiers (CCIs) (single value or comma separated). (optional) (default to undefined)
let latestOnly: boolean; //**Latest Results Only**: Indicates that only the latest test resultes are retrieved. (optional) (default to undefined)

const { status, data } = await apiInstance.getSystemTestResults(
    systemId,
    controlAcronyms,
    assessmentProcedures,
    ccis,
    latestOnly
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **controlAcronyms** | [**string**] | **Control Acronym**: Filter query by given system acronym (single value or comma separated). | (optional) defaults to undefined|
| **assessmentProcedures** | [**string**] | **Assessment Procedure**: Filter query by given Security Control Assessment Procedure (single value or comma separated). | (optional) defaults to undefined|
| **ccis** | [**string**] | **CCI System**: Filter query by Control Correlation Identifiers (CCIs) (single value or comma separated). | (optional) defaults to undefined|
| **latestOnly** | [**boolean**] | **Latest Results Only**: Indicates that only the latest test resultes are retrieved. | (optional) defaults to undefined|


### Return type

**TestResultsResponseGet**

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

