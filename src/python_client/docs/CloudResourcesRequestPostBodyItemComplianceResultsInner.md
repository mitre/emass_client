# CloudResourcesRequestPostBodyItemComplianceResultsInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**csp_policy_definition_id** | **str** | [Required] Unique identifier/compliance namespace for CSP/Resource&#39;s policy definition/compliance check | 
**policy_definition_title** | **str** | [Required] Friendly policy/compliance check title. Recommend short title | 
**is_compliant** | **bool** | [Required] Compliance status of the policy for the identified cloud resource | 
**compliance_check_timestamp** | **int** | [Optional] Unix date format | [optional] 
**control** | **str** | [Optional] Comma separated correlation to Security Control (e.g. exact NIST Control acronym) | [optional] 
**assessment_procedure** | **str** | [Optional] Comma separated correlation to Assessment Procedure (i.e. CCI number for DoD Control Set) | [optional] 
**compliance_reason** | **str** | [Optional] Reason/comments for compliance result | [optional] 
**policy_deployment_name** | **str** | [Optional] Name of policy deployment | [optional] 
**policy_deployment_version** | **str** | [Optional] Version of policy deployment | [optional] 
**severity** | **str** | [Optional] Severity value | [optional] 

## Example

```python
from emass_client.models.cloud_resources_request_post_body_item_compliance_results_inner import CloudResourcesRequestPostBodyItemComplianceResultsInner

# TODO update the JSON string below
json = "{}"
# create an instance of CloudResourcesRequestPostBodyItemComplianceResultsInner from a JSON string
cloud_resources_request_post_body_item_compliance_results_inner_instance = CloudResourcesRequestPostBodyItemComplianceResultsInner.from_json(json)
# print the JSON string representation of the object
print(CloudResourcesRequestPostBodyItemComplianceResultsInner.to_json())

# convert the object into a dict
cloud_resources_request_post_body_item_compliance_results_inner_dict = cloud_resources_request_post_body_item_compliance_results_inner_instance.to_dict()
# create an instance of CloudResourcesRequestPostBodyItemComplianceResultsInner from a dict
cloud_resources_request_post_body_item_compliance_results_inner_from_dict = CloudResourcesRequestPostBodyItemComplianceResultsInner.from_dict(cloud_resources_request_post_body_item_compliance_results_inner_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


