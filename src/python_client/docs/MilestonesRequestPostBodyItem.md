# MilestonesRequestPostBodyItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**description** | **str** | [Required] Provide a description of the milestone. | 
**scheduled_completion_date** | **int** | [Required] Unix date format. | 

## Example

```python
from emass_client.models.milestones_request_post_body_item import MilestonesRequestPostBodyItem

# TODO update the JSON string below
json = "{}"
# create an instance of MilestonesRequestPostBodyItem from a JSON string
milestones_request_post_body_item_instance = MilestonesRequestPostBodyItem.from_json(json)
# print the JSON string representation of the object
print(MilestonesRequestPostBodyItem.to_json())

# convert the object into a dict
milestones_request_post_body_item_dict = milestones_request_post_body_item_instance.to_dict()
# create an instance of MilestonesRequestPostBodyItem from a dict
milestones_request_post_body_item_from_dict = MilestonesRequestPostBodyItem.from_dict(milestones_request_post_body_item_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


