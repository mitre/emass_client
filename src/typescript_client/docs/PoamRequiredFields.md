# PoamRequiredFields


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**status** | **string** | [Required] The POA&amp;M status | [optional] [default to undefined]
**vulnerabilityDescription** | **string** | [Required] Provide a description of the POA&amp;M Item. 2000 Characters. | [optional] [default to undefined]
**sourceIdentifyingVulnerability** | **string** | [Required] Include Source Identifying Vulnerability text. 2000 Characters. | [optional] [default to undefined]
**pocOrganization** | **string** | [Required] Organization/Office represented. 100 Characters. | [optional] [default to undefined]
**resources** | **string** | [Required] List of resources used. 250 Characters. | [optional] [default to undefined]
**identifiedInCFOAuditOrOtherReview** | **boolean** | [Required] If not specified, this field will be set to false because it does not accept a null value. VA only | [optional] [default to undefined]

## Example

```typescript
import { PoamRequiredFields } from '@mitre/emass_client';

const instance: PoamRequiredFields = {
    status,
    vulnerabilityDescription,
    sourceIdentifyingVulnerability,
    pocOrganization,
    resources,
    identifiedInCFOAuditOrOtherReview,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
