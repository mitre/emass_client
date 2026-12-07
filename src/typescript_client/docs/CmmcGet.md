# CmmcGet


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**operation** | **string** | [Read-Only] Indicates the action that should be taken on the assessment record since the provided sinceDate. | [optional] [default to undefined]
**hqOrganizationName** | **string** | [Read-Only] The name of the DIB Company. | [optional] [default to undefined]
**uei** | **string** | [Read-Only] The Unique Entity Identifier assigned to the DIB Company. | [optional] [default to undefined]
**oscName** | **string** | [Read-Only] The name of the Organization Seeking Certification. | [optional] [default to undefined]
**highestLevelOwnerCageCode** | **string** | [Read-Only] Identifies the highest-level CAGE Code associated with a given organization. | [optional] [default to undefined]
**cageCodesInScope** | **string** | [Read-Only] The five position code(s) associated with the Organization Seeking Certification (OSC). | [optional] [default to undefined]
**numberOfEmployees** | **number** | [Read-Only] The number of employees affiliated with the Organization Seeking Certification. | [optional] [default to undefined]
**scope** | **string** | [Read-Only] The scope of the OSC assessment. | [optional] [default to undefined]
**scopeDescription** | **string** | [Read-Only] Brief description of the scope of the OSC assessment | [optional] [default to undefined]
**assessmentStandard** | **string** | [Read-Only] Version of the CMMC Model used as part of the assessment. | [optional] [default to undefined]
**assessmentId** | **string** | [Read-Only] Unique identifier for the assessment/certificate. | [optional] [default to undefined]
**cmmcUid** | **string** | [Read-Only] Identifies the unique ID that is associated with a given CMMC certification for an organization. | [optional] [default to undefined]
**overallScore** | **number** | [Read-Only] Identifies the overall calculated score for the assessment based on the assigned values to each applicable security requirement. | [optional] [default to undefined]
**cmmcStatus** | **string** | [Read-Only] The status of the CMMC certification. | [optional] [default to undefined]
**cmmcStatusDate** | **number** | [Read-Only] Date of the CMMC status. | [optional] [default to undefined]
**cmmcStatusExpirationDate** | **number** | [Read-Only] Expiration date of the CMMC status. | [optional] [default to undefined]

## Example

```typescript
import { CmmcGet } from '@mitre/emass_client';

const instance: CmmcGet = {
    operation,
    hqOrganizationName,
    uei,
    oscName,
    highestLevelOwnerCageCode,
    cageCodesInScope,
    numberOfEmployees,
    scope,
    scopeDescription,
    assessmentStandard,
    assessmentId,
    cmmcUid,
    overallScore,
    cmmcStatus,
    cmmcStatusDate,
    cmmcStatusExpirationDate,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
