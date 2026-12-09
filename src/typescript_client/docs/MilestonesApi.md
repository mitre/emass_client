# MilestonesApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**addMilestoneBySystemIdAndPoamId**](#addmilestonebysystemidandpoamid) | **POST** /api/systems/{systemId}/poams/{poamId}/milestones | Add milestones to one or many POA&amp;M items in a system|
|[**deleteMilestone**](#deletemilestone) | **DELETE** /api/systems/{systemId}/poams/{poamId}/milestones | Remove milestones in a system for one or many POA&amp;M items|
|[**getSystemMilestonesByPoamId**](#getsystemmilestonesbypoamid) | **GET** /api/systems/{systemId}/poams/{poamId}/milestones | Get milestones in one or many POA&amp;M items in a system|
|[**getSystemMilestonesByPoamIdAndMilestoneId**](#getsystemmilestonesbypoamidandmilestoneid) | **GET** /api/systems/{systemId}/poams/{poamId}/milestones/{milestoneId} | Get milestone by ID in POA&amp;M item in a system|
|[**updateMilestoneBySystemIdAndPoamId**](#updatemilestonebysystemidandpoamid) | **PUT** /api/systems/{systemId}/poams/{poamId}/milestones | Update one or many POA&amp;M items in a system|

# **addMilestoneBySystemIdAndPoamId**
> MilestoneResponsePost addMilestoneBySystemIdAndPoamId(milestonesRequestPostBodyItem)

Adds a milestone for given `systemId` and `poamId` path parameters  **Request Body Required Fields** - `description` - `scheduledCompletionDate`

### Example

```typescript
import {
    MilestonesApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new MilestonesApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let poamId: number; //**POA&M Id**: The unique POA&M record identifier. (default to undefined)
let milestonesRequestPostBodyItem: Array<MilestonesRequestPostBodyItem>; //Example request body for adding milestones to an existing System (systemId) POA&M (poamId)

const { status, data } = await apiInstance.addMilestoneBySystemIdAndPoamId(
    systemId,
    poamId,
    milestonesRequestPostBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **milestonesRequestPostBodyItem** | **Array<MilestonesRequestPostBodyItem>**| Example request body for adding milestones to an existing System (systemId) POA&amp;M (poamId) | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **poamId** | [**number**] | **POA&amp;M Id**: The unique POA&amp;M record identifier. | defaults to undefined|


### Return type

**MilestoneResponsePost**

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

# **deleteMilestone**
> MilestoneResponseDelete deleteMilestone(milestonesRequestDeleteBodyInner)

Remove the POA&M matching `systemId` and `poamId` for path parameters and `milstoneId` provide in the Request Body  **NOTE**<br> To delete a milestone the record must be inactive by having the field isActive set to false (`isActive=false`).

### Example

```typescript
import {
    MilestonesApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new MilestonesApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let poamId: number; //**POA&M Id**: The unique POA&M record identifier. (default to undefined)
let milestonesRequestDeleteBodyInner: Array<MilestonesRequestDeleteBodyInner>; //Delete the given Milestone Id

const { status, data } = await apiInstance.deleteMilestone(
    systemId,
    poamId,
    milestonesRequestDeleteBodyInner
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **milestonesRequestDeleteBodyInner** | **Array<MilestonesRequestDeleteBodyInner>**| Delete the given Milestone Id | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **poamId** | [**number**] | **POA&amp;M Id**: The unique POA&amp;M record identifier. | defaults to undefined|


### Return type

**MilestoneResponseDelete**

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

# **getSystemMilestonesByPoamId**
> MilestoneResponseGet getSystemMilestonesByPoamId()

Returns system containing milestones for matching parameters.

### Example

```typescript
import {
    MilestonesApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new MilestonesApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let poamId: number; //**POA&M Id**: The unique POA&M record identifier. (default to undefined)
let scheduledCompletionDateStart: string; //**Date Started**: Filter query by the scheduled completion start date (Unix date format). (optional) (default to undefined)
let scheduledCompletionDateEnd: string; //**Date Ended**: Filter query by the scheduled completion start date (Unix date format). (optional) (default to undefined)

const { status, data } = await apiInstance.getSystemMilestonesByPoamId(
    systemId,
    poamId,
    scheduledCompletionDateStart,
    scheduledCompletionDateEnd
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **poamId** | [**number**] | **POA&amp;M Id**: The unique POA&amp;M record identifier. | defaults to undefined|
| **scheduledCompletionDateStart** | [**string**] | **Date Started**: Filter query by the scheduled completion start date (Unix date format). | (optional) defaults to undefined|
| **scheduledCompletionDateEnd** | [**string**] | **Date Ended**: Filter query by the scheduled completion start date (Unix date format). | (optional) defaults to undefined|


### Return type

**MilestoneResponseGet**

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

# **getSystemMilestonesByPoamIdAndMilestoneId**
> MilestoneResponseGetMilestone getSystemMilestonesByPoamIdAndMilestoneId()

Returns systems containing milestones for matching parameters.

### Example

```typescript
import {
    MilestonesApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new MilestonesApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let poamId: number; //**POA&M Id**: The unique POA&M record identifier. (default to undefined)
let milestoneId: number; //**Milestone Id**: The unique milestone record identifier. (default to undefined)

const { status, data } = await apiInstance.getSystemMilestonesByPoamIdAndMilestoneId(
    systemId,
    poamId,
    milestoneId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **poamId** | [**number**] | **POA&amp;M Id**: The unique POA&amp;M record identifier. | defaults to undefined|
| **milestoneId** | [**number**] | **Milestone Id**: The unique milestone record identifier. | defaults to undefined|


### Return type

**MilestoneResponseGetMilestone**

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

# **updateMilestoneBySystemIdAndPoamId**
> MilestoneResponsePut updateMilestoneBySystemIdAndPoamId(milestonesRequestPutBodyItem)

Updates a milestone for given `systemId` and `poamId` path parameters  **Request Body Required Fields** - `milestoneId` - `description` - `scheduledCompletionDate`

### Example

```typescript
import {
    MilestonesApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new MilestonesApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let poamId: number; //**POA&M Id**: The unique POA&M record identifier. (default to undefined)
let milestonesRequestPutBodyItem: Array<MilestonesRequestPutBodyItem>; //Example request body for updating milestones (milestoneId) of an existing System (systemId) POA&M (poamId)

const { status, data } = await apiInstance.updateMilestoneBySystemIdAndPoamId(
    systemId,
    poamId,
    milestonesRequestPutBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **milestonesRequestPutBodyItem** | **Array<MilestonesRequestPutBodyItem>**| Example request body for updating milestones (milestoneId) of an existing System (systemId) POA&amp;M (poamId) | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **poamId** | [**number**] | **POA&amp;M Id**: The unique POA&amp;M record identifier. | defaults to undefined|


### Return type

**MilestoneResponsePut**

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

