# ControlsApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getSystemControls**](#getsystemcontrols) | **GET** /api/systems/{systemId}/controls | Get control information in a system for one or many controls|
|[**updateControlBySystemId**](#updatecontrolbysystemid) | **PUT** /api/systems/{systemId}/controls | Update control information in a system for one or many controls|

# **getSystemControls**
> ControlsResponseGet getSystemControls()

Returns system control information for matching `systemId` path parameter

### Example

```typescript
import {
    ControlsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new ControlsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let acronyms: string; //**Acronym**: The system acronym(s) being queried (single value or comma delimited values). (optional) (default to undefined)

const { status, data } = await apiInstance.getSystemControls(
    systemId,
    acronyms
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **acronyms** | [**string**] | **Acronym**: The system acronym(s) being queried (single value or comma delimited values). | (optional) defaults to undefined|


### Return type

**ControlsResponseGet**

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

# **updateControlBySystemId**
> ControlsResponsePut updateControlBySystemId(controlsRequestPutBodyItem)

Update a Control for given `systemId`<br>  **Request Body Required Fields** - `acronym` - `responsibleEntities` - `controlDesignation` - `estimatedCompletionDate` - `implementationNarrative`  <br> **Business Rules**  The following **optional fields** (plus the **Request Body Required Fields**) are required based on the Implementation Status (`implementationStatus`) field value:<br>  <table>   <thead>     <tr><th><b>Status</b></th><th><b>Required Fields</b></th></tr>   </thead>   <tbody>     <tr><td><b>Planned</b> or <b>Implemented</b></td><td><code>slcmCriticality, slcmFrequency, slcmMethod, slcmReporting, slcmTracking, slcmComments</code></td></tr>     <tr><td><b>Not Applicable</b></td><td><code>naJustification</code></td></tr>     <tr><td><b>Manually Inherited</b></td><td><code>commonControlProvider, slcmCriticality, slcmFrequency, slcmMethod, slcmReporting, slcmTracking, slcmComments</code></td></tr>   </tbody> </table>   **NOTES:** - Risk Assessment information cannot be updated if a Security Control is `Inherited`. - Risk Assessment information cannot be updated for a DIACAP system record. - Implementation Plan information cannot be saved if the these fields exceed 2,000 character limits:   - `naJustification`,`responsibleEntities`,`implementationNarrative`,`slcmCriticality`   - `slcmFrequency`,`slcmMethod`,`slcmReporting`,`slcmTracking`,`slcmComments` - Implementation Plan or Risk Assessment information cannot be updated if Security Control does not exist in the system record.

### Example

```typescript
import {
    ControlsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new ControlsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let controlsRequestPutBodyItem: Array<ControlsRequestPutBodyItem>; //Example request body for updating an existing control for a given system.

const { status, data } = await apiInstance.updateControlBySystemId(
    systemId,
    controlsRequestPutBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **controlsRequestPutBodyItem** | **Array<ControlsRequestPutBodyItem>**| Example request body for updating an existing control for a given system. | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**ControlsResponsePut**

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

