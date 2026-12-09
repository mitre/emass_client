# SystemRolesApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getSystemRoles**](#getsystemroles) | **GET** /api/system-roles | Get available roles|
|[**getSystemRolesByCategoryId**](#getsystemrolesbycategoryid) | **GET** /api/system-roles/{roleCategory} | Get system roles|

# **getSystemRoles**
> SystemRolesResponse getSystemRoles()

Returns all available roles

### Example

```typescript
import {
    SystemRolesApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SystemRolesApi(configuration);

const { status, data } = await apiInstance.getSystemRoles();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**SystemRolesResponse**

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

# **getSystemRolesByCategoryId**
> SystemRolesCategoryResponse getSystemRolesByCategoryId()

Returns the role(s) data matching parameters.

### Example

```typescript
import {
    SystemRolesApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new SystemRolesApi(configuration);

let roleCategory: 'CAC' | 'PAC' | 'Other'; //**Role Category**: The system role category been queried (default to undefined)
let role: string; //**Role**: Accepts single value from options available at base system-roles endpoint e.g., SCA. (default to undefined)
let policy: 'diacap' | 'rmf' | 'reporting'; //**System Policy**: Filter query by system policy. If no value is specified, the default returns RMF policy information for dual-policy systems. (optional) (default to 'rmf')

const { status, data } = await apiInstance.getSystemRolesByCategoryId(
    roleCategory,
    role,
    policy
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **roleCategory** | [**&#39;CAC&#39; | &#39;PAC&#39; | &#39;Other&#39;**]**Array<&#39;CAC&#39; &#124; &#39;PAC&#39; &#124; &#39;Other&#39; &#124; &#39;11184809&#39;>** | **Role Category**: The system role category been queried | defaults to undefined|
| **role** | [**string**] | **Role**: Accepts single value from options available at base system-roles endpoint e.g., SCA. | defaults to undefined|
| **policy** | [**&#39;diacap&#39; | &#39;rmf&#39; | &#39;reporting&#39;**]**Array<&#39;diacap&#39; &#124; &#39;rmf&#39; &#124; &#39;reporting&#39; &#124; &#39;11184809&#39;>** | **System Policy**: Filter query by system policy. If no value is specified, the default returns RMF policy information for dual-policy systems. | (optional) defaults to 'rmf'|


### Return type

**SystemRolesCategoryResponse**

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

