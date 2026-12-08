# ArtifactsExportApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**getSystemArtifactsExport**](#getsystemartifactsexport) | **GET** /api/systems/{systemId}/artifacts-export | Get the file of an artifact in a system|

# **getSystemArtifactsExport**
> File getSystemArtifactsExport()

<strong>Sample Responce</strong><br>  Binary file associated with given filename.<br>  If `compress` parameter is specified, zip archive of binary file associated with given filename.

### Example

```typescript
import {
    ArtifactsExportApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new ArtifactsExportApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let filename: string; //**File Name**: The file name (to include file-extension). (default to undefined)
let compress: boolean; //**Compress File**: Determines if returned file is compressed. (optional) (default to undefined)

const { status, data } = await apiInstance.getSystemArtifactsExport(
    systemId,
    filename,
    compress
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **filename** | [**string**] | **File Name**: The file name (to include file-extension). | defaults to undefined|
| **compress** | [**boolean**] | **Compress File**: Determines if returned file is compressed. | (optional) defaults to undefined|


### Return type

**File**

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/octet-stream, application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | Successful retrieved Artifacts file |  -  |
|**400** | Bad Request |  -  |
|**401** | Unauthorized |  -  |
|**403** | Forbidden |  -  |
|**404** | Not Found |  -  |
|**405** | Method Not Allowed |  -  |
|**490** | API Rule Failed |  -  |
|**500** | Internal Server Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

