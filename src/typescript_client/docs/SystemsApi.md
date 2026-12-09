# SystemsApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getSystem**](#getsystem) | **GET** /api/systems/{systemId} | Get system information for a specific system|
|[**getSystems**](#getsystems) | **GET** /api/systems | Get system information|

# **getSystem**
> SystemResponse getSystem()

Returns the system matching provided parameters

### Example

```typescript
import {
    SystemsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SystemsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let policy: 'diacap' | 'rmf' | 'reporting'; //**System Policy**: Filter query by system policy. If no value is specified, the default returns RMF policy information for dual-policy systems. (optional) (default to 'rmf')

const { status, data } = await apiInstance.getSystem(
    systemId,
    policy
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **policy** | [**&#39;diacap&#39; | &#39;rmf&#39; | &#39;reporting&#39;**]**Array<&#39;diacap&#39; &#124; &#39;rmf&#39; &#124; &#39;reporting&#39; &#124; &#39;11184809&#39;>** | **System Policy**: Filter query by system policy. If no value is specified, the default returns RMF policy information for dual-policy systems. | (optional) defaults to 'rmf'|


### Return type

**SystemResponse**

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

# **getSystems**
> SystemsResponse getSystems()

Returns all system(s) that match the query parameters

### Example

```typescript
import {
    SystemsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SystemsApi(configuration);

let coamsId: string; //**COAMS ID**: Filter query by Cyber Operational Attributes Management System (COAMS). (optional) (default to undefined)
let ditprId: string; //**DITPR ID**: Filter query by DoD Information Technology (IT) Portfolio Repository (DITPR). (optional) (default to undefined)
let includeDecommissioned: boolean; //**Include Decommissioned Systems**: Indicates if decommissioned systems are retrieved. If no value is specified, the default returns true to include decommissioned systems. (optional) (default to true)
let includeDitprMetrics: boolean; //**Include DITPR**: Indicates if DITPR metrics are retrieved. This query string parameter cannot be used in conjunction with the following parameters:   - ditprId   - coamsId  If no value is specified, the default returns false to not include DITPR Metrics. (optional) (default to false)
let policy: 'diacap' | 'rmf' | 'reporting'; //**System Policy**: Filter query by system policy. If no value is specified, the default returns RMF policy information for dual-policy systems. (optional) (default to 'rmf')
let registrationType: string; //**Registration Type**: Filter record by selected registration type (single value or comma delimited values).  **Valid Options Are:** assessAndAuthorize, assessOnly, guest, regular, functional, cloudServiceProvider, commonControlProvider, authorizationToUse, reciprocityAcceptanc  (optional) (default to undefined)
let reportsForScorecard: boolean; //**DoD Cyber Hygiene Scorecard**: Used to filter results to only return systems that report to the DoD Cyber Hygiene Scorecard. (optional) (default to undefined)

const { status, data } = await apiInstance.getSystems(
    coamsId,
    ditprId,
    includeDecommissioned,
    includeDitprMetrics,
    policy,
    registrationType,
    reportsForScorecard
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **coamsId** | [**string**] | **COAMS ID**: Filter query by Cyber Operational Attributes Management System (COAMS). | (optional) defaults to undefined|
| **ditprId** | [**string**] | **DITPR ID**: Filter query by DoD Information Technology (IT) Portfolio Repository (DITPR). | (optional) defaults to undefined|
| **includeDecommissioned** | [**boolean**] | **Include Decommissioned Systems**: Indicates if decommissioned systems are retrieved. If no value is specified, the default returns true to include decommissioned systems. | (optional) defaults to true|
| **includeDitprMetrics** | [**boolean**] | **Include DITPR**: Indicates if DITPR metrics are retrieved. This query string parameter cannot be used in conjunction with the following parameters:   - ditprId   - coamsId  If no value is specified, the default returns false to not include DITPR Metrics. | (optional) defaults to false|
| **policy** | [**&#39;diacap&#39; | &#39;rmf&#39; | &#39;reporting&#39;**]**Array<&#39;diacap&#39; &#124; &#39;rmf&#39; &#124; &#39;reporting&#39; &#124; &#39;11184809&#39;>** | **System Policy**: Filter query by system policy. If no value is specified, the default returns RMF policy information for dual-policy systems. | (optional) defaults to 'rmf'|
| **registrationType** | [**string**] | **Registration Type**: Filter record by selected registration type (single value or comma delimited values).  **Valid Options Are:** assessAndAuthorize, assessOnly, guest, regular, functional, cloudServiceProvider, commonControlProvider, authorizationToUse, reciprocityAcceptanc  | (optional) defaults to undefined|
| **reportsForScorecard** | [**boolean**] | **DoD Cyber Hygiene Scorecard**: Used to filter results to only return systems that report to the DoD Cyber Hygiene Scorecard. | (optional) defaults to undefined|


### Return type

**SystemsResponse**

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

