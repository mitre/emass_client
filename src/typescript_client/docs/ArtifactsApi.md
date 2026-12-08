# ArtifactsApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**addArtifactsBySystemId**](#addartifactsbysystemid) | **POST** /api/systems/{systemId}/artifacts | Add one or many artifacts in a system|
|[**deleteArtifact**](#deleteartifact) | **DELETE** /api/systems/{systemId}/artifacts | Remove one or many artifacts in a system|
|[**getSystemArtifacts**](#getsystemartifacts) | **GET** /api/systems/{systemId}/artifacts | Get one or many artifacts in a system|
|[**updateArtifactBySystemId**](#updateartifactbysystemid) | **PUT** /api/systems/{systemId}/artifacts | Update one or many artifacts in a system|

# **addArtifactsBySystemId**
> ArtifactsResponsePutPost addArtifactsBySystemId()

<strong>Information About Adding Artifacts</strong><br>  The body of a request through the Artifacts POST endpoint accepts a single binary file. Two Artifact POST methods are currently accepted: individual and bulk. Filename uniqueness within an eMASS system will be enforced by the API for both methods. <br><br> For POST requests that should result in a single artifact, the request should include the file. <br><br> For POST requests that should result in the creation of many artifacts, the request should include a single file with the extension \".zip\" only and the parameter isBulk should be set to true. This .zip file should contain one or more files corresponding to existing artifacts or new artifacts that will be created upon successful receipt. <br><br> Upon successful receipt of one or many artifacts, if a file is matched via filename to an artifact existing within the application, the file associated with the artifact will be updated. If no artifact is matched via filename to the application, a new artifact will be created with the following default values. Any values not specified below will be null <ul>   <li>isTemplate: false</li>   <li>type: Other</li>   <li>category: Evidence</li> </ul>  To update values other than the file itself, please submit a PUT request.<br>  <strong>Business Rules</strong><br>  Artifact cannot be saved if the fields below exceed the following character limits: <ul>   <li>Filename - 1,000 characters</li>   <li>Name - 100 characters</li>   <li>Description - 10,000 characters</li>   <li>Reference Page Number - 50 characters</li> </ul>  Artifact version cannot be saved if an Artifact with the same file name (filename) already exist in the system.  Artifact cannot be saved if the file size exceeds 30MB.  Artifact cannot be saved if the following fields are missing data: <ul>   <li>Filename (filename)</li>   <li>Type (type)</li>   <li>Category (category)</li> </ul> Artifact cannot be saved if the Last Review Date (`lastReviewedDate`) is set in the future.

### Example

```typescript
import {
    ArtifactsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new ArtifactsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let filename: File; //The file to upload. Must be a .zip file if isBulk is set to true, otherwise any acceptable artifact file. Max 30MB per artifact. (default to undefined)
let isBulk: boolean; //**Is Bulk**: If no value is specified, the default is false, and an individual artifact file is expected. When set to true, a .zip file is expected which can contain multiple artifact files.  (optional) (default to false)
let isTemplate: boolean; //Is the artifact a template?  Indicates whether an artifact is a template (optional) (default to undefined)
let type: string; //The type of artifact. Possible values are:  Procedure, Diagram, Policy, Labor, Document, Image, Other, Scan Result, Auditor Report. May also accept custom artifact type values set by system administrators. (optional) (default to undefined)
let category: string; //The category of artifact. Possible values are:  Implementation Guidance, Evidence.  May also accept custom artifact category values set by system administrators. (optional) (default to undefined)

const { status, data } = await apiInstance.addArtifactsBySystemId(
    systemId,
    filename,
    isBulk,
    isTemplate,
    type,
    category
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **filename** | [**File**] | The file to upload. Must be a .zip file if isBulk is set to true, otherwise any acceptable artifact file. Max 30MB per artifact. | defaults to undefined|
| **isBulk** | [**boolean**] | **Is Bulk**: If no value is specified, the default is false, and an individual artifact file is expected. When set to true, a .zip file is expected which can contain multiple artifact files.  | (optional) defaults to false|
| **isTemplate** | [**boolean**] | Is the artifact a template?  Indicates whether an artifact is a template | (optional) defaults to undefined|
| **type** | [**string**] | The type of artifact. Possible values are:  Procedure, Diagram, Policy, Labor, Document, Image, Other, Scan Result, Auditor Report. May also accept custom artifact type values set by system administrators. | (optional) defaults to undefined|
| **category** | [**string**] | The category of artifact. Possible values are:  Implementation Guidance, Evidence.  May also accept custom artifact category values set by system administrators. | (optional) defaults to undefined|


### Return type

**ArtifactsResponsePutPost**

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

# **deleteArtifact**
> ArtifactsResponseDel deleteArtifact(artifactsRequestDeleteBodyInner)

Remove the Artifact(s) matching `systemId` path parameter and request body artifact(s) file name<br><br>

### Example

```typescript
import {
    ArtifactsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new ArtifactsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let artifactsRequestDeleteBodyInner: Array<ArtifactsRequestDeleteBodyInner>; //Delete artifact files for the given System Id

const { status, data } = await apiInstance.deleteArtifact(
    systemId,
    artifactsRequestDeleteBodyInner
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **artifactsRequestDeleteBodyInner** | **Array<ArtifactsRequestDeleteBodyInner>**| Delete artifact files for the given System Id | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**ArtifactsResponseDel**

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

# **getSystemArtifacts**
> ArtifactsResponseGet getSystemArtifacts()

Returns selected artifacts matching parameters to include the file name containing the artifacts.

### Example

```typescript
import {
    ArtifactsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new ArtifactsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let filename: string; //**File Name**: The file name (to include file-extension). (optional) (default to undefined)
let controlAcronyms: string; //**Control Acronym**: Filter query by given system acronym (single value or comma separated). (optional) (default to undefined)
let assessmentProcedures: string; //**Assessment Procedure**: Filter query by given Security Control Assessment Procedure (single value or comma separated). (optional) (default to undefined)
let ccis: string; //**CCI System**: Filter query by Control Correlation Identifiers (CCIs) (single value or comma separated). (optional) (default to undefined)
let systemOnly: boolean; //**Systems Only**: Indicates that only system(s) information is retrieved. (optional) (default to false)

const { status, data } = await apiInstance.getSystemArtifacts(
    systemId,
    filename,
    controlAcronyms,
    assessmentProcedures,
    ccis,
    systemOnly
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **filename** | [**string**] | **File Name**: The file name (to include file-extension). | (optional) defaults to undefined|
| **controlAcronyms** | [**string**] | **Control Acronym**: Filter query by given system acronym (single value or comma separated). | (optional) defaults to undefined|
| **assessmentProcedures** | [**string**] | **Assessment Procedure**: Filter query by given Security Control Assessment Procedure (single value or comma separated). | (optional) defaults to undefined|
| **ccis** | [**string**] | **CCI System**: Filter query by Control Correlation Identifiers (CCIs) (single value or comma separated). | (optional) defaults to undefined|
| **systemOnly** | [**boolean**] | **Systems Only**: Indicates that only system(s) information is retrieved. | (optional) defaults to false|


### Return type

**ArtifactsResponseGet**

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

# **updateArtifactBySystemId**
> ArtifactsResponsePutPost updateArtifactBySystemId(artifactsRequestPutBodyItem)

Updates an artifact for given `systemId` path parameter<br><br> **Request Body Required Fields** - `filename` - `isTemplate` - `type` - `category`  The example request provides all optional fields  <strong>Information About Updating Artifacts</strong><br>  The PUT request will replace all existing data with the field/value combinations included in the request body.  If any fields are not included, the absent fields will become null.  The fields `name` and `isTemplate` are non-nullable fields. If not specified in the PUT command they will default to the following:   - `name=filename`   - `isTemplate=false`  Also, note that one-to-many fields (`controls` and `ccis`) will also be replaced with the values specified in the PUT.  If existing `control or cci` mappings exist in eMASS, the values in the PUT will not append, but rather replace all existing control and cci mappings with the values in the request body.

### Example

```typescript
import {
    ArtifactsApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new ArtifactsApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let artifactsRequestPutBodyItem: Array<ArtifactsRequestPutBodyItem>; //See `information` above for additional instructions

const { status, data } = await apiInstance.updateArtifactBySystemId(
    systemId,
    artifactsRequestPutBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **artifactsRequestPutBodyItem** | **Array<ArtifactsRequestPutBodyItem>**| See &#x60;information&#x60; above for additional instructions | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**ArtifactsResponsePutPost**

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

