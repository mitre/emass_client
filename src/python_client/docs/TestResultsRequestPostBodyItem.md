# TestResultsRequestPostBodyItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**tested_by** | **str** | [Required] Last Name, First Name. 100 Characters. | 
**test_date** | **int** | [Required] Unix time format. | 
**description** | **str** | [Required] Include description of test result. 4000 Characters. | 
**compliance_status** | **str** | [Required] Test result compliance status | 
**assessment_procedure** | **str** | [Required] The Security Control Assessment Procedure being assessed. | 

## Example

```python
from emass_client.models.test_results_request_post_body_item import TestResultsRequestPostBodyItem

# TODO update the JSON string below
json = "{}"
# create an instance of TestResultsRequestPostBodyItem from a JSON string
test_results_request_post_body_item_instance = TestResultsRequestPostBodyItem.from_json(json)
# print the JSON string representation of the object
print(TestResultsRequestPostBodyItem.to_json())

# convert the object into a dict
test_results_request_post_body_item_dict = test_results_request_post_body_item_instance.to_dict()
# create an instance of TestResultsRequestPostBodyItem from a dict
test_results_request_post_body_item_from_dict = TestResultsRequestPostBodyItem.from_dict(test_results_request_post_body_item_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


