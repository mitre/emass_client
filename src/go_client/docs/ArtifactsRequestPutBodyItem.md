# ArtifactsRequestPutBodyItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filename** | Pointer to **string** | [Required] File name should match exactly one file within the provided zip file. 1000 Characters. or Application/zip file. Max 30MB per artifact.  | [optional] 
**IsTemplate** | Pointer to **NullableBool** | [Required] Indicates whether an artifact template. | [optional] 
**Type** | Pointer to **string** | [Required] Artifact type options | [optional] 
**Category** | Pointer to **string** | [Required] Artifact category options | [optional] 
**Name** | Pointer to **NullableString** | [Optional] Artifact name. Character Limit &#x3D; 100. | [optional] 
**Description** | Pointer to **NullableString** | [Optional] Artifact description. 10,000 Characters. | [optional] 
**ReferencePageNumber** | Pointer to **NullableString** | [Optional] Artifact reference page number. 50 Characters. | [optional] 
**AssessmentProcedures** | Pointer to **string** | [Optional] The Security Control Assessment Procedure being associated with the artifact. | [optional] 
**Controls** | Pointer to **NullableString** | [Optional] Control acronym associated with the artifact. NIST SP 800-53 Revision 4 defined. | [optional] 
**ExpirationDate** | Pointer to **NullableInt64** | [Optional] Date Artifact expires and requires review. In Unix Date format. | [optional] 
**LastReviewedDate** | Pointer to **NullableInt64** | [Optional] Date Artifact was last reviewed. Unix time format. | [optional] 
**SignedDate** | Pointer to **NullableInt64** | [Optional] Date artifact was signed. Unix time format. | [optional] 

## Methods

### NewArtifactsRequestPutBodyItem

`func NewArtifactsRequestPutBodyItem() *ArtifactsRequestPutBodyItem`

NewArtifactsRequestPutBodyItem instantiates a new ArtifactsRequestPutBodyItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewArtifactsRequestPutBodyItemWithDefaults

`func NewArtifactsRequestPutBodyItemWithDefaults() *ArtifactsRequestPutBodyItem`

NewArtifactsRequestPutBodyItemWithDefaults instantiates a new ArtifactsRequestPutBodyItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilename

`func (o *ArtifactsRequestPutBodyItem) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *ArtifactsRequestPutBodyItem) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *ArtifactsRequestPutBodyItem) SetFilename(v string)`

SetFilename sets Filename field to given value.

### HasFilename

`func (o *ArtifactsRequestPutBodyItem) HasFilename() bool`

HasFilename returns a boolean if a field has been set.

### GetIsTemplate

`func (o *ArtifactsRequestPutBodyItem) GetIsTemplate() bool`

GetIsTemplate returns the IsTemplate field if non-nil, zero value otherwise.

### GetIsTemplateOk

`func (o *ArtifactsRequestPutBodyItem) GetIsTemplateOk() (*bool, bool)`

GetIsTemplateOk returns a tuple with the IsTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsTemplate

`func (o *ArtifactsRequestPutBodyItem) SetIsTemplate(v bool)`

SetIsTemplate sets IsTemplate field to given value.

### HasIsTemplate

`func (o *ArtifactsRequestPutBodyItem) HasIsTemplate() bool`

HasIsTemplate returns a boolean if a field has been set.

### SetIsTemplateNil

`func (o *ArtifactsRequestPutBodyItem) SetIsTemplateNil(b bool)`

 SetIsTemplateNil sets the value for IsTemplate to be an explicit nil

### UnsetIsTemplate
`func (o *ArtifactsRequestPutBodyItem) UnsetIsTemplate()`

UnsetIsTemplate ensures that no value is present for IsTemplate, not even an explicit nil
### GetType

`func (o *ArtifactsRequestPutBodyItem) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ArtifactsRequestPutBodyItem) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ArtifactsRequestPutBodyItem) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ArtifactsRequestPutBodyItem) HasType() bool`

HasType returns a boolean if a field has been set.

### GetCategory

`func (o *ArtifactsRequestPutBodyItem) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *ArtifactsRequestPutBodyItem) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *ArtifactsRequestPutBodyItem) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *ArtifactsRequestPutBodyItem) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetName

`func (o *ArtifactsRequestPutBodyItem) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ArtifactsRequestPutBodyItem) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ArtifactsRequestPutBodyItem) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ArtifactsRequestPutBodyItem) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *ArtifactsRequestPutBodyItem) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *ArtifactsRequestPutBodyItem) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetDescription

`func (o *ArtifactsRequestPutBodyItem) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ArtifactsRequestPutBodyItem) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ArtifactsRequestPutBodyItem) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ArtifactsRequestPutBodyItem) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *ArtifactsRequestPutBodyItem) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *ArtifactsRequestPutBodyItem) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetReferencePageNumber

`func (o *ArtifactsRequestPutBodyItem) GetReferencePageNumber() string`

GetReferencePageNumber returns the ReferencePageNumber field if non-nil, zero value otherwise.

### GetReferencePageNumberOk

`func (o *ArtifactsRequestPutBodyItem) GetReferencePageNumberOk() (*string, bool)`

GetReferencePageNumberOk returns a tuple with the ReferencePageNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferencePageNumber

`func (o *ArtifactsRequestPutBodyItem) SetReferencePageNumber(v string)`

SetReferencePageNumber sets ReferencePageNumber field to given value.

### HasReferencePageNumber

`func (o *ArtifactsRequestPutBodyItem) HasReferencePageNumber() bool`

HasReferencePageNumber returns a boolean if a field has been set.

### SetReferencePageNumberNil

`func (o *ArtifactsRequestPutBodyItem) SetReferencePageNumberNil(b bool)`

 SetReferencePageNumberNil sets the value for ReferencePageNumber to be an explicit nil

### UnsetReferencePageNumber
`func (o *ArtifactsRequestPutBodyItem) UnsetReferencePageNumber()`

UnsetReferencePageNumber ensures that no value is present for ReferencePageNumber, not even an explicit nil
### GetAssessmentProcedures

`func (o *ArtifactsRequestPutBodyItem) GetAssessmentProcedures() string`

GetAssessmentProcedures returns the AssessmentProcedures field if non-nil, zero value otherwise.

### GetAssessmentProceduresOk

`func (o *ArtifactsRequestPutBodyItem) GetAssessmentProceduresOk() (*string, bool)`

GetAssessmentProceduresOk returns a tuple with the AssessmentProcedures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssessmentProcedures

`func (o *ArtifactsRequestPutBodyItem) SetAssessmentProcedures(v string)`

SetAssessmentProcedures sets AssessmentProcedures field to given value.

### HasAssessmentProcedures

`func (o *ArtifactsRequestPutBodyItem) HasAssessmentProcedures() bool`

HasAssessmentProcedures returns a boolean if a field has been set.

### GetControls

`func (o *ArtifactsRequestPutBodyItem) GetControls() string`

GetControls returns the Controls field if non-nil, zero value otherwise.

### GetControlsOk

`func (o *ArtifactsRequestPutBodyItem) GetControlsOk() (*string, bool)`

GetControlsOk returns a tuple with the Controls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControls

`func (o *ArtifactsRequestPutBodyItem) SetControls(v string)`

SetControls sets Controls field to given value.

### HasControls

`func (o *ArtifactsRequestPutBodyItem) HasControls() bool`

HasControls returns a boolean if a field has been set.

### SetControlsNil

`func (o *ArtifactsRequestPutBodyItem) SetControlsNil(b bool)`

 SetControlsNil sets the value for Controls to be an explicit nil

### UnsetControls
`func (o *ArtifactsRequestPutBodyItem) UnsetControls()`

UnsetControls ensures that no value is present for Controls, not even an explicit nil
### GetExpirationDate

`func (o *ArtifactsRequestPutBodyItem) GetExpirationDate() int64`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *ArtifactsRequestPutBodyItem) GetExpirationDateOk() (*int64, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *ArtifactsRequestPutBodyItem) SetExpirationDate(v int64)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *ArtifactsRequestPutBodyItem) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.

### SetExpirationDateNil

`func (o *ArtifactsRequestPutBodyItem) SetExpirationDateNil(b bool)`

 SetExpirationDateNil sets the value for ExpirationDate to be an explicit nil

### UnsetExpirationDate
`func (o *ArtifactsRequestPutBodyItem) UnsetExpirationDate()`

UnsetExpirationDate ensures that no value is present for ExpirationDate, not even an explicit nil
### GetLastReviewedDate

`func (o *ArtifactsRequestPutBodyItem) GetLastReviewedDate() int64`

GetLastReviewedDate returns the LastReviewedDate field if non-nil, zero value otherwise.

### GetLastReviewedDateOk

`func (o *ArtifactsRequestPutBodyItem) GetLastReviewedDateOk() (*int64, bool)`

GetLastReviewedDateOk returns a tuple with the LastReviewedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastReviewedDate

`func (o *ArtifactsRequestPutBodyItem) SetLastReviewedDate(v int64)`

SetLastReviewedDate sets LastReviewedDate field to given value.

### HasLastReviewedDate

`func (o *ArtifactsRequestPutBodyItem) HasLastReviewedDate() bool`

HasLastReviewedDate returns a boolean if a field has been set.

### SetLastReviewedDateNil

`func (o *ArtifactsRequestPutBodyItem) SetLastReviewedDateNil(b bool)`

 SetLastReviewedDateNil sets the value for LastReviewedDate to be an explicit nil

### UnsetLastReviewedDate
`func (o *ArtifactsRequestPutBodyItem) UnsetLastReviewedDate()`

UnsetLastReviewedDate ensures that no value is present for LastReviewedDate, not even an explicit nil
### GetSignedDate

`func (o *ArtifactsRequestPutBodyItem) GetSignedDate() int64`

GetSignedDate returns the SignedDate field if non-nil, zero value otherwise.

### GetSignedDateOk

`func (o *ArtifactsRequestPutBodyItem) GetSignedDateOk() (*int64, bool)`

GetSignedDateOk returns a tuple with the SignedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignedDate

`func (o *ArtifactsRequestPutBodyItem) SetSignedDate(v int64)`

SetSignedDate sets SignedDate field to given value.

### HasSignedDate

`func (o *ArtifactsRequestPutBodyItem) HasSignedDate() bool`

HasSignedDate returns a boolean if a field has been set.

### SetSignedDateNil

`func (o *ArtifactsRequestPutBodyItem) SetSignedDateNil(b bool)`

 SetSignedDateNil sets the value for SignedDate to be an explicit nil

### UnsetSignedDate
`func (o *ArtifactsRequestPutBodyItem) UnsetSignedDate()`

UnsetSignedDate ensures that no value is present for SignedDate, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


