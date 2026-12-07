# ControlsRequiredFields


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**acronym** | **string** | [Required] Acronym of the system record. | [optional] [default to undefined]
**responsibleEntities** | **string** | [Required] Include written description of Responsible Entities that are responsible for the Security Control. Character Limit 2,000. | [optional] [default to undefined]
**controlDesignation** | **string** | [Required] Control designations | [optional] [default to undefined]
**estimatedCompletionDate** | **number** | [Required] Field is required for Implementation Plan. Unix time format. | [optional] [default to undefined]
**implementationNarrative** | **string** | [Required] Includes security control comments. Character Limit 2,000. | [optional] [default to undefined]

## Example

```typescript
import { ControlsRequiredFields } from '@mitre/emass_client';

const instance: ControlsRequiredFields = {
    acronym,
    responsibleEntities,
    controlDesignation,
    estimatedCompletionDate,
    implementationNarrative,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
