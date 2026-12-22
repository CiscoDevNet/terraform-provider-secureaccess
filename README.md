[![Tests](https://github.com/CiscoDevNet/terraform-provider-secureaccess/actions/workflows/test.yml/badge.svg)](https://github.com/CiscoDevNet/terraform-provider-secureaccess/actions/workflows/test.yml)

# Terraform Provider Cisco Secure Access

The Secure Access provider provides resources to interact with a Cisco Secure Access (CSA) over the REST API.

Documentation: <https://registry.terraform.io/providers/CiscoDevNet/secureaccess/latest>

## Requirements

- [Terraform](https://www.terraform.io/downloads.html) >= 1.0
- [Go](https://golang.org/doc/install) >= 1.26.6

## Building The Provider

1. Clone the repository
2. Enter the repository directory
3. Build the provider using the Go `install` command:

```shell
go install
```

## Adding Dependencies

This provider uses [Go modules](https://github.com/golang/go/wiki/Modules).
Please see the Go documentation for the most up to date information about using Go modules.

To add a new dependency `github.com/author/dependency` to your Terraform provider:

```shell
go get github.com/author/dependency
go mod tidy
```

Then commit the changes to `go.mod` and `go.sum`.

## Using the provider

This Terraform Provider is available to install automatically via `terraform init`. If you're building the provider, follow the instructions to
[install it as a plugin.](https://www.terraform.io/docs/plugins/basics.html#installing-a-plugin)
After placing it into your plugins directory, run `terraform init` to initialize it.

Additional documentation, including available resources and their arguments/attributes can be found on the [Terraform documentation website](https://registry.terraform.io/providers/CiscoDevNet/secureaccess/latest/docs).

## Developing the Provider

If you wish to work on the provider, you'll first need [Go](http://www.golang.org) installed on your machine (see [Requirements](#requirements) above).

To compile the provider, run `go install`. This will build the provider and put the provider binary in the `$GOPATH/bin` directory.

To generate or update documentation, run `go generate`.

## Acceptance tests

In order to run the full suite of acceptance tests, run `make test`. Make sure the respective environment variables are set (`SECUREACCESS_API_KEY` and `SECUREACCESS_API_KEY_SECRET`), e.g. in a `.env` file created from [.env.sample](.env.sample).

Note: Acceptance tests create real resources in the Secure Access organization of the API key.

```shell
make test
```

To run only the tests of one definition, pass its name, e.g. `make test NAME="Network Object"`. Add `DEBUG=1` to write a trace log to `test-output.log`, and `HIGH_VOLUME=1` to also run the tests creating hundreds of objects.

To regenerate the code, examples and documentation, run `make gen` (or `make gen NAME="Network Object"` for a single definition).
