# DeviceScanResultsApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**addScanResultsBySystemId**](#addscanresultsbysystemid) | **POST** /api/systems/{systemId}/device-scan-results | Add device scans in a system|

# **addScanResultsBySystemId**
> DeviceScanResultsResponsePost addScanResultsBySystemId()

 **Request Body Required Field** - `scanType`  Scan Type Allow Values:  <ul>   <li>acasAsrArf (.zip)</li>   <li>acasNessus</li>   <li>disaStigViewerCklCklb (.ckl or .cklb)</li>   <li>disaStigViewerCmrs</li>   <li>policyAuditor (.zip)</li>          <li>scapComplianceChecker</li> </ul>   <strong>Business Rules</strong><br>  The body of a request through the Device Scan Results POST endpoint accepts a single binary file. Specific file extensions are expected depending upon the scanType parameter. For example, .ckl or .cklb files are accepted when using scanType is set to disaStigViewerCklCklb.  When set to acasAsrArf or policyAuditor, a .zip file is expected which should contain a single scan result (for example, a single pair of .asr and .arf files). Single files are expected for all other scan types as this endpoint requires files to be uploaded consecutively as opposed to in bulk.  Current scan types that are supported: <ul>   <li>ACAS: ASR/ARF</li>   <li>ACAS: NESSUS</li>   <li>DISA STIG Viewer: CKL/CKLB</li>   <li>DISA STIG Viewer: CMRS</li>   <li>Policy Auditor</li>          <li>SCAP Compliance Checker</li> </ul>

### Example

```typescript
import {
    DeviceScanResultsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new DeviceScanResultsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let scanType: 'acasAsrArf' | 'acasNessus' | 'disaStigViewerCklCklb' | 'disaStigViewerCmrs' | 'policyAuditor' | 'scapComplianceChecker'; //**Scan Type**: The file scan type to upload (default to 'disaStigViewerCklCklb')
let filename: File; //The file to upload. Can be a single file or a .zip file. (default to undefined)
let isBaseline: boolean; //**Is Baseline**: Indicates that the imported file represents a baseline scan that includes all findings and results. Importing as a baseline scan, which assumes a common set of scan policies are used when conducting a scan, will replace a device\'s findings for a specific Benchmark. Applicable to ASR/ARF scans only.  (optional) (default to false)

const { status, data } = await apiInstance.addScanResultsBySystemId(
    systemId,
    scanType,
    filename,
    isBaseline
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **scanType** | [**&#39;acasAsrArf&#39; | &#39;acasNessus&#39; | &#39;disaStigViewerCklCklb&#39; | &#39;disaStigViewerCmrs&#39; | &#39;policyAuditor&#39; | &#39;scapComplianceChecker&#39;**]**Array<&#39;acasAsrArf&#39; &#124; &#39;acasNessus&#39; &#124; &#39;disaStigViewerCklCklb&#39; &#124; &#39;disaStigViewerCmrs&#39; &#124; &#39;policyAuditor&#39; &#124; &#39;scapComplianceChecker&#39; &#124; &#39;11184809&#39;>** | **Scan Type**: The file scan type to upload | defaults to 'disaStigViewerCklCklb'|
| **filename** | [**File**] | The file to upload. Can be a single file or a .zip file. | defaults to undefined|
| **isBaseline** | [**boolean**] | **Is Baseline**: Indicates that the imported file represents a baseline scan that includes all findings and results. Importing as a baseline scan, which assumes a common set of scan policies are used when conducting a scan, will replace a device\&#39;s findings for a specific Benchmark. Applicable to ASR/ARF scans only.  | (optional) defaults to false|


### Return type

**DeviceScanResultsResponsePost**

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

 - **Content-Type**: multipart/form-data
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

