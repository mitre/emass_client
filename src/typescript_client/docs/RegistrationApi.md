# RegistrationApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**registerUser**](#registeruser) | **POST** /api/api-key | Register user certificate and obtain an API key|

# **registerUser**
> Register registerUser()

Returns the API Key (api-key) that must be provided in the request header for all endpoint calls.

### Example

```typescript
import {
    RegistrationApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new RegistrationApi(configuration);

const { status, data } = await apiInstance.registerUser();
```

### Parameters
This endpoint does not have any parameters.


### Return type

**Register**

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
|**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

