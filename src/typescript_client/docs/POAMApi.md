# POAMApi

All URIs are relative to *http://localhost:4010*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**addPoamBySystemId**](#addpoambysystemid) | **POST** /api/systems/{systemId}/poams | Add one or many POA&amp;M items in a system|
|[**deletePoam**](#deletepoam) | **DELETE** /api/systems/{systemId}/poams | Remove one or many POA&amp;M items in a system|
|[**getSystemPoams**](#getsystempoams) | **GET** /api/systems/{systemId}/poams | Get one or many POA&amp;M items in a system|
|[**getSystemPoamsByPoamId**](#getsystempoamsbypoamid) | **GET** /api/systems/{systemId}/poams/{poamId} | Get POA&amp;M item by ID in a system|
|[**updatePoamBySystemId**](#updatepoambysystemid) | **PUT** /api/systems/{systemId}/poams | Update one or many POA&amp;M items in a system|

# **addPoamBySystemId**
> PoamResponsePostPutDelete addPoamBySystemId(poamRequestPostBodyItem)

Add a POA&M for given `systemId`  **Request Body Required Fields** <table>   <thead>     <tr><th><b>Field</b></th><th><b>Require/Condition</b></th></tr>   </thead>   <tbody>     <tr><td><code>status</code></td><td>Always (every POST)</td></tr>     <tr><td><code>vulnerabilityDescription</code></td><td>Always (every POST)</td></tr>     <tr><td><code>sourceIdentifyingVulnerability</code></td><td>Always (every POST)</td></tr>     <tr><td><code>pocOrganization</code></td><td>Always (every POST)</td></tr>     <tr><td><code>resources</code></td><td>Always (every POST)</td></tr>     <tr><td><code>identifiedInCFOAuditOrOtherReview</code></td><td>Required for VA. Optional for Army and USCG.</td></tr>     <tr><td><code>scheduledCompletionDate</code></td><td>Required for ongoing and completed POA&M items</td></tr>     <tr><td><code>pocFirstName</code></td><td>Only if Last Name, Email, or Phone Number have data</td></tr>     <tr><td><code>pocLastName</code></td><td>Only if First Name, Email, or Phone Number have data</td></tr>     <tr><td><code>pocEmail</code></td><td>Only if First Name, Last Name, or Phone Number have data</td></tr>     <tr><td><code>pocPhoneNumber</code></td><td>Only if First Name, Last Name, or Email have data</td></tr>     <tr><td><code>completionDate</code></td><td>For completed POA&M Item only</td></tr>     <tr><td><code>comments</code></td><td>For completed or Risk Accepted POA&M Items only</td></tr>   </tbody> </table>  **NOTE**: Certain eMASS instances also require the Risk Analysis fields to be populated:   - `severity`   - `relevanceOfThreat`   - `likelihood`   - `impact`   - `residualRiskLevel`   - `mitigations`  </br> **Business Rules**  The following rules apply to the Review Status `status` field value: <table>   <thead><tr><th><b>Value</b></th><th><b>Rule</b></th></tr></thead>   <tbody>     <tr><td><b>Not Approved</b></td><td>POA&M cannot be saved if Milestone Scheduled Completion Date exceeds POA&M Item Scheduled Completion Date</td></tr>     <tr><td><b>Approved</b></td><td>POA&M can only be saved if Milestone Scheduled Completion Date exceeds POA&M Item Scheduled Completion Date</td></tr>     <tr><td></td><td>Are required to have a Severity Value assigned</td></tr>     <tr><td><b>Completed</b> or <b>Ongoing</b></td><td>Cannot be saved without Milestones</td></tr>     <tr><td><b>Risk Accepted</b></td><td>POA&M Item cannot be saved with a Scheduled Completion Date <code>scheduledCompletionDate</code> or have Milestones</td></tr>     <tr><td><b>Approved</b> or <b>Completed</b> or <b>Ongoing</b></td><td>Cannot update Scheduled Completion Date</td></tr>  </tbody> </table>  **Additional Rules** - POA&M Item cannot be saved if associated Security Control or AP is inherited. - Completed POA&M Item cannot be saved if Completion Date (`completionDate`) is in the future. - POA&M Items cannot be updated if they are included in an active package. - Archived POA&M Items cannot be updated. - POA&M Items with a status of \"Not Applicable\" will be updated through test result creation. - If the Security Control or Assessment Procedure does not exist in the system, the POA&M Item maybe imported at the System Level.   **Fields Characters Limitation** - POA&M Item cannot be saved if the Point of Contact (POC) fields exceed 100 characters:   - `pocOrganization` `pocFirstName`, `pocLastName`, `pocEmail`, `pocPhoneNumber` - POA&M Item cannot be saved if Resources (`resource`) field exceeds 250 characters - POA&M Item cannot be saved if the following fields exceeds 2,000 characters:   - `mitigations`, `sourceIdentifyingVulnerability`, `comments`   - Milestones Field: `description` - POA&M Items cannot be saved if Milestone Description (`description`) exceeds 2,000 characters.

### Example

```typescript
import {
    POAMApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new POAMApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let poamRequestPostBodyItem: Array<PoamRequestPostBodyItem>; //Example request body to add POA&M(s) to a system (systemId)

const { status, data } = await apiInstance.addPoamBySystemId(
    systemId,
    poamRequestPostBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **poamRequestPostBodyItem** | **Array<PoamRequestPostBodyItem>**| Example request body to add POA&amp;M(s) to a system (systemId) | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**PoamResponsePostPutDelete**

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

# **deletePoam**
> PoamResponsePostPutDelete deletePoam(poamRequestDeleteBodyInner)

Remove the POA&M matching `systemId` path parameter and `poamId` Request Body<br>

### Example

```typescript
import {
    POAMApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new POAMApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let poamRequestDeleteBodyInner: Array<PoamRequestDeleteBodyInner>; //Delete the given POA&M Id

const { status, data } = await apiInstance.deletePoam(
    systemId,
    poamRequestDeleteBodyInner
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **poamRequestDeleteBodyInner** | **Array<PoamRequestDeleteBodyInner>**| Delete the given POA&amp;M Id | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**PoamResponsePostPutDelete**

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

# **getSystemPoams**
> PoamResponseGetSystems getSystemPoams()

Returns system(s) containing POA&M items for matching parameters.

### Example

```typescript
import {
    POAMApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new POAMApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let scheduledCompletionDateStart: string; //**Date Started**: Filter query by the scheduled completion start date (Unix date format). (optional) (default to undefined)
let scheduledCompletionDateEnd: string; //**Date Ended**: Filter query by the scheduled completion start date (Unix date format). (optional) (default to undefined)
let controlAcronyms: string; //**Control Acronym**: Filter query by given system acronym (single value or comma separated). (optional) (default to undefined)
let assessmentProcedures: string; //**Assessment Procedure**: Filter query by given Security Control Assessment Procedure (single value or comma separated). (optional) (default to undefined)
let ccis: string; //**CCI System**: Filter query by Control Correlation Identifiers (CCIs) (single value or comma separated). (optional) (default to undefined)
let systemOnly: boolean; //**Systems Only**: Indicates that only system(s) information is retrieved. (optional) (default to false)

const { status, data } = await apiInstance.getSystemPoams(
    systemId,
    scheduledCompletionDateStart,
    scheduledCompletionDateEnd,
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
| **scheduledCompletionDateStart** | [**string**] | **Date Started**: Filter query by the scheduled completion start date (Unix date format). | (optional) defaults to undefined|
| **scheduledCompletionDateEnd** | [**string**] | **Date Ended**: Filter query by the scheduled completion start date (Unix date format). | (optional) defaults to undefined|
| **controlAcronyms** | [**string**] | **Control Acronym**: Filter query by given system acronym (single value or comma separated). | (optional) defaults to undefined|
| **assessmentProcedures** | [**string**] | **Assessment Procedure**: Filter query by given Security Control Assessment Procedure (single value or comma separated). | (optional) defaults to undefined|
| **ccis** | [**string**] | **CCI System**: Filter query by Control Correlation Identifiers (CCIs) (single value or comma separated). | (optional) defaults to undefined|
| **systemOnly** | [**boolean**] | **Systems Only**: Indicates that only system(s) information is retrieved. | (optional) defaults to false|


### Return type

**PoamResponseGetSystems**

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

# **getSystemPoamsByPoamId**
> PoamResponseGetPoams getSystemPoamsByPoamId()

Returns system(s) containing POA&M items for matching parameters.

### Example

```typescript
import {
    POAMApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new POAMApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let poamId: number; //**POA&M Id**: The unique POA&M record identifier. (default to undefined)

const { status, data } = await apiInstance.getSystemPoamsByPoamId(
    systemId,
    poamId
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|
| **poamId** | [**number**] | **POA&amp;M Id**: The unique POA&amp;M record identifier. | defaults to undefined|


### Return type

**PoamResponseGetPoams**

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

# **updatePoamBySystemId**
> PoamResponsePostPutDelete updatePoamBySystemId(poamRequestPutBodyItem)

Update a POA&M for given `systemId`<br>  **Request Body Required Fields** <table>   <thead>     <tr><th><b>Field</b></th><th><b>Require/Condition</b></th></tr>   </thead>   <tbody>     <tr><td><code>poamId</code></td><td>Always (every PUT)</td></tr>     <tr><td><code>displayPoamId</code></td><td>Always (every PUT)</td></tr>     <tr><td><code>status</code></td><td>Always (every PUT)</td></tr>     <tr><td><code>vulnerabilityDescription</code></td><td>Always (every PUT)</td></tr>     <tr><td><code>sourceIdentifyingVulnerability</code></td><td>Always (every PUT)</td></tr>     <tr><td><code>pocOrganization</code></td><td>Always (every PUT)</td></tr>     <tr><td><code>resources</code></td><td>Always (every PUT)</td></tr>     <tr><td><code>identifiedInCFOAuditOrOtherReview</code></td><td>Required for VA. Optional for Army and USCG.</td></tr>     <tr><td><code>scheduledCompletionDate</code></td><td>Required for ongoing and completed POA&M items</td></tr>     <tr><td><code>pocFirstName</code></td><td>Only if Last Name, Email, or Phone Number have data</td></tr>     <tr><td><code>pocLastName</code></td><td>Only if First Name, Email, or Phone Number have data</td></tr>     <tr><td><code>pocEmail</code></td><td>Only if First Name, Last Name, or Phone Number have data</td></tr>     <tr><td><code>pocPhoneNumber</code></td><td>Only if First Name, Last Name, or Email have data</td></tr>     <tr><td><code>completionDate</code></td><td>For completed POA&M Item only</td></tr>     <tr><td><code>comments</code></td><td>For completed or Risk Accepted POA&M Items only</td></tr>   </tbody> </table>  **NOTES**: - Certain eMASS instances also require the Risk Analysis fields to be populated:   - `severity`   - `relevanceOfThreat`   - `likelihood`   - `impact`   - `residualRiskLevel`   - `mitigations` - To prevent uploading duplicate/undesired milestones through the POA&M PUT include an `isActive` field for the milestone and set it to equal to false `(isActive=false)`. </br>  **Business Rules:** See business rules for the POST endpoint

### Example

```typescript
import {
    POAMApi,
    Configuration
} from '@mitre/emass_client';

const configuration = new Configuration();
const apiInstance = new POAMApi(configuration);

let systemId: number; //**System Id**: The unique system record identifier. (default to undefined)
let poamRequestPutBodyItem: Array<PoamRequestPutBodyItem>; //Example request body for updating a POA&M for a system (systemId)

const { status, data } = await apiInstance.updatePoamBySystemId(
    systemId,
    poamRequestPutBodyItem
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **poamRequestPutBodyItem** | **Array<PoamRequestPutBodyItem>**| Example request body for updating a POA&amp;M for a system (systemId) | |
| **systemId** | [**number**] | **System Id**: The unique system record identifier. | defaults to undefined|


### Return type

**PoamResponsePostPutDelete**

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

