# CloudResourcesRequestPostBodyItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**provider** | **string** | [Required] Cloud service provider name | [default to undefined]
**resourceId** | **string** | [Required] Unique identifier/resource namespace for policy compliance result | [default to undefined]
**resourceName** | **string** | [Required] Friendly name of Cloud resource | [default to undefined]
**resourceType** | **string** | [Required] Type of Cloud resource | [default to undefined]
**initiatedBy** | **string** | [Optional] Email of POC | [optional] [default to undefined]
**cspAccountId** | **string** | [Optional] System/owner\&#39;s CSP account ID/number | [optional] [default to undefined]
**cspRegion** | **string** | [Optional] CSP region of system | [optional] [default to undefined]
**isBaseline** | **boolean** | [Optional] True/false flag for providing results as baseline. If true, all existing compliance results for the resourceId will be replaced by results in the current call | [optional] [default to undefined]
**tags** | [**CloudResourcesRequestPostBodyItemTags**](CloudResourcesRequestPostBodyItemTags.md) |  | [optional] [default to undefined]
**complianceResults** | [**Array&lt;CloudResourcesRequestPostBodyItemComplianceResultsInner&gt;**](CloudResourcesRequestPostBodyItemComplianceResultsInner.md) |  | [optional] [default to undefined]

## Example

```typescript
import { CloudResourcesRequestPostBodyItem } from '@mitre/emass_client';

const instance: CloudResourcesRequestPostBodyItem = {
    provider,
    resourceId,
    resourceName,
    resourceType,
    initiatedBy,
    cspAccountId,
    cspRegion,
    isBaseline,
    tags,
    complianceResults,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
