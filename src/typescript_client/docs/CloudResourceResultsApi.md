# CloudResourceResultsApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**addCloudResourcesBySystemId**](#addcloudresourcesbysystemid) | **POST** /api/systems/{systemId}/cloud-resource-results | Add one or many cloud resources and their scan results|
|[**deleteCloudResources**](#deletecloudresources) | **DELETE** /api/systems/{systemId}/cloud-resource-results | Remove one or many cloud resources in a system|

# **addCloudResourcesBySystemId**
> CloudResourcesResponsePost addCloudResourcesBySystemId(cloudResourcesRequestPostBodyItem)

Add cloud resources and their scan results in the assets module for a system `systemId`  **Request Body Required Fields** - `provider` - `resourceId` - `resourceName` - `resourceType` - `complianceResults` (Object Array)   - `cspPolicyDefinitionId`   - `isCompliant`   - `policyDefinitionTitle`  **Example Request Body Required Fields** ``` [   {     \"provider\": \"provide name\",     \"resourceId\": \"resource identification\",     \"resourceName\": \"resource name\",     \"resourceType\": \"resource type\",     \"complianceResults\": [       {         \"cspPolicyDefinitionId\": \"CSP policy definition identification\",         \"policyDefinitionTitle\": \"policy definition title\",         \"isCompliant\": [true or false]       }     ]   } ] ```

### Example

```typescript
import {
    CloudResourceResultsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new CloudResourceResultsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let cloudResourcesRequestPostBodyItem: Array<CloudResourcesRequestPostBodyItem>; //Example request body for adding cloud resources and their scan results

const { status, data } = await apiInstance.addCloudResourcesBySystemId(
    systemId,
    cloudResourcesRequestPostBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **cloudResourcesRequestPostBodyItem** | **Array<CloudResourcesRequestPostBodyItem>**| Example request body for adding cloud resources and their scan results | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**CloudResourcesResponsePost**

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

# **deleteCloudResources**
> CloudResourcesDelete deleteCloudResources(cloudResourcesDeleteBodyInner)

Removes cloud resources and their scan results in the assets module for a system `systemId`

### Example

```typescript
import {
    CloudResourceResultsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new CloudResourceResultsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let cloudResourcesDeleteBodyInner: Array<CloudResourcesDeleteBodyInner>; //Delete the given Cloud Resource Id

const { status, data } = await apiInstance.deleteCloudResources(
    systemId,
    cloudResourcesDeleteBodyInner
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **cloudResourcesDeleteBodyInner** | **Array<CloudResourcesDeleteBodyInner>**| Delete the given Cloud Resource Id | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**CloudResourcesDelete**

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

