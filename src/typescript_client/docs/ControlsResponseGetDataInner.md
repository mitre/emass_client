# ControlsResponseGetDataInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**systemId** | **number** | [Required] Unique eMASS system identifier. | [optional] [default to undefined]
**acronym** | **string** | [Required] Acronym of the system record. | [optional] [default to undefined]
**responsibleEntities** | **string** | [Required] Include written description of Responsible Entities that are responsible for the Security Control. Character Limit 2,000. | [optional] [default to undefined]
**controlDesignation** | **string** | [Required] Control designations | [optional] [default to undefined]
**estimatedCompletionDate** | **number** | [Required] Field is required for Implementation Plan. Unix time format. | [optional] [default to undefined]
**implementationNarrative** | **string** | [Required] Includes security control comments. Character Limit 2,000. | [optional] [default to undefined]
**commonControlProvider** | **string** | [Conditional] Indicate the type of Common Control Provider for an Inherited Security Control. | [optional] [default to undefined]
**naJustification** | **string** | [Conditional] Provide justification for Security Controls deemed Not Applicable to the system. | [optional] [default to undefined]
**slcmCriticality** | **string** | [Conditional] Criticality of Security Control regarding SLCM. Character Limit &#x3D; 2,000. | [optional] [default to undefined]
**slcmFrequency** | **string** | [Conditional] SLCM frequency | [optional] [default to undefined]
**slcmMethod** | **string** | [Conditional] SLCM method utilized | [optional] [default to undefined]
**slcmReporting** | **string** | [Conditional] Method for reporting Security Control for SLCM. Character Limit &#x3D; 2,000. | [optional] [default to undefined]
**slcmTracking** | **string** | [Conditional] How Non-Compliant Security Controls will be tracked for SLCM. Character Limit &#x3D; 2,000. | [optional] [default to undefined]
**slcmComments** | **string** | [Conditional] Additional comments for Security Control regarding SLCM. Character Limit &#x3D; 4,000. | [optional] [default to undefined]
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
**name** | **string** | [Read-only] Name of the system record. | [optional] [default to undefined]
**ccis** | **string** | [Read-only] Comma separated list of CCIs associated with the control. | [optional] [default to undefined]
**isInherited** | **boolean** | [Read-only] Indicates whether a control is inherited. | [optional] [default to undefined]
**modifiedByOverlays** | **string** | [Read-only] List of overlays that affect the control. | [optional] [default to undefined]
**includedStatus** | **string** | [Read-only] Indicates the manner by which a control was included in the system\&#39;s categorization. | [optional] [default to undefined]
**complianceStatus** | **string** | [Read-only] Compliance of the control. | [optional] [default to undefined]

## Example

```typescript
import { ControlsResponseGetDataInner } from '@mitre/emass_client';

const instance: ControlsResponseGetDataInner = {
    systemId,
    acronym,
    responsibleEntities,
    controlDesignation,
    estimatedCompletionDate,
    implementationNarrative,
    commonControlProvider,
    naJustification,
    slcmCriticality,
    slcmFrequency,
    slcmMethod,
    slcmReporting,
    slcmTracking,
    slcmComments,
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
    name,
    ccis,
    isInherited,
    modifiedByOverlays,
    includedStatus,
    complianceStatus,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
