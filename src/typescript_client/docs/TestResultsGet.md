# TestResultsGet


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**systemId** | **number** | [Required] Unique eMASS identifier. Will need to provide correct number | [optional] [default to undefined]
**control** | **string** | [Read-Only] Control acronym associated with the test result. NIST SP 800-53 Revision 4 defined. | [optional] [default to undefined]
**cci** | **string** | [Required] CCI associated with test result. | [optional] [default to undefined]
**assessmentProcedure** | **string** | [Required] The Security Control Assessment Procedure being assessed. | [optional] [default to undefined]
**isInherited** | **boolean** | [Read-only] Indicates whether a test result is inherited. | [optional] [default to undefined]
**testedBy** | **string** | [Required] Last Name, First Name. 100 Characters. | [optional] [default to undefined]
**testDate** | **number** | [Required] Unix time format. | [optional] [default to undefined]
**description** | **string** | [Required] Include description of test result. 4000 Characters. | [optional] [default to undefined]
**type** | **string** | [Read-Only] Indicates the location in the Control Approval Chain when the test result is submitted. | [optional] [default to undefined]
**complianceStatus** | **string** | [Required] Test result compliance status | [optional] [default to undefined]

## Example

```typescript
import { TestResultsGet } from '@mitre/emass_client';

const instance: TestResultsGet = {
    systemId,
    control,
    cci,
    assessmentProcedure,
    isInherited,
    testedBy,
    testDate,
    description,
    type,
    complianceStatus,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
