# ArtifactsResponseGetDataInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**systemId** | **number** | [Required] Unique eMASS system identifier. | [optional] [default to undefined]
**filename** | **string** | [Required] File name should match exactly one file within the provided zip file. 1000 Characters. or Application/zip file. Max 30MB per artifact.  | [optional] [default to undefined]
**isTemplate** | **boolean** | [Required] Indicates whether an artifact template. | [optional] [default to undefined]
**type** | **string** | [Required] Artifact type options | [optional] [default to undefined]
**category** | **string** | [Required] Artifact category options | [optional] [default to undefined]
**isInherited** | **boolean** | [Read-only] Indicates whether an artifact is inherited. | [optional] [default to undefined]
**ccis** | **string** | [Read-Only] CCI mapping for Assessment Procedures associated with the artifact. | [optional] [default to undefined]
**mimeContentType** | **string** | [Read-Only] Standard MIME content type derived from file extension. | [optional] [default to undefined]
**fileSize** | **string** | [Read-Only] File size of attached artifact. | [optional] [default to undefined]
**name** | **string** | [Optional] Artifact name. Character Limit &#x3D; 100. | [optional] [default to undefined]
**description** | **string** | [Optional] Artifact description. 10,000 Characters. | [optional] [default to undefined]
**referencePageNumber** | **string** | [Optional] Artifact reference page number. 50 Characters. | [optional] [default to undefined]
**assessmentProcedures** | **string** | [Optional] The Security Control Assessment Procedure being associated with the artifact. | [optional] [default to undefined]
**controls** | **string** | [Optional] Control acronym associated with the artifact. NIST SP 800-53 Revision 4 defined. | [optional] [default to undefined]
**expirationDate** | **number** | [Optional] Date Artifact expires and requires review. In Unix Date format. | [optional] [default to undefined]
**lastReviewedDate** | **number** | [Optional] Date Artifact was last reviewed. Unix time format. | [optional] [default to undefined]
**signedDate** | **number** | [Optional] Date artifact was signed. Unix time format. | [optional] [default to undefined]

## Example

```typescript
import { ArtifactsResponseGetDataInner } from '@mitre/emass_client';

const instance: ArtifactsResponseGetDataInner = {
    systemId,
    filename,
    isTemplate,
    type,
    category,
    isInherited,
    ccis,
    mimeContentType,
    fileSize,
    name,
    description,
    referencePageNumber,
    assessmentProcedures,
    controls,
    expirationDate,
    lastReviewedDate,
    signedDate,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
