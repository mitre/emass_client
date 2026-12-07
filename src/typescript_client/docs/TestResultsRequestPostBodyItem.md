# TestResultsRequestPostBodyItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**testedBy** | **string** | [Required] Last Name, First Name. 100 Characters. | [default to undefined]
**testDate** | **number** | [Required] Unix time format. | [default to undefined]
**description** | **string** | [Required] Include description of test result. 4000 Characters. | [default to undefined]
**complianceStatus** | **string** | [Required] Test result compliance status | [default to undefined]
**assessmentProcedure** | **string** | [Required] The Security Control Assessment Procedure being assessed. | [default to undefined]

## Example

```typescript
import { TestResultsRequestPostBodyItem } from '@mitre/emass_client';

const instance: TestResultsRequestPostBodyItem = {
    testedBy,
    testDate,
    description,
    complianceStatus,
    assessmentProcedure,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
