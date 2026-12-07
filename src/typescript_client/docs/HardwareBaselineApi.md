# HardwareBaselineApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**addHwBaselineAssets**](#addhwbaselineassets) | **POST** /api/systems/{systemId}/hw-baseline | Add one or many hardware assets in a system|
|[**deleteHwBaselineAssets**](#deletehwbaselineassets) | **DELETE** /api/systems/{systemId}/hw-baseline | Delete one or many hardware assets in a system|
|[**getSystemHwBaseline**](#getsystemhwbaseline) | **GET** /api/systems/{systemId}/hw-baseline | Get hardware baseline for a system|
|[**updateHwBaselineAssets**](#updatehwbaselineassets) | **PUT** /api/systems/{systemId}/hw-baseline | Update one or many hardware assets in a system|

# **addHwBaselineAssets**
> HwBaselineResponsePostPut addHwBaselineAssets(hwBaselineRequestPostBodyItem)

Adds assets to the Hardware Baseline for given `systemId`  **Request Body Required Fields** - `assetName`

### Example

```typescript
import {
    HardwareBaselineApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new HardwareBaselineApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let hwBaselineRequestPostBodyItem: Array<HwBaselineRequestPostBodyItem>; //Example request body for adding hardware baseline assets to an existing System (systemId)

const { status, data } = await apiInstance.addHwBaselineAssets(
    systemId,
    hwBaselineRequestPostBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **hwBaselineRequestPostBodyItem** | **Array<HwBaselineRequestPostBodyItem>**| Example request body for adding hardware baseline assets to an existing System (systemId) | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**HwBaselineResponsePostPut**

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

# **deleteHwBaselineAssets**
> HwBaselineResponseDelete deleteHwBaselineAssets(hwBaselineRequestDeleteBodyInner)

Remove (delete) one or multiple assets from a system Hardware Baseline

### Example

```typescript
import {
    HardwareBaselineApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new HardwareBaselineApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let hwBaselineRequestDeleteBodyInner: Array<HwBaselineRequestDeleteBodyInner>; //Example request body for deleting one or many Hardware Baseline assets

const { status, data } = await apiInstance.deleteHwBaselineAssets(
    systemId,
    hwBaselineRequestDeleteBodyInner
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **hwBaselineRequestDeleteBodyInner** | **Array<HwBaselineRequestDeleteBodyInner>**| Example request body for deleting one or many Hardware Baseline assets | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**HwBaselineResponseDelete**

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

# **getSystemHwBaseline**
> HwBaselineResponseGet getSystemHwBaseline()

Returns the hardware baseline for a system matching the `systemId` path parameter

### Example

```typescript
import {
    HardwareBaselineApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new HardwareBaselineApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let pageIndex: number; //**Page Index**: If no value is specified, the default returns results from the first page with an index of 0.  (optional) (default to 0)
let pageSize: number; //**Page Size**: If no value is specified, the default returns 20000 per page.  (optional) (default to 20000)

const { status, data } = await apiInstance.getSystemHwBaseline(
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

**HwBaselineResponseGet**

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

# **updateHwBaselineAssets**
> HwBaselineResponsePostPut updateHwBaselineAssets(hwBaselineRequestPutBodyItem)

Updates assets in the Hardware Baseline for given `systemId`  **Request Body Required Fields** - `assetName` - `hardwareId`

### Example

```typescript
import {
    HardwareBaselineApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new HardwareBaselineApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let hwBaselineRequestPutBodyItem: Array<HwBaselineRequestPutBodyItem>; //Example request body for updating hardware baseline assets to an existing System (systemId)

const { status, data } = await apiInstance.updateHwBaselineAssets(
    systemId,
    hwBaselineRequestPutBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **hwBaselineRequestPutBodyItem** | **Array<HwBaselineRequestPutBodyItem>**| Example request body for updating hardware baseline assets to an existing System (systemId) | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**HwBaselineResponsePostPut**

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

