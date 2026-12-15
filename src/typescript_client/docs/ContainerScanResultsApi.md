# ContainerScanResultsApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**addContainerSansBySystemId**](#addcontainersansbysystemid) | **POST** /api/systems/{systemId}/container-scan-results | Add one or many containers and their scan results|
|[**deleteContainerSans**](#deletecontainersans) | **DELETE** /api/systems/{systemId}/container-scan-results | Remove one or many containers in a system|

# **addContainerSansBySystemId**
> ContainersResponsePost addContainerSansBySystemId(containerScanRequestPostBodyItem)

Add containers and their scan results in the assets module for a system `systemId`.  **Request Body Required Fields** - `containerId` - `containerName` - `time` - `benchmarks` (Object Array)   - `benchmark`   - `results` (Object Array)     - `ruleId`     - `status`     - `lastSeen`  **Example Request Body Required Fields** ``` [   {     \"containerId\": \"container identification\",     \"containerName\": \"container name\",     \"time\": Datetime of scan/result (1648217219),     \"benchmarks\": [       {         \"benchmark\": \"RHEL_8_STIG\",         \"results\": [           {             \"ruleId\": \"rule identification\",             \"status\": [Pass,Fail,Other,Not Reviewed,Not Checked,Not Applicable],             \"lastSeen\": Unix date format (1648217219)           }, {             \"ruleId\": \"rule identification\",             \"status\": [Pass,Fail,Other,Not Reviewed,Not Checked,Not Applicable],             \"lastSeen\": Unix date format (1648217219)           }         ]       }     ]   } ] ````

### Example

```typescript
import {
    ContainerScanResultsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new ContainerScanResultsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let containerScanRequestPostBodyItem: Array<ContainerScanRequestPostBodyItem>; //Example request body for adding containers and their scan results

const { status, data } = await apiInstance.addContainerSansBySystemId(
    systemId,
    containerScanRequestPostBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **containerScanRequestPostBodyItem** | **Array<ContainerScanRequestPostBodyItem>**| Example request body for adding containers and their scan results | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**ContainersResponsePost**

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

# **deleteContainerSans**
> ContainersResponseDelete deleteContainerSans(containerResourcesDeleteBodyInner)

Removes container scan resources and their scan results in the assets module for a system `systemId`

### Example

```typescript
import {
    ContainerScanResultsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new ContainerScanResultsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let containerResourcesDeleteBodyInner: Array<ContainerResourcesDeleteBodyInner>; //Delete the given Container Scan Id

const { status, data } = await apiInstance.deleteContainerSans(
    systemId,
    containerResourcesDeleteBodyInner
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **containerResourcesDeleteBodyInner** | **Array<ContainerResourcesDeleteBodyInner>**| Delete the given Container Scan Id | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**ContainersResponseDelete**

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

