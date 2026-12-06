# SwBaselineRequestPutBodyItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SoftwareId** | Pointer to **NullableString** | [Read-Only] GUID identifying the specific software asset. | [optional] 
**SoftwareVendor** | Pointer to **string** | [Required] Vendor of the software asset. | [optional] 
**SoftwareName** | Pointer to **string** | [Required] Name of the software asset. | [optional] 
**Version** | Pointer to **string** | [Required] Version of the software asset. | [optional] 
**ApprovalDate** | Pointer to **NullableInt64** | [Conditional] Approval date of the software asset. If Approval Status is set to \&quot;Unapproved\&quot; or \&quot;In Progress\&quot;, Approval Date will be set to null. | [optional] 
**SoftwareType** | Pointer to **NullableString** | [Optional] Type of the software asset. | [optional] 
**ParentSystem** | Pointer to **NullableString** | [Optional] Parent system of the software asset. | [optional] 
**Subsystem** | Pointer to **NullableString** | [Optional] Subsystem of the software asset. | [optional] 
**Network** | Pointer to **NullableString** | [Optional] Network of the software asset. | [optional] 
**HostingEnvironment** | Pointer to **NullableString** | [Optional] Hosting environment of the software asset. | [optional] 
**SoftwareDependencies** | Pointer to **NullableString** | [Optional] Dependencies of the software asset. | [optional] 
**CryptographicHash** | Pointer to **NullableString** | [Optional] Cryptographic hash of the software asset. | [optional] 
**InServiceData** | Pointer to **NullableString** | [Optional] In-service data of the software asset. | [optional] 
**ItBudgetUii** | Pointer to **NullableString** | [Optional] IT budget UII of the software asset. | [optional] 
**FiscalYear** | Pointer to **NullableString** | [Optional] Fiscal year (FY) of the software asset. | [optional] 
**PopEndDate** | Pointer to **NullableInt64** | [Optional] Period of performance (POP) end date of the software asset. | [optional] 
**LicenseOrContract** | Pointer to **NullableString** | [Optional] License or contract number of the software asset. | [optional] 
**LicenseTerm** | Pointer to **NullableString** | [Optional] License term of the software asset. | [optional] 
**CostPerLicense** | Pointer to **NullableFloat64** | [Optional] Cost per license of the software asset. Number will be converted to display 2 decimal points. | [optional] 
**TotalLicenses** | Pointer to **NullableInt64** | [Optional] Total licenses of the software asset. | [optional] 
**TotalLicenseCost** | Pointer to **NullableFloat64** | [Optional] Total license cost of the software asset. Number will be converted to display 2 decimal points. | [optional] 
**LicensesUsed** | Pointer to **NullableInt64** | [Optional] Number of licenses used for the software asset. | [optional] 
**LicensePoc** | Pointer to **NullableString** | [Optional] Point of contact (POC) for the software asset. | [optional] 
**LicenseRenewalDate** | Pointer to **NullableInt64** | [Optional] License renewal date for the software asset. | [optional] 
**LicenseExpirationDate** | Pointer to **NullableInt64** | [Optional] License expiration date for the software asset. | [optional] 
**ApprovalStatus** | Pointer to **NullableString** | [Optional] Approval status of the software asset. | [optional] 
**ReleaseDate** | Pointer to **NullableInt64** | [Optional] Release date of the software asset. | [optional] 
**MaintenanceDate** | Pointer to **NullableInt64** | [Optional] Maintenance date of the software asset. | [optional] 
**RetirementDate** | Pointer to **NullableInt64** | [Optional] Retirement date of the software asset. | [optional] 
**EndOfLifeSupportDate** | Pointer to **NullableInt64** | [Optional] End of life support date of the software asset. | [optional] 
**ExtendedEndOfLifeSupportDate** | Pointer to **NullableInt64** | [Optional] If set, the Extended End of Life/Support Date cannot occur prior to the End of Life/Support Date. | [optional] 
**CriticalAsset** | Pointer to **NullableBool** | [Optional] Indicates whether the asset is a critical information system asset. | [optional] 
**Location** | Pointer to **NullableString** | [Optional] Location of the software asset. | [optional] 
**Purpose** | Pointer to **NullableString** | [Optional] Purpose of the software asset. | [optional] 
**UnsupportedOperatingSystem** | Pointer to **NullableBool** | [Optional] Unsupported operating system. VA only. | [optional] 
**UnapprovedSoftwareFromTrm** | Pointer to **NullableBool** | [Optional] Unapproved software from TRM. VA only | [optional] 
**ApprovedWaiver** | Pointer to **NullableBool** | [Optional] Approved waiver. VA only | [optional] 

## Methods

### NewSwBaselineRequestPutBodyItem

`func NewSwBaselineRequestPutBodyItem() *SwBaselineRequestPutBodyItem`

NewSwBaselineRequestPutBodyItem instantiates a new SwBaselineRequestPutBodyItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSwBaselineRequestPutBodyItemWithDefaults

`func NewSwBaselineRequestPutBodyItemWithDefaults() *SwBaselineRequestPutBodyItem`

NewSwBaselineRequestPutBodyItemWithDefaults instantiates a new SwBaselineRequestPutBodyItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSoftwareId

`func (o *SwBaselineRequestPutBodyItem) GetSoftwareId() string`

GetSoftwareId returns the SoftwareId field if non-nil, zero value otherwise.

### GetSoftwareIdOk

`func (o *SwBaselineRequestPutBodyItem) GetSoftwareIdOk() (*string, bool)`

GetSoftwareIdOk returns a tuple with the SoftwareId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoftwareId

`func (o *SwBaselineRequestPutBodyItem) SetSoftwareId(v string)`

SetSoftwareId sets SoftwareId field to given value.

### HasSoftwareId

`func (o *SwBaselineRequestPutBodyItem) HasSoftwareId() bool`

HasSoftwareId returns a boolean if a field has been set.

### SetSoftwareIdNil

`func (o *SwBaselineRequestPutBodyItem) SetSoftwareIdNil(b bool)`

 SetSoftwareIdNil sets the value for SoftwareId to be an explicit nil

### UnsetSoftwareId
`func (o *SwBaselineRequestPutBodyItem) UnsetSoftwareId()`

UnsetSoftwareId ensures that no value is present for SoftwareId, not even an explicit nil
### GetSoftwareVendor

`func (o *SwBaselineRequestPutBodyItem) GetSoftwareVendor() string`

GetSoftwareVendor returns the SoftwareVendor field if non-nil, zero value otherwise.

### GetSoftwareVendorOk

`func (o *SwBaselineRequestPutBodyItem) GetSoftwareVendorOk() (*string, bool)`

GetSoftwareVendorOk returns a tuple with the SoftwareVendor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoftwareVendor

`func (o *SwBaselineRequestPutBodyItem) SetSoftwareVendor(v string)`

SetSoftwareVendor sets SoftwareVendor field to given value.

### HasSoftwareVendor

`func (o *SwBaselineRequestPutBodyItem) HasSoftwareVendor() bool`

HasSoftwareVendor returns a boolean if a field has been set.

### GetSoftwareName

`func (o *SwBaselineRequestPutBodyItem) GetSoftwareName() string`

GetSoftwareName returns the SoftwareName field if non-nil, zero value otherwise.

### GetSoftwareNameOk

`func (o *SwBaselineRequestPutBodyItem) GetSoftwareNameOk() (*string, bool)`

GetSoftwareNameOk returns a tuple with the SoftwareName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoftwareName

`func (o *SwBaselineRequestPutBodyItem) SetSoftwareName(v string)`

SetSoftwareName sets SoftwareName field to given value.

### HasSoftwareName

`func (o *SwBaselineRequestPutBodyItem) HasSoftwareName() bool`

HasSoftwareName returns a boolean if a field has been set.

### GetVersion

`func (o *SwBaselineRequestPutBodyItem) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *SwBaselineRequestPutBodyItem) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *SwBaselineRequestPutBodyItem) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *SwBaselineRequestPutBodyItem) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetApprovalDate

`func (o *SwBaselineRequestPutBodyItem) GetApprovalDate() int64`

GetApprovalDate returns the ApprovalDate field if non-nil, zero value otherwise.

### GetApprovalDateOk

`func (o *SwBaselineRequestPutBodyItem) GetApprovalDateOk() (*int64, bool)`

GetApprovalDateOk returns a tuple with the ApprovalDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovalDate

`func (o *SwBaselineRequestPutBodyItem) SetApprovalDate(v int64)`

SetApprovalDate sets ApprovalDate field to given value.

### HasApprovalDate

`func (o *SwBaselineRequestPutBodyItem) HasApprovalDate() bool`

HasApprovalDate returns a boolean if a field has been set.

### SetApprovalDateNil

`func (o *SwBaselineRequestPutBodyItem) SetApprovalDateNil(b bool)`

 SetApprovalDateNil sets the value for ApprovalDate to be an explicit nil

### UnsetApprovalDate
`func (o *SwBaselineRequestPutBodyItem) UnsetApprovalDate()`

UnsetApprovalDate ensures that no value is present for ApprovalDate, not even an explicit nil
### GetSoftwareType

`func (o *SwBaselineRequestPutBodyItem) GetSoftwareType() string`

GetSoftwareType returns the SoftwareType field if non-nil, zero value otherwise.

### GetSoftwareTypeOk

`func (o *SwBaselineRequestPutBodyItem) GetSoftwareTypeOk() (*string, bool)`

GetSoftwareTypeOk returns a tuple with the SoftwareType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoftwareType

`func (o *SwBaselineRequestPutBodyItem) SetSoftwareType(v string)`

SetSoftwareType sets SoftwareType field to given value.

### HasSoftwareType

`func (o *SwBaselineRequestPutBodyItem) HasSoftwareType() bool`

HasSoftwareType returns a boolean if a field has been set.

### SetSoftwareTypeNil

`func (o *SwBaselineRequestPutBodyItem) SetSoftwareTypeNil(b bool)`

 SetSoftwareTypeNil sets the value for SoftwareType to be an explicit nil

### UnsetSoftwareType
`func (o *SwBaselineRequestPutBodyItem) UnsetSoftwareType()`

UnsetSoftwareType ensures that no value is present for SoftwareType, not even an explicit nil
### GetParentSystem

`func (o *SwBaselineRequestPutBodyItem) GetParentSystem() string`

GetParentSystem returns the ParentSystem field if non-nil, zero value otherwise.

### GetParentSystemOk

`func (o *SwBaselineRequestPutBodyItem) GetParentSystemOk() (*string, bool)`

GetParentSystemOk returns a tuple with the ParentSystem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentSystem

`func (o *SwBaselineRequestPutBodyItem) SetParentSystem(v string)`

SetParentSystem sets ParentSystem field to given value.

### HasParentSystem

`func (o *SwBaselineRequestPutBodyItem) HasParentSystem() bool`

HasParentSystem returns a boolean if a field has been set.

### SetParentSystemNil

`func (o *SwBaselineRequestPutBodyItem) SetParentSystemNil(b bool)`

 SetParentSystemNil sets the value for ParentSystem to be an explicit nil

### UnsetParentSystem
`func (o *SwBaselineRequestPutBodyItem) UnsetParentSystem()`

UnsetParentSystem ensures that no value is present for ParentSystem, not even an explicit nil
### GetSubsystem

`func (o *SwBaselineRequestPutBodyItem) GetSubsystem() string`

GetSubsystem returns the Subsystem field if non-nil, zero value otherwise.

### GetSubsystemOk

`func (o *SwBaselineRequestPutBodyItem) GetSubsystemOk() (*string, bool)`

GetSubsystemOk returns a tuple with the Subsystem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubsystem

`func (o *SwBaselineRequestPutBodyItem) SetSubsystem(v string)`

SetSubsystem sets Subsystem field to given value.

### HasSubsystem

`func (o *SwBaselineRequestPutBodyItem) HasSubsystem() bool`

HasSubsystem returns a boolean if a field has been set.

### SetSubsystemNil

`func (o *SwBaselineRequestPutBodyItem) SetSubsystemNil(b bool)`

 SetSubsystemNil sets the value for Subsystem to be an explicit nil

### UnsetSubsystem
`func (o *SwBaselineRequestPutBodyItem) UnsetSubsystem()`

UnsetSubsystem ensures that no value is present for Subsystem, not even an explicit nil
### GetNetwork

`func (o *SwBaselineRequestPutBodyItem) GetNetwork() string`

GetNetwork returns the Network field if non-nil, zero value otherwise.

### GetNetworkOk

`func (o *SwBaselineRequestPutBodyItem) GetNetworkOk() (*string, bool)`

GetNetworkOk returns a tuple with the Network field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetwork

`func (o *SwBaselineRequestPutBodyItem) SetNetwork(v string)`

SetNetwork sets Network field to given value.

### HasNetwork

`func (o *SwBaselineRequestPutBodyItem) HasNetwork() bool`

HasNetwork returns a boolean if a field has been set.

### SetNetworkNil

`func (o *SwBaselineRequestPutBodyItem) SetNetworkNil(b bool)`

 SetNetworkNil sets the value for Network to be an explicit nil

### UnsetNetwork
`func (o *SwBaselineRequestPutBodyItem) UnsetNetwork()`

UnsetNetwork ensures that no value is present for Network, not even an explicit nil
### GetHostingEnvironment

`func (o *SwBaselineRequestPutBodyItem) GetHostingEnvironment() string`

GetHostingEnvironment returns the HostingEnvironment field if non-nil, zero value otherwise.

### GetHostingEnvironmentOk

`func (o *SwBaselineRequestPutBodyItem) GetHostingEnvironmentOk() (*string, bool)`

GetHostingEnvironmentOk returns a tuple with the HostingEnvironment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostingEnvironment

`func (o *SwBaselineRequestPutBodyItem) SetHostingEnvironment(v string)`

SetHostingEnvironment sets HostingEnvironment field to given value.

### HasHostingEnvironment

`func (o *SwBaselineRequestPutBodyItem) HasHostingEnvironment() bool`

HasHostingEnvironment returns a boolean if a field has been set.

### SetHostingEnvironmentNil

`func (o *SwBaselineRequestPutBodyItem) SetHostingEnvironmentNil(b bool)`

 SetHostingEnvironmentNil sets the value for HostingEnvironment to be an explicit nil

### UnsetHostingEnvironment
`func (o *SwBaselineRequestPutBodyItem) UnsetHostingEnvironment()`

UnsetHostingEnvironment ensures that no value is present for HostingEnvironment, not even an explicit nil
### GetSoftwareDependencies

`func (o *SwBaselineRequestPutBodyItem) GetSoftwareDependencies() string`

GetSoftwareDependencies returns the SoftwareDependencies field if non-nil, zero value otherwise.

### GetSoftwareDependenciesOk

`func (o *SwBaselineRequestPutBodyItem) GetSoftwareDependenciesOk() (*string, bool)`

GetSoftwareDependenciesOk returns a tuple with the SoftwareDependencies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoftwareDependencies

`func (o *SwBaselineRequestPutBodyItem) SetSoftwareDependencies(v string)`

SetSoftwareDependencies sets SoftwareDependencies field to given value.

### HasSoftwareDependencies

`func (o *SwBaselineRequestPutBodyItem) HasSoftwareDependencies() bool`

HasSoftwareDependencies returns a boolean if a field has been set.

### SetSoftwareDependenciesNil

`func (o *SwBaselineRequestPutBodyItem) SetSoftwareDependenciesNil(b bool)`

 SetSoftwareDependenciesNil sets the value for SoftwareDependencies to be an explicit nil

### UnsetSoftwareDependencies
`func (o *SwBaselineRequestPutBodyItem) UnsetSoftwareDependencies()`

UnsetSoftwareDependencies ensures that no value is present for SoftwareDependencies, not even an explicit nil
### GetCryptographicHash

`func (o *SwBaselineRequestPutBodyItem) GetCryptographicHash() string`

GetCryptographicHash returns the CryptographicHash field if non-nil, zero value otherwise.

### GetCryptographicHashOk

`func (o *SwBaselineRequestPutBodyItem) GetCryptographicHashOk() (*string, bool)`

GetCryptographicHashOk returns a tuple with the CryptographicHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCryptographicHash

`func (o *SwBaselineRequestPutBodyItem) SetCryptographicHash(v string)`

SetCryptographicHash sets CryptographicHash field to given value.

### HasCryptographicHash

`func (o *SwBaselineRequestPutBodyItem) HasCryptographicHash() bool`

HasCryptographicHash returns a boolean if a field has been set.

### SetCryptographicHashNil

`func (o *SwBaselineRequestPutBodyItem) SetCryptographicHashNil(b bool)`

 SetCryptographicHashNil sets the value for CryptographicHash to be an explicit nil

### UnsetCryptographicHash
`func (o *SwBaselineRequestPutBodyItem) UnsetCryptographicHash()`

UnsetCryptographicHash ensures that no value is present for CryptographicHash, not even an explicit nil
### GetInServiceData

`func (o *SwBaselineRequestPutBodyItem) GetInServiceData() string`

GetInServiceData returns the InServiceData field if non-nil, zero value otherwise.

### GetInServiceDataOk

`func (o *SwBaselineRequestPutBodyItem) GetInServiceDataOk() (*string, bool)`

GetInServiceDataOk returns a tuple with the InServiceData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInServiceData

`func (o *SwBaselineRequestPutBodyItem) SetInServiceData(v string)`

SetInServiceData sets InServiceData field to given value.

### HasInServiceData

`func (o *SwBaselineRequestPutBodyItem) HasInServiceData() bool`

HasInServiceData returns a boolean if a field has been set.

### SetInServiceDataNil

`func (o *SwBaselineRequestPutBodyItem) SetInServiceDataNil(b bool)`

 SetInServiceDataNil sets the value for InServiceData to be an explicit nil

### UnsetInServiceData
`func (o *SwBaselineRequestPutBodyItem) UnsetInServiceData()`

UnsetInServiceData ensures that no value is present for InServiceData, not even an explicit nil
### GetItBudgetUii

`func (o *SwBaselineRequestPutBodyItem) GetItBudgetUii() string`

GetItBudgetUii returns the ItBudgetUii field if non-nil, zero value otherwise.

### GetItBudgetUiiOk

`func (o *SwBaselineRequestPutBodyItem) GetItBudgetUiiOk() (*string, bool)`

GetItBudgetUiiOk returns a tuple with the ItBudgetUii field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItBudgetUii

`func (o *SwBaselineRequestPutBodyItem) SetItBudgetUii(v string)`

SetItBudgetUii sets ItBudgetUii field to given value.

### HasItBudgetUii

`func (o *SwBaselineRequestPutBodyItem) HasItBudgetUii() bool`

HasItBudgetUii returns a boolean if a field has been set.

### SetItBudgetUiiNil

`func (o *SwBaselineRequestPutBodyItem) SetItBudgetUiiNil(b bool)`

 SetItBudgetUiiNil sets the value for ItBudgetUii to be an explicit nil

### UnsetItBudgetUii
`func (o *SwBaselineRequestPutBodyItem) UnsetItBudgetUii()`

UnsetItBudgetUii ensures that no value is present for ItBudgetUii, not even an explicit nil
### GetFiscalYear

`func (o *SwBaselineRequestPutBodyItem) GetFiscalYear() string`

GetFiscalYear returns the FiscalYear field if non-nil, zero value otherwise.

### GetFiscalYearOk

`func (o *SwBaselineRequestPutBodyItem) GetFiscalYearOk() (*string, bool)`

GetFiscalYearOk returns a tuple with the FiscalYear field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFiscalYear

`func (o *SwBaselineRequestPutBodyItem) SetFiscalYear(v string)`

SetFiscalYear sets FiscalYear field to given value.

### HasFiscalYear

`func (o *SwBaselineRequestPutBodyItem) HasFiscalYear() bool`

HasFiscalYear returns a boolean if a field has been set.

### SetFiscalYearNil

`func (o *SwBaselineRequestPutBodyItem) SetFiscalYearNil(b bool)`

 SetFiscalYearNil sets the value for FiscalYear to be an explicit nil

### UnsetFiscalYear
`func (o *SwBaselineRequestPutBodyItem) UnsetFiscalYear()`

UnsetFiscalYear ensures that no value is present for FiscalYear, not even an explicit nil
### GetPopEndDate

`func (o *SwBaselineRequestPutBodyItem) GetPopEndDate() int64`

GetPopEndDate returns the PopEndDate field if non-nil, zero value otherwise.

### GetPopEndDateOk

`func (o *SwBaselineRequestPutBodyItem) GetPopEndDateOk() (*int64, bool)`

GetPopEndDateOk returns a tuple with the PopEndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPopEndDate

`func (o *SwBaselineRequestPutBodyItem) SetPopEndDate(v int64)`

SetPopEndDate sets PopEndDate field to given value.

### HasPopEndDate

`func (o *SwBaselineRequestPutBodyItem) HasPopEndDate() bool`

HasPopEndDate returns a boolean if a field has been set.

### SetPopEndDateNil

`func (o *SwBaselineRequestPutBodyItem) SetPopEndDateNil(b bool)`

 SetPopEndDateNil sets the value for PopEndDate to be an explicit nil

### UnsetPopEndDate
`func (o *SwBaselineRequestPutBodyItem) UnsetPopEndDate()`

UnsetPopEndDate ensures that no value is present for PopEndDate, not even an explicit nil
### GetLicenseOrContract

`func (o *SwBaselineRequestPutBodyItem) GetLicenseOrContract() string`

GetLicenseOrContract returns the LicenseOrContract field if non-nil, zero value otherwise.

### GetLicenseOrContractOk

`func (o *SwBaselineRequestPutBodyItem) GetLicenseOrContractOk() (*string, bool)`

GetLicenseOrContractOk returns a tuple with the LicenseOrContract field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenseOrContract

`func (o *SwBaselineRequestPutBodyItem) SetLicenseOrContract(v string)`

SetLicenseOrContract sets LicenseOrContract field to given value.

### HasLicenseOrContract

`func (o *SwBaselineRequestPutBodyItem) HasLicenseOrContract() bool`

HasLicenseOrContract returns a boolean if a field has been set.

### SetLicenseOrContractNil

`func (o *SwBaselineRequestPutBodyItem) SetLicenseOrContractNil(b bool)`

 SetLicenseOrContractNil sets the value for LicenseOrContract to be an explicit nil

### UnsetLicenseOrContract
`func (o *SwBaselineRequestPutBodyItem) UnsetLicenseOrContract()`

UnsetLicenseOrContract ensures that no value is present for LicenseOrContract, not even an explicit nil
### GetLicenseTerm

`func (o *SwBaselineRequestPutBodyItem) GetLicenseTerm() string`

GetLicenseTerm returns the LicenseTerm field if non-nil, zero value otherwise.

### GetLicenseTermOk

`func (o *SwBaselineRequestPutBodyItem) GetLicenseTermOk() (*string, bool)`

GetLicenseTermOk returns a tuple with the LicenseTerm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenseTerm

`func (o *SwBaselineRequestPutBodyItem) SetLicenseTerm(v string)`

SetLicenseTerm sets LicenseTerm field to given value.

### HasLicenseTerm

`func (o *SwBaselineRequestPutBodyItem) HasLicenseTerm() bool`

HasLicenseTerm returns a boolean if a field has been set.

### SetLicenseTermNil

`func (o *SwBaselineRequestPutBodyItem) SetLicenseTermNil(b bool)`

 SetLicenseTermNil sets the value for LicenseTerm to be an explicit nil

### UnsetLicenseTerm
`func (o *SwBaselineRequestPutBodyItem) UnsetLicenseTerm()`

UnsetLicenseTerm ensures that no value is present for LicenseTerm, not even an explicit nil
### GetCostPerLicense

`func (o *SwBaselineRequestPutBodyItem) GetCostPerLicense() float64`

GetCostPerLicense returns the CostPerLicense field if non-nil, zero value otherwise.

### GetCostPerLicenseOk

`func (o *SwBaselineRequestPutBodyItem) GetCostPerLicenseOk() (*float64, bool)`

GetCostPerLicenseOk returns a tuple with the CostPerLicense field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCostPerLicense

`func (o *SwBaselineRequestPutBodyItem) SetCostPerLicense(v float64)`

SetCostPerLicense sets CostPerLicense field to given value.

### HasCostPerLicense

`func (o *SwBaselineRequestPutBodyItem) HasCostPerLicense() bool`

HasCostPerLicense returns a boolean if a field has been set.

### SetCostPerLicenseNil

`func (o *SwBaselineRequestPutBodyItem) SetCostPerLicenseNil(b bool)`

 SetCostPerLicenseNil sets the value for CostPerLicense to be an explicit nil

### UnsetCostPerLicense
`func (o *SwBaselineRequestPutBodyItem) UnsetCostPerLicense()`

UnsetCostPerLicense ensures that no value is present for CostPerLicense, not even an explicit nil
### GetTotalLicenses

`func (o *SwBaselineRequestPutBodyItem) GetTotalLicenses() int64`

GetTotalLicenses returns the TotalLicenses field if non-nil, zero value otherwise.

### GetTotalLicensesOk

`func (o *SwBaselineRequestPutBodyItem) GetTotalLicensesOk() (*int64, bool)`

GetTotalLicensesOk returns a tuple with the TotalLicenses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalLicenses

`func (o *SwBaselineRequestPutBodyItem) SetTotalLicenses(v int64)`

SetTotalLicenses sets TotalLicenses field to given value.

### HasTotalLicenses

`func (o *SwBaselineRequestPutBodyItem) HasTotalLicenses() bool`

HasTotalLicenses returns a boolean if a field has been set.

### SetTotalLicensesNil

`func (o *SwBaselineRequestPutBodyItem) SetTotalLicensesNil(b bool)`

 SetTotalLicensesNil sets the value for TotalLicenses to be an explicit nil

### UnsetTotalLicenses
`func (o *SwBaselineRequestPutBodyItem) UnsetTotalLicenses()`

UnsetTotalLicenses ensures that no value is present for TotalLicenses, not even an explicit nil
### GetTotalLicenseCost

`func (o *SwBaselineRequestPutBodyItem) GetTotalLicenseCost() float64`

GetTotalLicenseCost returns the TotalLicenseCost field if non-nil, zero value otherwise.

### GetTotalLicenseCostOk

`func (o *SwBaselineRequestPutBodyItem) GetTotalLicenseCostOk() (*float64, bool)`

GetTotalLicenseCostOk returns a tuple with the TotalLicenseCost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalLicenseCost

`func (o *SwBaselineRequestPutBodyItem) SetTotalLicenseCost(v float64)`

SetTotalLicenseCost sets TotalLicenseCost field to given value.

### HasTotalLicenseCost

`func (o *SwBaselineRequestPutBodyItem) HasTotalLicenseCost() bool`

HasTotalLicenseCost returns a boolean if a field has been set.

### SetTotalLicenseCostNil

`func (o *SwBaselineRequestPutBodyItem) SetTotalLicenseCostNil(b bool)`

 SetTotalLicenseCostNil sets the value for TotalLicenseCost to be an explicit nil

### UnsetTotalLicenseCost
`func (o *SwBaselineRequestPutBodyItem) UnsetTotalLicenseCost()`

UnsetTotalLicenseCost ensures that no value is present for TotalLicenseCost, not even an explicit nil
### GetLicensesUsed

`func (o *SwBaselineRequestPutBodyItem) GetLicensesUsed() int64`

GetLicensesUsed returns the LicensesUsed field if non-nil, zero value otherwise.

### GetLicensesUsedOk

`func (o *SwBaselineRequestPutBodyItem) GetLicensesUsedOk() (*int64, bool)`

GetLicensesUsedOk returns a tuple with the LicensesUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicensesUsed

`func (o *SwBaselineRequestPutBodyItem) SetLicensesUsed(v int64)`

SetLicensesUsed sets LicensesUsed field to given value.

### HasLicensesUsed

`func (o *SwBaselineRequestPutBodyItem) HasLicensesUsed() bool`

HasLicensesUsed returns a boolean if a field has been set.

### SetLicensesUsedNil

`func (o *SwBaselineRequestPutBodyItem) SetLicensesUsedNil(b bool)`

 SetLicensesUsedNil sets the value for LicensesUsed to be an explicit nil

### UnsetLicensesUsed
`func (o *SwBaselineRequestPutBodyItem) UnsetLicensesUsed()`

UnsetLicensesUsed ensures that no value is present for LicensesUsed, not even an explicit nil
### GetLicensePoc

`func (o *SwBaselineRequestPutBodyItem) GetLicensePoc() string`

GetLicensePoc returns the LicensePoc field if non-nil, zero value otherwise.

### GetLicensePocOk

`func (o *SwBaselineRequestPutBodyItem) GetLicensePocOk() (*string, bool)`

GetLicensePocOk returns a tuple with the LicensePoc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicensePoc

`func (o *SwBaselineRequestPutBodyItem) SetLicensePoc(v string)`

SetLicensePoc sets LicensePoc field to given value.

### HasLicensePoc

`func (o *SwBaselineRequestPutBodyItem) HasLicensePoc() bool`

HasLicensePoc returns a boolean if a field has been set.

### SetLicensePocNil

`func (o *SwBaselineRequestPutBodyItem) SetLicensePocNil(b bool)`

 SetLicensePocNil sets the value for LicensePoc to be an explicit nil

### UnsetLicensePoc
`func (o *SwBaselineRequestPutBodyItem) UnsetLicensePoc()`

UnsetLicensePoc ensures that no value is present for LicensePoc, not even an explicit nil
### GetLicenseRenewalDate

`func (o *SwBaselineRequestPutBodyItem) GetLicenseRenewalDate() int64`

GetLicenseRenewalDate returns the LicenseRenewalDate field if non-nil, zero value otherwise.

### GetLicenseRenewalDateOk

`func (o *SwBaselineRequestPutBodyItem) GetLicenseRenewalDateOk() (*int64, bool)`

GetLicenseRenewalDateOk returns a tuple with the LicenseRenewalDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenseRenewalDate

`func (o *SwBaselineRequestPutBodyItem) SetLicenseRenewalDate(v int64)`

SetLicenseRenewalDate sets LicenseRenewalDate field to given value.

### HasLicenseRenewalDate

`func (o *SwBaselineRequestPutBodyItem) HasLicenseRenewalDate() bool`

HasLicenseRenewalDate returns a boolean if a field has been set.

### SetLicenseRenewalDateNil

`func (o *SwBaselineRequestPutBodyItem) SetLicenseRenewalDateNil(b bool)`

 SetLicenseRenewalDateNil sets the value for LicenseRenewalDate to be an explicit nil

### UnsetLicenseRenewalDate
`func (o *SwBaselineRequestPutBodyItem) UnsetLicenseRenewalDate()`

UnsetLicenseRenewalDate ensures that no value is present for LicenseRenewalDate, not even an explicit nil
### GetLicenseExpirationDate

`func (o *SwBaselineRequestPutBodyItem) GetLicenseExpirationDate() int64`

GetLicenseExpirationDate returns the LicenseExpirationDate field if non-nil, zero value otherwise.

### GetLicenseExpirationDateOk

`func (o *SwBaselineRequestPutBodyItem) GetLicenseExpirationDateOk() (*int64, bool)`

GetLicenseExpirationDateOk returns a tuple with the LicenseExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenseExpirationDate

`func (o *SwBaselineRequestPutBodyItem) SetLicenseExpirationDate(v int64)`

SetLicenseExpirationDate sets LicenseExpirationDate field to given value.

### HasLicenseExpirationDate

`func (o *SwBaselineRequestPutBodyItem) HasLicenseExpirationDate() bool`

HasLicenseExpirationDate returns a boolean if a field has been set.

### SetLicenseExpirationDateNil

`func (o *SwBaselineRequestPutBodyItem) SetLicenseExpirationDateNil(b bool)`

 SetLicenseExpirationDateNil sets the value for LicenseExpirationDate to be an explicit nil

### UnsetLicenseExpirationDate
`func (o *SwBaselineRequestPutBodyItem) UnsetLicenseExpirationDate()`

UnsetLicenseExpirationDate ensures that no value is present for LicenseExpirationDate, not even an explicit nil
### GetApprovalStatus

`func (o *SwBaselineRequestPutBodyItem) GetApprovalStatus() string`

GetApprovalStatus returns the ApprovalStatus field if non-nil, zero value otherwise.

### GetApprovalStatusOk

`func (o *SwBaselineRequestPutBodyItem) GetApprovalStatusOk() (*string, bool)`

GetApprovalStatusOk returns a tuple with the ApprovalStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovalStatus

`func (o *SwBaselineRequestPutBodyItem) SetApprovalStatus(v string)`

SetApprovalStatus sets ApprovalStatus field to given value.

### HasApprovalStatus

`func (o *SwBaselineRequestPutBodyItem) HasApprovalStatus() bool`

HasApprovalStatus returns a boolean if a field has been set.

### SetApprovalStatusNil

`func (o *SwBaselineRequestPutBodyItem) SetApprovalStatusNil(b bool)`

 SetApprovalStatusNil sets the value for ApprovalStatus to be an explicit nil

### UnsetApprovalStatus
`func (o *SwBaselineRequestPutBodyItem) UnsetApprovalStatus()`

UnsetApprovalStatus ensures that no value is present for ApprovalStatus, not even an explicit nil
### GetReleaseDate

`func (o *SwBaselineRequestPutBodyItem) GetReleaseDate() int64`

GetReleaseDate returns the ReleaseDate field if non-nil, zero value otherwise.

### GetReleaseDateOk

`func (o *SwBaselineRequestPutBodyItem) GetReleaseDateOk() (*int64, bool)`

GetReleaseDateOk returns a tuple with the ReleaseDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReleaseDate

`func (o *SwBaselineRequestPutBodyItem) SetReleaseDate(v int64)`

SetReleaseDate sets ReleaseDate field to given value.

### HasReleaseDate

`func (o *SwBaselineRequestPutBodyItem) HasReleaseDate() bool`

HasReleaseDate returns a boolean if a field has been set.

### SetReleaseDateNil

`func (o *SwBaselineRequestPutBodyItem) SetReleaseDateNil(b bool)`

 SetReleaseDateNil sets the value for ReleaseDate to be an explicit nil

### UnsetReleaseDate
`func (o *SwBaselineRequestPutBodyItem) UnsetReleaseDate()`

UnsetReleaseDate ensures that no value is present for ReleaseDate, not even an explicit nil
### GetMaintenanceDate

`func (o *SwBaselineRequestPutBodyItem) GetMaintenanceDate() int64`

GetMaintenanceDate returns the MaintenanceDate field if non-nil, zero value otherwise.

### GetMaintenanceDateOk

`func (o *SwBaselineRequestPutBodyItem) GetMaintenanceDateOk() (*int64, bool)`

GetMaintenanceDateOk returns a tuple with the MaintenanceDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaintenanceDate

`func (o *SwBaselineRequestPutBodyItem) SetMaintenanceDate(v int64)`

SetMaintenanceDate sets MaintenanceDate field to given value.

### HasMaintenanceDate

`func (o *SwBaselineRequestPutBodyItem) HasMaintenanceDate() bool`

HasMaintenanceDate returns a boolean if a field has been set.

### SetMaintenanceDateNil

`func (o *SwBaselineRequestPutBodyItem) SetMaintenanceDateNil(b bool)`

 SetMaintenanceDateNil sets the value for MaintenanceDate to be an explicit nil

### UnsetMaintenanceDate
`func (o *SwBaselineRequestPutBodyItem) UnsetMaintenanceDate()`

UnsetMaintenanceDate ensures that no value is present for MaintenanceDate, not even an explicit nil
### GetRetirementDate

`func (o *SwBaselineRequestPutBodyItem) GetRetirementDate() int64`

GetRetirementDate returns the RetirementDate field if non-nil, zero value otherwise.

### GetRetirementDateOk

`func (o *SwBaselineRequestPutBodyItem) GetRetirementDateOk() (*int64, bool)`

GetRetirementDateOk returns a tuple with the RetirementDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetirementDate

`func (o *SwBaselineRequestPutBodyItem) SetRetirementDate(v int64)`

SetRetirementDate sets RetirementDate field to given value.

### HasRetirementDate

`func (o *SwBaselineRequestPutBodyItem) HasRetirementDate() bool`

HasRetirementDate returns a boolean if a field has been set.

### SetRetirementDateNil

`func (o *SwBaselineRequestPutBodyItem) SetRetirementDateNil(b bool)`

 SetRetirementDateNil sets the value for RetirementDate to be an explicit nil

### UnsetRetirementDate
`func (o *SwBaselineRequestPutBodyItem) UnsetRetirementDate()`

UnsetRetirementDate ensures that no value is present for RetirementDate, not even an explicit nil
### GetEndOfLifeSupportDate

`func (o *SwBaselineRequestPutBodyItem) GetEndOfLifeSupportDate() int64`

GetEndOfLifeSupportDate returns the EndOfLifeSupportDate field if non-nil, zero value otherwise.

### GetEndOfLifeSupportDateOk

`func (o *SwBaselineRequestPutBodyItem) GetEndOfLifeSupportDateOk() (*int64, bool)`

GetEndOfLifeSupportDateOk returns a tuple with the EndOfLifeSupportDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndOfLifeSupportDate

`func (o *SwBaselineRequestPutBodyItem) SetEndOfLifeSupportDate(v int64)`

SetEndOfLifeSupportDate sets EndOfLifeSupportDate field to given value.

### HasEndOfLifeSupportDate

`func (o *SwBaselineRequestPutBodyItem) HasEndOfLifeSupportDate() bool`

HasEndOfLifeSupportDate returns a boolean if a field has been set.

### SetEndOfLifeSupportDateNil

`func (o *SwBaselineRequestPutBodyItem) SetEndOfLifeSupportDateNil(b bool)`

 SetEndOfLifeSupportDateNil sets the value for EndOfLifeSupportDate to be an explicit nil

### UnsetEndOfLifeSupportDate
`func (o *SwBaselineRequestPutBodyItem) UnsetEndOfLifeSupportDate()`

UnsetEndOfLifeSupportDate ensures that no value is present for EndOfLifeSupportDate, not even an explicit nil
### GetExtendedEndOfLifeSupportDate

`func (o *SwBaselineRequestPutBodyItem) GetExtendedEndOfLifeSupportDate() int64`

GetExtendedEndOfLifeSupportDate returns the ExtendedEndOfLifeSupportDate field if non-nil, zero value otherwise.

### GetExtendedEndOfLifeSupportDateOk

`func (o *SwBaselineRequestPutBodyItem) GetExtendedEndOfLifeSupportDateOk() (*int64, bool)`

GetExtendedEndOfLifeSupportDateOk returns a tuple with the ExtendedEndOfLifeSupportDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtendedEndOfLifeSupportDate

`func (o *SwBaselineRequestPutBodyItem) SetExtendedEndOfLifeSupportDate(v int64)`

SetExtendedEndOfLifeSupportDate sets ExtendedEndOfLifeSupportDate field to given value.

### HasExtendedEndOfLifeSupportDate

`func (o *SwBaselineRequestPutBodyItem) HasExtendedEndOfLifeSupportDate() bool`

HasExtendedEndOfLifeSupportDate returns a boolean if a field has been set.

### SetExtendedEndOfLifeSupportDateNil

`func (o *SwBaselineRequestPutBodyItem) SetExtendedEndOfLifeSupportDateNil(b bool)`

 SetExtendedEndOfLifeSupportDateNil sets the value for ExtendedEndOfLifeSupportDate to be an explicit nil

### UnsetExtendedEndOfLifeSupportDate
`func (o *SwBaselineRequestPutBodyItem) UnsetExtendedEndOfLifeSupportDate()`

UnsetExtendedEndOfLifeSupportDate ensures that no value is present for ExtendedEndOfLifeSupportDate, not even an explicit nil
### GetCriticalAsset

`func (o *SwBaselineRequestPutBodyItem) GetCriticalAsset() bool`

GetCriticalAsset returns the CriticalAsset field if non-nil, zero value otherwise.

### GetCriticalAssetOk

`func (o *SwBaselineRequestPutBodyItem) GetCriticalAssetOk() (*bool, bool)`

GetCriticalAssetOk returns a tuple with the CriticalAsset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCriticalAsset

`func (o *SwBaselineRequestPutBodyItem) SetCriticalAsset(v bool)`

SetCriticalAsset sets CriticalAsset field to given value.

### HasCriticalAsset

`func (o *SwBaselineRequestPutBodyItem) HasCriticalAsset() bool`

HasCriticalAsset returns a boolean if a field has been set.

### SetCriticalAssetNil

`func (o *SwBaselineRequestPutBodyItem) SetCriticalAssetNil(b bool)`

 SetCriticalAssetNil sets the value for CriticalAsset to be an explicit nil

### UnsetCriticalAsset
`func (o *SwBaselineRequestPutBodyItem) UnsetCriticalAsset()`

UnsetCriticalAsset ensures that no value is present for CriticalAsset, not even an explicit nil
### GetLocation

`func (o *SwBaselineRequestPutBodyItem) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *SwBaselineRequestPutBodyItem) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *SwBaselineRequestPutBodyItem) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *SwBaselineRequestPutBodyItem) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### SetLocationNil

`func (o *SwBaselineRequestPutBodyItem) SetLocationNil(b bool)`

 SetLocationNil sets the value for Location to be an explicit nil

### UnsetLocation
`func (o *SwBaselineRequestPutBodyItem) UnsetLocation()`

UnsetLocation ensures that no value is present for Location, not even an explicit nil
### GetPurpose

`func (o *SwBaselineRequestPutBodyItem) GetPurpose() string`

GetPurpose returns the Purpose field if non-nil, zero value otherwise.

### GetPurposeOk

`func (o *SwBaselineRequestPutBodyItem) GetPurposeOk() (*string, bool)`

GetPurposeOk returns a tuple with the Purpose field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurpose

`func (o *SwBaselineRequestPutBodyItem) SetPurpose(v string)`

SetPurpose sets Purpose field to given value.

### HasPurpose

`func (o *SwBaselineRequestPutBodyItem) HasPurpose() bool`

HasPurpose returns a boolean if a field has been set.

### SetPurposeNil

`func (o *SwBaselineRequestPutBodyItem) SetPurposeNil(b bool)`

 SetPurposeNil sets the value for Purpose to be an explicit nil

### UnsetPurpose
`func (o *SwBaselineRequestPutBodyItem) UnsetPurpose()`

UnsetPurpose ensures that no value is present for Purpose, not even an explicit nil
### GetUnsupportedOperatingSystem

`func (o *SwBaselineRequestPutBodyItem) GetUnsupportedOperatingSystem() bool`

GetUnsupportedOperatingSystem returns the UnsupportedOperatingSystem field if non-nil, zero value otherwise.

### GetUnsupportedOperatingSystemOk

`func (o *SwBaselineRequestPutBodyItem) GetUnsupportedOperatingSystemOk() (*bool, bool)`

GetUnsupportedOperatingSystemOk returns a tuple with the UnsupportedOperatingSystem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnsupportedOperatingSystem

`func (o *SwBaselineRequestPutBodyItem) SetUnsupportedOperatingSystem(v bool)`

SetUnsupportedOperatingSystem sets UnsupportedOperatingSystem field to given value.

### HasUnsupportedOperatingSystem

`func (o *SwBaselineRequestPutBodyItem) HasUnsupportedOperatingSystem() bool`

HasUnsupportedOperatingSystem returns a boolean if a field has been set.

### SetUnsupportedOperatingSystemNil

`func (o *SwBaselineRequestPutBodyItem) SetUnsupportedOperatingSystemNil(b bool)`

 SetUnsupportedOperatingSystemNil sets the value for UnsupportedOperatingSystem to be an explicit nil

### UnsetUnsupportedOperatingSystem
`func (o *SwBaselineRequestPutBodyItem) UnsetUnsupportedOperatingSystem()`

UnsetUnsupportedOperatingSystem ensures that no value is present for UnsupportedOperatingSystem, not even an explicit nil
### GetUnapprovedSoftwareFromTrm

`func (o *SwBaselineRequestPutBodyItem) GetUnapprovedSoftwareFromTrm() bool`

GetUnapprovedSoftwareFromTrm returns the UnapprovedSoftwareFromTrm field if non-nil, zero value otherwise.

### GetUnapprovedSoftwareFromTrmOk

`func (o *SwBaselineRequestPutBodyItem) GetUnapprovedSoftwareFromTrmOk() (*bool, bool)`

GetUnapprovedSoftwareFromTrmOk returns a tuple with the UnapprovedSoftwareFromTrm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnapprovedSoftwareFromTrm

`func (o *SwBaselineRequestPutBodyItem) SetUnapprovedSoftwareFromTrm(v bool)`

SetUnapprovedSoftwareFromTrm sets UnapprovedSoftwareFromTrm field to given value.

### HasUnapprovedSoftwareFromTrm

`func (o *SwBaselineRequestPutBodyItem) HasUnapprovedSoftwareFromTrm() bool`

HasUnapprovedSoftwareFromTrm returns a boolean if a field has been set.

### SetUnapprovedSoftwareFromTrmNil

`func (o *SwBaselineRequestPutBodyItem) SetUnapprovedSoftwareFromTrmNil(b bool)`

 SetUnapprovedSoftwareFromTrmNil sets the value for UnapprovedSoftwareFromTrm to be an explicit nil

### UnsetUnapprovedSoftwareFromTrm
`func (o *SwBaselineRequestPutBodyItem) UnsetUnapprovedSoftwareFromTrm()`

UnsetUnapprovedSoftwareFromTrm ensures that no value is present for UnapprovedSoftwareFromTrm, not even an explicit nil
### GetApprovedWaiver

`func (o *SwBaselineRequestPutBodyItem) GetApprovedWaiver() bool`

GetApprovedWaiver returns the ApprovedWaiver field if non-nil, zero value otherwise.

### GetApprovedWaiverOk

`func (o *SwBaselineRequestPutBodyItem) GetApprovedWaiverOk() (*bool, bool)`

GetApprovedWaiverOk returns a tuple with the ApprovedWaiver field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovedWaiver

`func (o *SwBaselineRequestPutBodyItem) SetApprovedWaiver(v bool)`

SetApprovedWaiver sets ApprovedWaiver field to given value.

### HasApprovedWaiver

`func (o *SwBaselineRequestPutBodyItem) HasApprovedWaiver() bool`

HasApprovedWaiver returns a boolean if a field has been set.

### SetApprovedWaiverNil

`func (o *SwBaselineRequestPutBodyItem) SetApprovedWaiverNil(b bool)`

 SetApprovedWaiverNil sets the value for ApprovedWaiver to be an explicit nil

### UnsetApprovedWaiver
`func (o *SwBaselineRequestPutBodyItem) UnsetApprovedWaiver()`

UnsetApprovedWaiver ensures that no value is present for ApprovedWaiver, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


