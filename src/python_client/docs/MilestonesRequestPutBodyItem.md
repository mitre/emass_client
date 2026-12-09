# MilestonesRequestPutBodyItem


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**milestone_id** | **int** | [Required] Unique milestone identifier. | 
**description** | **str** | [Required] Provide a description of the milestone. | 
**scheduled_completion_date** | **int** | [Required] Unix date format. | 

## Example

```python
from emass_client.models.milestones_request_put_body_item import MilestonesRequestPutBodyItem

# TODO update the JSON string below
json = "{}"
# create an instance of MilestonesRequestPutBodyItem from a JSON string
milestones_request_put_body_item_instance = MilestonesRequestPutBodyItem.from_json(json)
# print the JSON string representation of the object
print(MilestonesRequestPutBodyItem.to_json())

# convert the object into a dict
milestones_request_put_body_item_dict = milestones_request_put_body_item_instance.to_dict()
# create an instance of MilestonesRequestPutBodyItem from a dict
milestones_request_put_body_item_from_dict = MilestonesRequestPutBodyItem.from_dict(milestones_request_put_body_item_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


