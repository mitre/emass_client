# WorkflowDefinitionsApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getWorkflowDefinitions**](#getworkflowdefinitions) | **GET** /api/workflows/definitions | Get workflow definitions in a site|

# **getWorkflowDefinitions**
> WorkflowDefinitionResponseGet getWorkflowDefinitions()

View all workflow schemas available on the eMASS instance filtered by status `includeInactive` and registration type `registrationType`.

### Example

```typescript
import {
    WorkflowDefinitionsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new WorkflowDefinitionsApi(configuration);

let includeInactive: boolean; //**Include Inactive**: If no value is specified, the default returns false to not include outdated workflow definitions. (optional) (default to false)
let registrationType: string; //**Registration Type**: Filter record by selected registration type (single value or comma delimited values).  **Valid Options Are:** assessAndAuthorize, assessOnly, guest, regular, functional, cloudServiceProvider, commonControlProvider, authorizationToUse, reciprocityAcceptanc  (optional) (default to undefined)

const { status, data } = await apiInstance.getWorkflowDefinitions(
    includeInactive,
    registrationType
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **includeInactive** | [**boolean**] | **Include Inactive**: If no value is specified, the default returns false to not include outdated workflow definitions. | (optional) defaults to false|
| **registrationType** | [**string**] | **Registration Type**: Filter record by selected registration type (single value or comma delimited values).  **Valid Options Are:** assessAndAuthorize, assessOnly, guest, regular, functional, cloudServiceProvider, commonControlProvider, authorizationToUse, reciprocityAcceptanc  | (optional) defaults to undefined|


### Return type

**WorkflowDefinitionResponseGet**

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

