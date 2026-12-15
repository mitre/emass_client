# CACApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**addSystemCac**](#addsystemcac) | **POST** /api/systems/{systemId}/approval/cac | Submit control to second role of CAC|
|[**getSystemCac**](#getsystemcac) | **GET** /api/systems/{systemId}/approval/cac | Get location of one or many controls in CAC|

# **addSystemCac**
> CacResponsePost addSystemCac(cacRequestPostBodyItem)

**Request Body Required Fields** - `controlAcronym` - `comments`  **NOTES:** - Comments `comments` are not required at the first role of the CAC but are required at the second role of the CAC. Comments cannot exceed 10,000 characters. - POST requests will only yield successful results if the control is currently sitting at the first role of the CAC. If the control is not currently sitting at the first role, then an error will be returned.

### Example

```typescript
import {
    CACApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new CACApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let cacRequestPostBodyItem: Array<CacRequestPostBodyItem>; //Example request body for adding control(s) to second role of CAC

const { status, data } = await apiInstance.addSystemCac(
    systemId,
    cacRequestPostBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **cacRequestPostBodyItem** | **Array<CacRequestPostBodyItem>**| Example request body for adding control(s) to second role of CAC | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**CacResponsePost**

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

# **getSystemCac**
> CacResponseGet getSystemCac()

Returns the location of a system\'s package in the Control Approval Chain (CAC) for matching `systemId` path parameter

### Example

```typescript
import {
    CACApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new CACApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let controlAcronyms: string; //**Control Acronym**: Filter query by given system acronym (single value or comma separated). (optional) (default to undefined)

const { status, data } = await apiInstance.getSystemCac(
    systemId,
    controlAcronyms
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **controlAcronyms** | [**string**] | **Control Acronym**: Filter query by given system acronym (single value or comma separated). | (optional) defaults to undefined|


### Return type

**CacResponseGet**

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

