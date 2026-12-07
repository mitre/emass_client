# ContainerScanRequestPostBodyItemBenchmarksInner


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**benchmark** | **str** | [Required] Identifier of the benchmark/grouping of compliance results. (e.g. for STIG results, provide the benchmark id for the STIG technology) | 
**is_baseline** | **bool** | [Optional] True/false flag for providing results as baseline. If true, all existing compliance results for the provided benchmark within the container will be replaced by results in the current call | [optional] 
**version** | **int** | [Optional] The benchmark version. | [optional] 
**release** | **int** | [Optional] The benchmark release. | [optional] 
**results** | [**List[ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner]**](ContainerScanRequestPostBodyItemBenchmarksInnerResultsInner.md) |  | [optional] 

## Example

```python
from emass_client.models.container_scan_request_post_body_item_benchmarks_inner import ContainerScanRequestPostBodyItemBenchmarksInner

# TODO update the JSON string below
json = "{}"
# create an instance of ContainerScanRequestPostBodyItemBenchmarksInner from a JSON string
container_scan_request_post_body_item_benchmarks_inner_instance = ContainerScanRequestPostBodyItemBenchmarksInner.from_json(json)
# print the JSON string representation of the object
print(ContainerScanRequestPostBodyItemBenchmarksInner.to_json())

# convert the object into a dict
container_scan_request_post_body_item_benchmarks_inner_dict = container_scan_request_post_body_item_benchmarks_inner_instance.to_dict()
# create an instance of ContainerScanRequestPostBodyItemBenchmarksInner from a dict
container_scan_request_post_body_item_benchmarks_inner_from_dict = ContainerScanRequestPostBodyItemBenchmarksInner.from_dict(container_scan_request_post_body_item_benchmarks_inner_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


