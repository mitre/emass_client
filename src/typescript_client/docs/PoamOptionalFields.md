# PoamOptionalFields


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**externalUid** | **string** | [Optional] Unique identifier external to the eMASS application for use with associating POA&amp;Ms. 100 Characters. | [optional] [default to undefined]
**controlAcronym** | **string** | [Optional] Control acronym associated with the POA&amp;M Item. NIST SP 800-53 Revision 4 defined. | [optional] [default to undefined]
**assessmentProcedure** | **string** | [Optional] The Security Control Assessment Procedure being associated with the POA&amp;M Item. | [optional] [default to undefined]
**securityChecks** | **string** | [Optional] Security Checks that are associated with the POA&amp;M. | [optional] [default to undefined]
**rawSeverity** | **string** | [Optional] Scan vulnerability ratting Values include the following options: (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**relevanceOfThreat** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**likelihood** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**impact** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**impactDescription** | **string** | [Optional] Include description of Security Control\&#39;s impact. | [optional] [default to undefined]
**residualRiskLevel** | **string** | [Optional] Values include the following options (Very Low, Low, Moderate,High,Very High) | [optional] [default to undefined]
**recommendations** | **string** | [Optional] Include recommendations. Character Limit &#x3D; 2,000. | [optional] [default to undefined]
**mitigations** | **string** | [Optional] Include mitigation explanation. 2000 Characters. | [optional] [default to undefined]
**resultingResidualRiskLevelAfterProposedMitigations** | **string** | [Optional] Indicate the risk level expected after any proposed mitigations are implemented. Proposed mitigations should be appropriately documented as POA&amp;M milestones. Navy only. | [optional] [default to undefined]
**predisposingConditions** | **string** | [Optional] A predisposing condition is a condition existing within an organization, a mission or business process, enterprise architecture, information system/PIT, or environment of operation, which affects (i.e., increases or decreases) the likelihood that threat events, once initiated, result in adverse impacts. Navy only. | [optional] [default to undefined]
**threatDescription** | **string** | [Optional] Describe the identified threat(s) and relevance to the information system. Navy only. | [optional] [default to undefined]
**devicesAffected** | **string** | [Optional] List any affected devices by hostname. If all devices in the information system are affected, state \&#39;system\&#39; or \&#39;all\&#39;. Navy only | [optional] [default to undefined]

## Example

```typescript
import { PoamOptionalFields } from '@mitre/emass_client';

const instance: PoamOptionalFields = {
    externalUid,
    controlAcronym,
    assessmentProcedure,
    securityChecks,
    rawSeverity,
    relevanceOfThreat,
    likelihood,
    impact,
    impactDescription,
    residualRiskLevel,
    recommendations,
    mitigations,
    resultingResidualRiskLevelAfterProposedMitigations,
    predisposingConditions,
    threatDescription,
    devicesAffected,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
