# EmassClient::CACApi

All URIs are relative to *http://localhost:4010*

| Method | HTTP request | Description |
| ------ | ------------ | ----------- |
| [**add_system_cac**](CACApi.md#add_system_cac) | **POST** /api/systems/{systemId}/approval/cac | Submit control to second role of CAC |
| [**get_system_cac**](CACApi.md#get_system_cac) | **GET** /api/systems/{systemId}/approval/cac | Get location of one or many controls in CAC |


## add_system_cac

> <CacResponsePost> add_system_cac(system_id, cac_request_post_body_item)

Submit control to second role of CAC

**Request Body Required Fields** - `controlAcronym` - `comments`  **NOTES:** - Comments `comments` are not required at the first role of the CAC but are required at the second role of the CAC. Comments cannot exceed 10,000 characters. - POST requests will only yield successful results if the control is currently sitting at the first role of the CAC. If the control is not currently sitting at the first role, then an error will be returned.

### Examples

```ruby
require 'time'
require 'emass_client'
# setup authorization
EmassClient.configure do |config|
  # Configure API key authorization: apiKey
  config.api_key['api-key'] = 'YOUR API KEY'
  # Uncomment the following line to set a prefix for the API key, e.g. 'Bearer' (defaults to nil)
  # config.api_key_prefix['api-key'] = 'Bearer'

  # Configure API key authorization: mockType
  config.api_key['Prefer'] = 'YOUR API KEY'
  # Uncomment the following line to set a prefix for the API key, e.g. 'Bearer' (defaults to nil)
  # config.api_key_prefix['Prefer'] = 'Bearer'

  # Configure API key authorization: userId
  config.api_key['user-uid'] = 'YOUR API KEY'
  # Uncomment the following line to set a prefix for the API key, e.g. 'Bearer' (defaults to nil)
  # config.api_key_prefix['user-uid'] = 'Bearer'
end

api_instance = EmassClient::CACApi.new
system_id = 35 # Integer | **System Id**: The unique system record identifier.
cac_request_post_body_item = [EmassClient::CacRequestPostBodyItem.new({control_acronym: 'AC-3'})] # Array<CacRequestPostBodyItem> | Example request body for adding control(s) to second role of CAC

begin
  # Submit control to second role of CAC
  result = api_instance.add_system_cac(system_id, cac_request_post_body_item)
  p result
rescue EmassClient::ApiError => e
  puts "Error when calling CACApi->add_system_cac: #{e}"
end
```

#### Using the add_system_cac_with_http_info variant

This returns an Array which contains the response data, status code and headers.

> <Array(<CacResponsePost>, Integer, Hash)> add_system_cac_with_http_info(system_id, cac_request_post_body_item)

```ruby
begin
  # Submit control to second role of CAC
  data, status_code, headers = api_instance.add_system_cac_with_http_info(system_id, cac_request_post_body_item)
  p status_code # => 2xx
  p headers # => { ... }
  p data # => <CacResponsePost>
rescue EmassClient::ApiError => e
  puts "Error when calling CACApi->add_system_cac_with_http_info: #{e}"
end
```

### Parameters

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **system_id** | **Integer** | **System Id**: The unique system record identifier. |  |
| **cac_request_post_body_item** | [**Array&lt;CacRequestPostBodyItem&gt;**](CacRequestPostBodyItem.md) | Example request body for adding control(s) to second role of CAC |  |

### Return type

[**CacResponsePost**](CacResponsePost.md)

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## get_system_cac

> <CacResponseGet> get_system_cac(system_id, opts)

Get location of one or many controls in CAC

Returns the location of a system's package in the Control Approval Chain (CAC) for matching `systemId` path parameter

### Examples

```ruby
require 'time'
require 'emass_client'
# setup authorization
EmassClient.configure do |config|
  # Configure API key authorization: apiKey
  config.api_key['api-key'] = 'YOUR API KEY'
  # Uncomment the following line to set a prefix for the API key, e.g. 'Bearer' (defaults to nil)
  # config.api_key_prefix['api-key'] = 'Bearer'

  # Configure API key authorization: mockType
  config.api_key['Prefer'] = 'YOUR API KEY'
  # Uncomment the following line to set a prefix for the API key, e.g. 'Bearer' (defaults to nil)
  # config.api_key_prefix['Prefer'] = 'Bearer'

  # Configure API key authorization: userId
  config.api_key['user-uid'] = 'YOUR API KEY'
  # Uncomment the following line to set a prefix for the API key, e.g. 'Bearer' (defaults to nil)
  # config.api_key_prefix['user-uid'] = 'Bearer'
end

api_instance = EmassClient::CACApi.new
system_id = 35 # Integer | **System Id**: The unique system record identifier.
opts = {
  control_acronyms: 'control_acronyms_example' # String | **Control Acronym**: Filter query by given system acronym (single value or comma separated).
}

begin
  # Get location of one or many controls in CAC
  result = api_instance.get_system_cac(system_id, opts)
  p result
rescue EmassClient::ApiError => e
  puts "Error when calling CACApi->get_system_cac: #{e}"
end
```

#### Using the get_system_cac_with_http_info variant

This returns an Array which contains the response data, status code and headers.

> <Array(<CacResponseGet>, Integer, Hash)> get_system_cac_with_http_info(system_id, opts)

```ruby
begin
  # Get location of one or many controls in CAC
  data, status_code, headers = api_instance.get_system_cac_with_http_info(system_id, opts)
  p status_code # => 2xx
  p headers # => { ... }
  p data # => <CacResponseGet>
rescue EmassClient::ApiError => e
  puts "Error when calling CACApi->get_system_cac_with_http_info: #{e}"
end
```

### Parameters

| Name | Type | Description | Notes |
| ---- | ---- | ----------- | ----- |
| **system_id** | **Integer** | **System Id**: The unique system record identifier. |  |
| **control_acronyms** | **String** | **Control Acronym**: Filter query by given system acronym (single value or comma separated). | [optional] |

### Return type

[**CacResponseGet**](CacResponseGet.md)

### Authorization

[apiKey](../README.md#apiKey), [mockType](../README.md#mockType), [userId](../README.md#userId)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

