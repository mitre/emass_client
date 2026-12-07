# EmassClient::TestResultsRequestPostBodyItem

## Properties

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **tested_by** | **String** | [Required] Last Name, First Name. 100 Characters. |  |
| **test_date** | **Integer** | [Required] Unix time format. |  |
| **description** | **String** | [Required] Include description of test result. 4000 Characters. |  |
| **compliance_status** | **String** | [Required] Test result compliance status |  |
| **assessment_procedure** | **String** | [Required] The Security Control Assessment Procedure being assessed. |  |

## Example

```ruby
require 'emass_client'

instance = EmassClient::TestResultsRequestPostBodyItem.new(
  tested_by: Smith, Joe,
  test_date: 1638741660,
  description: Test result description,
  compliance_status: Compliant,
  assessment_procedure: AC-1.1
)
```

