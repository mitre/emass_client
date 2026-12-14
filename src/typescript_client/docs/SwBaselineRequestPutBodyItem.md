# SwBaselineRequestPutBodyItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**softwareId** | **string** | [Read-Only] GUID identifying the specific software asset. | [optional] [default to undefined]
**softwareVendor** | **string** | [Required] Vendor of the software asset. | [optional] [default to undefined]
**softwareName** | **string** | [Required] Name of the software asset. | [optional] [default to undefined]
**version** | **string** | [Required] Version of the software asset. | [optional] [default to undefined]
**approvalDate** | **number** | [Conditional] Approval date of the software asset. If Approval Status is set to \&quot;Unapproved\&quot; or \&quot;In Progress\&quot;, Approval Date will be set to null. | [optional] [default to undefined]
**softwareType** | **string** | [Optional] Type of the software asset. | [optional] [default to undefined]
**parentSystem** | **string** | [Optional] Parent system of the software asset. | [optional] [default to undefined]
**subsystem** | **string** | [Optional] Subsystem of the software asset. | [optional] [default to undefined]
**network** | **string** | [Optional] Network of the software asset. | [optional] [default to undefined]
**hostingEnvironment** | **string** | [Optional] Hosting environment of the software asset. | [optional] [default to undefined]
**softwareDependencies** | **string** | [Optional] Dependencies of the software asset. | [optional] [default to undefined]
**cryptographicHash** | **string** | [Optional] Cryptographic hash of the software asset. | [optional] [default to undefined]
**inServiceData** | **string** | [Optional] In-service data of the software asset. | [optional] [default to undefined]
**itBudgetUii** | **string** | [Optional] IT budget UII of the software asset. | [optional] [default to undefined]
**fiscalYear** | **string** | [Optional] Fiscal year (FY) of the software asset. | [optional] [default to undefined]
**popEndDate** | **number** | [Optional] Period of performance (POP) end date of the software asset. | [optional] [default to undefined]
**licenseOrContract** | **string** | [Optional] License or contract number of the software asset. | [optional] [default to undefined]
**licenseTerm** | **string** | [Optional] License term of the software asset. | [optional] [default to undefined]
**costPerLicense** | **number** | [Optional] Cost per license of the software asset. Number will be converted to display 2 decimal points. | [optional] [default to undefined]
**totalLicenses** | **number** | [Optional] Total licenses of the software asset. | [optional] [default to undefined]
**totalLicenseCost** | **number** | [Optional] Total license cost of the software asset. Number will be converted to display 2 decimal points. | [optional] [default to undefined]
**licensesUsed** | **number** | [Optional] Number of licenses used for the software asset. | [optional] [default to undefined]
**licensePoc** | **string** | [Optional] Point of contact (POC) for the software asset. | [optional] [default to undefined]
**licenseRenewalDate** | **number** | [Optional] License renewal date for the software asset. | [optional] [default to undefined]
**licenseExpirationDate** | **number** | [Optional] License expiration date for the software asset. | [optional] [default to undefined]
**approvalStatus** | **string** | [Optional] Approval status of the software asset. | [optional] [default to undefined]
**releaseDate** | **number** | [Optional] Release date of the software asset. | [optional] [default to undefined]
**maintenanceDate** | **number** | [Optional] Maintenance date of the software asset. | [optional] [default to undefined]
**retirementDate** | **number** | [Optional] Retirement date of the software asset. | [optional] [default to undefined]
**endOfLifeSupportDate** | **number** | [Optional] End of life support date of the software asset. | [optional] [default to undefined]
**extendedEndOfLifeSupportDate** | **number** | [Optional] If set, the Extended End of Life/Support Date cannot occur prior to the End of Life/Support Date. | [optional] [default to undefined]
**criticalAsset** | **boolean** | [Optional] Indicates whether the asset is a critical information system asset. | [optional] [default to undefined]
**location** | **string** | [Optional] Location of the software asset. | [optional] [default to undefined]
**purpose** | **string** | [Optional] Purpose of the software asset. | [optional] [default to undefined]
**unsupportedOperatingSystem** | **boolean** | [Optional] Unsupported operating system. VA only. | [optional] [default to undefined]
**unapprovedSoftwareFromTrm** | **boolean** | [Optional] Unapproved software from TRM. VA only | [optional] [default to undefined]
**approvedWaiver** | **boolean** | [Optional] Approved waiver. VA only | [optional] [default to undefined]

## Example

```typescript
import { SwBaselineRequestPutBodyItem } from '@mitre/emass_client';

const instance: SwBaselineRequestPutBodyItem = {
    softwareId,
    softwareVendor,
    softwareName,
    version,
    approvalDate,
    softwareType,
    parentSystem,
    subsystem,
    network,
    hostingEnvironment,
    softwareDependencies,
    cryptographicHash,
    inServiceData,
    itBudgetUii,
    fiscalYear,
    popEndDate,
    licenseOrContract,
    licenseTerm,
    costPerLicense,
    totalLicenses,
    totalLicenseCost,
    licensesUsed,
    licensePoc,
    licenseRenewalDate,
    licenseExpirationDate,
    approvalStatus,
    releaseDate,
    maintenanceDate,
    retirementDate,
    endOfLifeSupportDate,
    extendedEndOfLifeSupportDate,
    criticalAsset,
    location,
    purpose,
    unsupportedOperatingSystem,
    unapprovedSoftwareFromTrm,
    approvedWaiver,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
