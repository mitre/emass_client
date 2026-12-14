# StaticCodeScansApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**addStaticCodeScansBySystemId**](#addstaticcodescansbysystemid) | **POST** /api/systems/{systemId}/static-code-scans | Upload static code scans or Clear static code scans|

# **addStaticCodeScansBySystemId**
> StaticCodeResponsePost addStaticCodeScansBySystemId(staticCodeRequestPostBody)

Upload or clear application scan findings into a system\'s `systemId` assets module.  **Request Body Required Fields** - `application` (Object)   - `applicationName`   - `version` - `applicationFindings` (Object Array)   - `codeCheckName`   - `count`   - `scanDate`   - `cweId`  **NOTE:** To clear an application\'s findings, use only the field `clearFindings` as the Request body and set it to true. Example: ``` [   {     \"application\": {       \"applicationName\": \"application name\",       \"version\": \"application version\"     },     \"applicationFindings\": [       { \"clearFindings\": true }     ]   } ] ```

### Example

```typescript
import {
    StaticCodeScansApi,
    Configuration,
    StaticCodeRequestPostBody
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new StaticCodeScansApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let staticCodeRequestPostBody: StaticCodeRequestPostBody; //Example request body for adding static code scans or Clear static code scans

const { status, data } = await apiInstance.addStaticCodeScansBySystemId(
    systemId,
    staticCodeRequestPostBody
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **staticCodeRequestPostBody** | **StaticCodeRequestPostBody**| Example request body for adding static code scans or Clear static code scans | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**StaticCodeResponsePost**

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

