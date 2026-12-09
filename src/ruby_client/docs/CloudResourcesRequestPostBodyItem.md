# EmassClient::CloudResourcesRequestPostBodyItem

## Properties

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **provider** | **String** | [Required] Cloud service provider name |  |
| **resource_id** | **String** | [Required] Unique identifier/resource namespace for policy compliance result |  |
| **resource_name** | **String** | [Required] Friendly name of Cloud resource |  |
| **resource_type** | **String** | [Required] Type of Cloud resource |  |
| **initiated_by** | **String** | [Optional] Email of POC | [optional] |
| **csp_account_id** | **String** | [Optional] System/owner&#39;s CSP account ID/number | [optional] |
| **csp_region** | **String** | [Optional] CSP region of system | [optional] |
| **is_baseline** | **Boolean** | [Optional] True/false flag for providing results as baseline. If true, all existing compliance results for the resourceId will be replaced by results in the current call | [optional] |
| **tags** | [**CloudResourcesRequestPostBodyItemTags**](CloudResourcesRequestPostBodyItemTags.md) |  | [optional] |
| **compliance_results** | [**Array&lt;CloudResourcesRequestPostBodyItemComplianceResultsInner&gt;**](CloudResourcesRequestPostBodyItemComplianceResultsInner.md) |  | [optional] |

## Example

```ruby
require 'emass_client'

instance = EmassClient::CloudResourcesRequestPostBodyItem.new(
  provider: azure,
  resource_id: /subscriptions/123456789/sample/resource/namespace/default,
  resource_name: Storage Resource,
  resource_type: Microsoft.storage.table,
  initiated_by: john.doe.ctr@mail.mil,
  csp_account_id: 123456789,
  csp_region: useast2,
  is_baseline: true,
  tags: null,
  compliance_results: null
)
```

