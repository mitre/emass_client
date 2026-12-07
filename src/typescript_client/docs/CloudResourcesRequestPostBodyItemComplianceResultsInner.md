# CloudResourcesRequestPostBodyItemComplianceResultsInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**cspPolicyDefinitionId** | **string** | [Required] Unique identifier/compliance namespace for CSP/Resource\&#39;s policy definition/compliance check | [default to undefined]
**policyDefinitionTitle** | **string** | [Required] Friendly policy/compliance check title. Recommend short title | [default to undefined]
**isCompliant** | **boolean** | [Required] Compliance status of the policy for the identified cloud resource | [default to undefined]
**complianceCheckTimestamp** | **number** | [Optional] Unix date format | [optional] [default to undefined]
**control** | **string** | [Optional] Comma separated correlation to Security Control (e.g. exact NIST Control acronym) | [optional] [default to undefined]
**assessmentProcedure** | **string** | [Optional] Comma separated correlation to Assessment Procedure (i.e. CCI number for DoD Control Set) | [optional] [default to undefined]
**complianceReason** | **string** | [Optional] Reason/comments for compliance result | [optional] [default to undefined]
**policyDeploymentName** | **string** | [Optional] Name of policy deployment | [optional] [default to undefined]
**policyDeploymentVersion** | **string** | [Optional] Version of policy deployment | [optional] [default to undefined]
**severity** | **string** | [Optional] Severity value | [optional] [default to undefined]

## Example

```typescript
import { CloudResourcesRequestPostBodyItemComplianceResultsInner } from '@mitre/emass_client';

const instance: CloudResourcesRequestPostBodyItemComplianceResultsInner = {
    cspPolicyDefinitionId,
    policyDefinitionTitle,
    isCompliant,
    complianceCheckTimestamp,
    control,
    assessmentProcedure,
    complianceReason,
    policyDeploymentName,
    policyDeploymentVersion,
    severity,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
