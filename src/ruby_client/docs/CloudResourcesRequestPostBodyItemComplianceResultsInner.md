# EmassClient::CloudResourcesRequestPostBodyItemComplianceResultsInner

## Properties

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **csp_policy_definition_id** | **String** | [Required] Unique identifier/compliance namespace for CSP/Resource&#39;s policy definition/compliance check |  |
| **policy_definition_title** | **String** | [Required] Friendly policy/compliance check title. Recommend short title |  |
| **is_compliant** | **Boolean** | [Required] Compliance status of the policy for the identified cloud resource |  |
| **compliance_check_timestamp** | **Integer** | [Optional] Unix date format | [optional] |
| **control** | **String** | [Optional] Comma separated correlation to Security Control (e.g. exact NIST Control acronym) | [optional] |
| **assessment_procedure** | **String** | [Optional] Comma separated correlation to Assessment Procedure (i.e. CCI number for DoD Control Set) | [optional] |
| **compliance_reason** | **String** | [Optional] Reason/comments for compliance result | [optional] |
| **policy_deployment_name** | **String** | [Optional] Name of policy deployment | [optional] |
| **policy_deployment_version** | **String** | [Optional] Version of policy deployment | [optional] |
| **severity** | **String** | [Optional] Severity value | [optional] |

## Example

```ruby
require 'emass_client'

instance = EmassClient::CloudResourcesRequestPostBodyItemComplianceResultsInner.new(
  csp_policy_definition_id: /providers/sample/policy/namespace/au11_policy,
  policy_definition_title: AU-11 - Audit Record Retention,
  is_compliant: false,
  compliance_check_timestamp: 1644003780,
  control: AU-11,
  assessment_procedure: 000167,000168,
  compliance_reason: retention period not configured,
  policy_deployment_name: testDeployment,
  policy_deployment_version: 1.0.0,
  severity: High
)
```

