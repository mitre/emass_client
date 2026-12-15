# CloudResourcesRequestPostBodyItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**provider** | **str** | [Required] Cloud service provider name | 
**resource_id** | **str** | [Required] Unique identifier/resource namespace for policy compliance result | 
**resource_name** | **str** | [Required] Friendly name of Cloud resource | 
**resource_type** | **str** | [Required] Type of Cloud resource | 
**initiated_by** | **str** | [Optional] Email of POC | [optional] 
**csp_account_id** | **str** | [Optional] System/owner&#39;s CSP account ID/number | [optional] 
**csp_region** | **str** | [Optional] CSP region of system | [optional] 
**is_baseline** | **bool** | [Optional] True/false flag for providing results as baseline. If true, all existing compliance results for the resourceId will be replaced by results in the current call | [optional] 
**tags** | [**CloudResourcesRequestPostBodyItemTags**](CloudResourcesRequestPostBodyItemTags.md) |  | [optional] 
**compliance_results** | [**List[CloudResourcesRequestPostBodyItemComplianceResultsInner]**](CloudResourcesRequestPostBodyItemComplianceResultsInner.md) |  | [optional] 

## Example

```python
from emass_client.models.cloud_resources_request_post_body_item import CloudResourcesRequestPostBodyItem

# TODO update the JSON string below
json = "{}"
# create an instance of CloudResourcesRequestPostBodyItem from a JSON string
cloud_resources_request_post_body_item_instance = CloudResourcesRequestPostBodyItem.from_json(json)
# print the JSON string representation of the object
print(CloudResourcesRequestPostBodyItem.to_json())

# convert the object into a dict
cloud_resources_request_post_body_item_dict = cloud_resources_request_post_body_item_instance.to_dict()
# create an instance of CloudResourcesRequestPostBodyItem from a dict
cloud_resources_request_post_body_item_from_dict = CloudResourcesRequestPostBodyItem.from_dict(cloud_resources_request_post_body_item_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


