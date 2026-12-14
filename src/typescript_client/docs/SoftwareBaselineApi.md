# SoftwareBaselineApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**addSwBaselineAssets**](#addswbaselineassets) | **POST** /api/systems/{systemId}/sw-baseline | Add one or many software assets in a system|
|[**deleteSwBaselineAssets**](#deleteswbaselineassets) | **DELETE** /api/systems/{systemId}/sw-baseline | Delete one or many software assets in a system|
|[**getSystemSwBaseline**](#getsystemswbaseline) | **GET** /api/systems/{systemId}/sw-baseline | Get software baseline for a system|
|[**updateSwBaselineAssets**](#updateswbaselineassets) | **PUT** /api/systems/{systemId}/sw-baseline | Update one or many software assets in a system|

# **addSwBaselineAssets**
> SwBaselineResponsePostPut addSwBaselineAssets(swBaselineRequestPostBodyItem)

Adds assets to the Software Baseline for given `systemId`  **Request Body Required Fields** - `softwareVendor` - `softwareName` - `version`

### Example

```typescript
import {
    SoftwareBaselineApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SoftwareBaselineApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let swBaselineRequestPostBodyItem: Array<SwBaselineRequestPostBodyItem>; //Example request body for adding software baseline assets to an existing System (systemId)

const { status, data } = await apiInstance.addSwBaselineAssets(
    systemId,
    swBaselineRequestPostBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **swBaselineRequestPostBodyItem** | **Array<SwBaselineRequestPostBodyItem>**| Example request body for adding software baseline assets to an existing System (systemId) | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**SwBaselineResponsePostPut**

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

# **deleteSwBaselineAssets**
> SwBaselineResponseDelete deleteSwBaselineAssets(swBaselineRequestDeleteBodyInner)

Remove (delete) one or multiple assets from a system Software Baseline

### Example

```typescript
import {
    SoftwareBaselineApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SoftwareBaselineApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let swBaselineRequestDeleteBodyInner: Array<SwBaselineRequestDeleteBodyInner>; //Example request body for deleting one or many Software Baseline assets

const { status, data } = await apiInstance.deleteSwBaselineAssets(
    systemId,
    swBaselineRequestDeleteBodyInner
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **swBaselineRequestDeleteBodyInner** | **Array<SwBaselineRequestDeleteBodyInner>**| Example request body for deleting one or many Software Baseline assets | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**SwBaselineResponseDelete**

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Bad Request |  -  |
|**401** | Unauthorized |  -  |
|**403** | Forbidden |  -  |
|**404** | Not Found |  -  |
|**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **getSystemSwBaseline**
> SwBaselineResponseGet getSystemSwBaseline()

Returns the software baseline for a system matching the `systemId` path parameter

### Example

```typescript
import {
    SoftwareBaselineApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SoftwareBaselineApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  (optional) (default to 0)
let pageSize: number; //**Page Size**: If no value is specified, the default returns 20000 per page.  (optional) (default to 20000)

const { status, data } = await apiInstance.getSystemSwBaseline(
    systemId,
    pageIndex,
    pageSize
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **pageIndex** | [**number**] | **Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  | (optional) defaults to 0|
| **pageSize** | [**number**] | **Page Size**: If no value is specified, the default returns 20000 per page.  | (optional) defaults to 20000|


### Return type

**SwBaselineResponseGet**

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

# **updateSwBaselineAssets**
> SwBaselineResponsePostPut updateSwBaselineAssets(swBaselineRequestPutBodyItem)

Updates assets in the Software Baseline for given `systemId`  **Request Body Required Fields** - `softwareId` - `softwareVendor` - `softwareName` - `version`

### Example

```typescript
import {
    SoftwareBaselineApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SoftwareBaselineApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let swBaselineRequestPutBodyItem: Array<SwBaselineRequestPutBodyItem>; //Example request body for updating software baseline assets to an existing System (systemId)

const { status, data } = await apiInstance.updateSwBaselineAssets(
    systemId,
    swBaselineRequestPutBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **swBaselineRequestPutBodyItem** | **Array<SwBaselineRequestPutBodyItem>**| Example request body for updating software baseline assets to an existing System (systemId) | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**SwBaselineResponsePostPut**

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |
|**400** | Bad Request |  -  |
|**401** | Unauthorized |  -  |
|**403** | Forbidden |  -  |
|**404** | Not Found |  -  |
|**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

