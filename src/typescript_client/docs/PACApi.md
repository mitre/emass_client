# PACApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**addSystemPac**](#addsystempac) | **POST** /api/systems/{systemId}/approval/pac | Initiate system workflow for review|
|[**getSystemPac**](#getsystempac) | **GET** /api/systems/{systemId}/approval/pac | Get status of active workflows in a system|

# **addSystemPac**
> PacResponsePost addSystemPac(pacRequestPostBodyItem)

Adds a Package Approval Chain (PAC) for given `systemId` path parameter  **Request Body Required Fields** - `workflow` - `name` - `comments`

### Example

```typescript
import {
    PACApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new PACApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let pacRequestPostBodyItem: Array<PacRequestPostBodyItem>; //Example request body for adding system package to PAC for review

const { status, data } = await apiInstance.addSystemPac(
    systemId,
    pacRequestPostBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pacRequestPostBodyItem** | **Array<PacRequestPostBodyItem>**| Example request body for adding system package to PAC for review | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**PacResponsePost**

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

# **getSystemPac**
> PacResponseGet getSystemPac()

Returns the location of a system\'s package in the Package Approval Chain (PAC) for matching `systemId` path parameter  **NOTES:** - If the indicated system has any active workflows, the response will include information   such as the workflow type and the current stage of each workflow. - If there are no active workflows, then a null data member will be returned.

### Example

```typescript
import {
    PACApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new PACApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)

const { status, data } = await apiInstance.getSystemPac(
    systemId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**PacResponseGet**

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

