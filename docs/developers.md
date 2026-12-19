# Developers Instructions

The documentation provided in this repository describes the eMASS REST API structure. It is an OpenAPI (v3.0.3) compliant specification, `docs/eMASSRestOpenApi.yaml`, describing the eMASS RESTful API web services (endpoints).

The API is documented in YAML and can be viewed with Swagger Editor or Visual Studio Code (VSC) with Swagger and YAML extensions.

The commands on this page are run from the repository root.

## Visualizing 
### Viewing the API via Swagger

There are online tools for viewing and editing OpenAPI compliant RESTful APIs such as the eMASS API, for example Swagger Editor and SwaggerHub.


***Note***: We recommend utilizing the instruction provided here for viewing or editing the eMASS API.

### Generate the API documentation (html)
The generated eMASS API documentation is published on the [eMASS API Specification](https://mitre.github.io/emass_client/docs/redoc/) page. The `docs.yml` workflow builds it from the specification with `redoc-cli` each time the site is published, so the published page follows the specification on `main`.

To build the same page locally, for example to preview a change to the specification:
```bash
npx redoc-cli bundle docs/eMASSRestOpenApi.yaml -o output/eMASS.html
```

The command writes a single dependency-free HTML file, `output/eMASS.html`, which can be opened in any web browser.

## Development Environment
### Setting up Visual Studio Code (VSC)
Install these Extensions (Ctrl+Shift+X):
* YAML ([link](https://marketplace.visualstudio.com/items?itemName=redhat.vscode-yaml))
* Swagger Viewer ([link](https://marketplace.visualstudio.com/items?itemName=Arjun.swagger-viewer))
* OpenAPI Swagger Editor ([link](https://marketplace.visualstudio.com/items?itemName=42Crunch.vscode-openapi))
* Swagger Snippets ([link](https://marketplace.visualstudio.com/items?itemName=adisreyaj.swagger-snippets), optional)

### Setting up PRISM HTTP mock Server
Install prism (if not installed) via npm:
``` npm
npm install -g @stoplight/prism-cli
```

Run the prism server on the localhost, use the -p parameter to set the port (using 4010)
``` node
prism mock -p 4010 docs/eMASSRestOpenApi.yaml
```

To invoke the mock server interactive use the -d parameter (provides fake responses using x-faker)
``` node
prism mock -d -p 4010 docs/eMASSRestOpenApi.yaml
```
**Note:**
* The Prism commands above are run from the repository root
* If using VSC, Prism restarts automatically when the yaml file is modified and saved
* Use `npx` to run these tools without installing them globally, for example `npx @stoplight/prism-cli mock -p 4010 docs/eMASSRestOpenApi.yaml`

Now you can access the mock API endpoints utilizing either CURL or the Swagger Editor. The following curl command invokes the systems endpoint with a query parameter of policy=rmf:
``` node
curl -X GET "http://localhost:4010/api/systems?policy=rmf" -H  "accept: application/json" -H  "api-key: f32516cc-57d3-43f5-9e16-8f86780a4cce" -H  "user-uid: 1647389405"
```
**Note:** The API expects an api-key and user-uid in the request headers for all endpoint calls. For interacting with the mock server, simply use any arbitrary value for these keys.

## Diagrams
The diagrams in the README are written in [D2](https://d2lang.com/). Each has a text source next to its rendered image in `images/`:

| Diagram | Source | Rendered image |
|---|---|---|
| Repository architecture | `images/emass_client_architecture.d2` | `images/emass_client_architecture.svg` |
| Client applications | `images/emass_client_applications.d2` | `images/emass_client_applications.svg` |

To change a diagram, edit the `.d2` file, render it, and commit both files. To add one, create a new `.d2` file in `images/`; nothing else needs to change.

```script
npm run diagrams
```

That renders every `.d2` source to an `.svg` of the same name beside it. It requires the [`d2`](https://d2lang.com/tour/install) command.

`docs.yml` checks the diagrams on every pull request: each source must have an image, each must render, and a source whose change alters the drawing must have had its image re-rendered. The same checks run locally with `npm run diagrams:check`. When the site is published the diagrams are rendered again from their sources.

`images/emass_data_access_card.jpg` is a screenshot of the eMASS interface, not a diagram, and has no source file.

## Building an eMASS Client SDK
The API clients are generated utilizing the [OpenAPI Generator](https://github.com/OpenAPITools/openapi-generator) CLI.

**Note:** Currently there are four (4) client SDKs (ruby, typescript-axios, python, and go) generated in this repository. They are regenerated with `npm run generate` and committed together with the specification change that produced them; a GitHub Actions check on each pull request confirms the committed clients match the generator output.

The Go client differs from the other three in two ways worth knowing:

- **It is consumed directly from this repository, not from a package registry.** There is no publish workflow for it, because a Go release is a tag. Consumers import `github.com/mitre/emass_client/src/go_client/v3` and resolve a version from tags of the form `src/go_client/v3.22.0`.
- **Its module path is set through `gitRepoId`, not a template.** The Go generator exposes no `moduleName` option; the module path written into `go.mod` is composed from `gitHost/gitUserId/gitRepoId`. Setting `gitRepoId` to `emass_client/src/go_client/v3` therefore produces the correct module path with no mustache override, which is why `src/openapi/templates/go/` contains only a config file. The `/v3` suffix is required by Go for any major version at or above 2, and it tracks the specification's major version as the other clients' package versions do.

The `src/go_client/` tag prefix follows from the first point: Go identifies a module in a subdirectory by prefixing its tags with the path to it.

### Tagging a Go release

Step 6 of the README's generation process says to tag the commit on `main` that holds the regenerated Go client. Which commit that is, and why it matters:

- **Normally it is the merge commit.** The clients are regenerated and committed in the pull request, so merging brings them to `main` together with the specification change.
- **Unless the generation workflow adds one.** That workflow still runs on `main` after the merge as a safeguard. If it produces a "CI Build Client Artifacts" commit, the clients committed in the pull request were stale, and that later commit is the one to tag. Wait for the workflow to finish before tagging.

A mistake here is not cheaply undone. The [Go Modules Reference](https://go.dev/ref/mod#vcs-version) says a tag "should not be deleted or changed to a different revision", and the module proxy keeps serving whatever revision it saw first — so re-pointing a tag does not reach consumers who have already resolved it. The remedy for a bad version is a [`retract`](https://go.dev/ref/mod#go-mod-file-retract) directive in a later release, not a moved tag.

Two consequences worth planning around:

- **Spend a pre-release first when the client is unproven.** A tag such as `src/go_client/v3.22.0-beta.1`, as the [release workflow guide](https://go.dev/doc/modules/release-workflow#pre-release) recommends, lets a consumer try the client before the final version number is spent.
- **`@latest` is not meaningful until a tag exists.** Until some `src/go_client/v3.*` tag is published, `go get <module>@latest` resolves to a pseudo-version of `main` rather than to any released version.

### Generate an eMASS Client

#### Regenerating the clients in this repository
The four clients are generated with the [OpenAPI Generator CLI npm wrapper](https://github.com/OpenAPITools/openapi-generator-cli), configured in `openapitools.json` at the repository root. That file is the one place that sets the generator version and, for each client, the generator name, configuration file, template directory and output directory. `generate-clients.yml` runs the same command.

On a pull request that workflow regenerates the clients and fails if they differ from what the pull request commits. Commit the regenerated clients with the change to the specification, a template or `openapitools.json` that produced them.

Requirements are Node.js 22 or later and a Java runtime. The wrapper downloads the pinned generator jar the first time it runs; Docker is not needed.

```script
npm ci                 # once: installs the pinned wrapper
npm run generate       # all four clients
npm run generate:go    # one client: ruby, typescript, python or go
```

Each client is written to a directory at the repository root, which is ignored by git:

| Client | Key in `openapitools.json` | Generator | Written to | Lives in |
|---|---|---|---|---|
| Ruby | `ruby` | `ruby` | `ruby-client` | `src/ruby_client` |
| TypeScript | `typescript` | `typescript-axios` | `typescript-axios-client` | `src/typescript_client` |
| Python | `python` | `python` | `python-client` | `src/python_client` |
| Go | `go` | `go` | `go-client` | `src/go_client` |

Move the result into place as `generate-clients.yml` does, for example for Go:

```script
rm -R src/go_client && mv go-client src/go_client
cp LICENSE.md NOTICE.md src/go_client/
```

The second command gives the client the project's license and notice, unchanged. Do the same for each client you regenerate: every client is packaged and distributed from its own directory, so the files have to be inside it.

For Go, finish as CI does — the generator emits unformatted code, and writes require blocks the client does not use:

```script
cd src/go_client && gofmt -w . && go mod tidy && go build ./... && go vet ./...
cd ../../test/go_consumer && go test ./... -count=1
```

Two things to keep in mind when editing `openapitools.json`. The generator name is not always the directory name: TypeScript generates with `typescript-axios` but keeps its config and templates under `typescript`. And `templateDir` is never optional — leaving it out silently drops this repository's template overrides.

Go has four overrides, each carrying a comment at the top of the file stating what it changes and why:

| Template | What it changes |
|---|---|
| `api.mustache` | An optional query parameter the caller did not set is not sent; a failed read of a file being uploaded is returned instead of discarded. |
| `client.mustache` | With `Debug` set, the logged copy of a request shows `REDACTED` in place of the `api-key` and `user-uid` values (and of `Authorization`, `Proxy-Authorization` and `Cookie`). The request sent is unchanged. |
| `configuration.mustache` | The default HTTP client refuses a redirect to another host, rather than carrying `api-key` and `user-uid` there. The policy is exported as `RefuseCrossHostRedirect` so a caller that supplies its own HTTP client can keep it. |
| `README.mustache` | One authorization example carrying both required headers, in place of the stock one-per-scheme examples; plus instance, client-certificate and behaviour notes. |

An override is a maintenance commitment: when the pinned generator version moves, re-extract the stock template with `openapi-generator author template -g go` and reapply each change, then check the diff against stock is still only what the header describes.

The Go entry also sets `"globalProperty": "apiTests=false"`. Without it the generator writes 104 test stubs that only call `t.Skip`, and a `testify` dependency used by nothing else; with it the published module needs no dependencies at all.

To move to a different generator version, change `generator-cli.version` in `openapitools.json`. It is the only place the version is set.

#### Using Java executables
Follow these steps to generate an eMASS client for additional supported language provided by the [OpenAPI Generator](https://github.com/OpenAPITools/openapi-generator) CLI:
- Step 1
  
  Install the [OpenAPI Generator](https://github.com/OpenAPITools/openapi-generator#1---installation) 

  [Download the executable jar](https://github.com/OpenAPITools/openapi-generator#13---download-jar) file and set up a launcher script that will on invocation of the ```openapi-generator-cli```, query the GitHub repository for the most recently released version

- Step 2
  
  Determine if the client desired language is supported by the OpenAPI CLI, invoke the following command to list all current supported client languages:

  ```script
  java -jar openapi-generator-cli list
  ```
- Step 3
  
  To generate the client use the following command ([more details](https://github.com/OpenAPITools/openapi-generator#3---usage)):
  ```script
  java -jar openapi-generator-cli generate -i docs/eMASSRestOpenApi.yaml -g [language] -t templates\directory -c templates\config.json -o output\directory
  ```
  Where:
  
  | Option | Description                                                  |
  | :----: | ------------------------------------------------------------ |
  |   -i   | \<spec file\>, --input-spec \<spec file> location of the OpenAPI spec, as URL or file (required if not loaded via config using -c) |
  |   -g   | \<generator name>, --generator-name \<generator name> generator to use (see list command for list) |
  |   -t   | \<template directory>, --template-dir \<template directory> folder containing the template files |
  |  -c*   | \<configuration file>, --config \<configuration file> Path to configuration file. It can be JSON or YAML |
  |   -o   | \<output directory>, --output \<output directory> where to write the generated files (current dir by default) |
  
  
  \* If file is JSON, the content should have the format
  
      {"optionKey":"optionValue", "optionKey1":"optionValue1"...}
  
    If file is YAML, the content should have the format
  
      optionKey: optionValue. 
  
    Supported options can be different for each language. 
  
    Run config-help -g {generator name} command for language-specific config options.  
  
    For a complete list of available parameters use:
    ```script
    java -jar openapi-generator-cli help generate
    ```
  
- Step 4
  
  To automate the generation process in CI, see `.github/workflows/generate-clients.yml`, which runs the command described in [Regenerating the clients in this repository](#regenerating-the-clients-in-this-repository).

#### Using Docker 
An OpenAPI Generator CLI Docker Image solution is available and documented here as a [Public Pre-built Docker image](https://github.com/OpenAPITools/openapi-generator#16---docker).

Available options are:

- Use the official CLI
    ```
    docker pull openapitools/openapi-generator-cli
    ```
 - Run openapi-generator as a web service
    ```
    docker pull openapitools/openapi-generator-online
    docker run -d -e GENERATOR_HOST=http://12.34.56.78 -p 80:8080 openapitools/openapi-generator-online
    ```
      (where 12.34.56.78 is your server IP address)

This repository's own clients are not generated with Docker; see [Regenerating the clients in this repository](#regenerating-the-clients-in-this-repository).


---

NOTICE

©2026 The MITRE Corporation.

Approved for Public Release; Distribution Unlimited. Case Number 26-0705.
NOTICE

MITRE hereby grants express written permission to use, reproduce, distribute, modify, and otherwise leverage this software to the extent permitted by the licensed terms provided in the LICENSE.md file included with this project.
NOTICE

This software was produced for the U. S. Government under Contract Number HHSM-500-2012-00008I, and is subject to Federal Acquisition Regulation Clause 52.227-14, Rights in Data-General.

No other use other than that granted to the U. S. Government, or to those acting on behalf of the U. S. Government under that Clause is authorized without the express written permission of The MITRE Corporation. DISA STIGs are published by DISA, see: https://public.cyber.mil/privacy-security/
