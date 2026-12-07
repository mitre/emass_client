# ControlsOptionalFields


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**implementationStatus** | **string** | [Optional] Implementation Status of the Security Control for the information system. | [optional] [default to undefined]
**severity** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**vulnerabiltySummary** | **string** | [Optional] Include vulnerability summary. Character Limit &#x3D; 2,000. | [optional] [default to undefined]
**recommendations** | **string** | [Optional] Include recommendations. Character Limit &#x3D; 2,000. | [optional] [default to undefined]
**relevanceOfThreat** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**likelihood** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**impact** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**impactDescription** | **string** | [Optional] Include description of Security Control\&#39;s impact. | [optional] [default to undefined]
**residualRiskLevel** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**testMethod** | **string** | [Optional] Identifies the assessment method / combination that will determine if the security requirements are implemented correctly. | [optional] [default to undefined]
**mitigations** | **string** | [Optional] Identify any mitigations in place for the Non-Compliant Security Control\&#39;s vulnerabilities. Character Limit &#x3D; 2,000. | [optional] [default to undefined]
**applicationLayer** | **string** | [Optional] If the Financial Management (Navy) overlay is applied to the system, this field appears and can be populated. Character Limit &#x3D; 2,000. Navy only. | [optional] [default to undefined]
**databaseLayer** | **string** | [Optional] If the Financial Management (Navy) overlay is applied to the system, this field appears and can be populated. Navy only. | [optional] [default to undefined]
**operatingSystemLayer** | **string** | [Optional] If the Financial Management (Navy) overlay is applied to the system, this field appears and can be populated. Navy only. | [optional] [default to undefined]

## Example

```typescript
import { ControlsOptionalFields } from '@mitre/emass_client';

const instance: ControlsOptionalFields = {
    implementationStatus,
    severity,
    vulnerabiltySummary,
    recommendations,
    relevanceOfThreat,
    likelihood,
    impact,
    impactDescription,
    residualRiskLevel,
    testMethod,
    mitigations,
    applicationLayer,
    databaseLayer,
    operatingSystemLayer,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
