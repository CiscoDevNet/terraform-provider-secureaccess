default: test

# Recipes use bash for "set -o pipefail" (the test exit status is kept when its output is piped to tee)
SHELL := /bin/bash

# Shell commands exporting the variables of the .env file, if it exists. Each KEY=VALUE line is taken literally:
# the value is not expanded ($ and # are kept) and quotes are part of it. Empty lines and lines starting with # are ignored.
# Any other line stops the recipe, reporting only its line number, as it may hold a secret.
HASH := \#
LOAD_ENV = if [ -f .env ]; then \
		n=0; \
		while IFS= read -r line || [ -n "$${line}" ]; do \
			n=$$((n + 1)); \
			line="$${line%$$'\r'}"; \
			case "$${line}" in ''|\$(HASH)*) continue ;; esac; \
			if [[ ! "$${line}" =~ ^[A-Za-z_][A-Za-z0-9_]*= ]]; then \
				echo "ERROR: line $${n} of .env is not a KEY=VALUE line (no spaces around =, no export prefix)" >&2; \
				exit 1; \
			fi; \
			export "$${line}"; \
		done < .env; \
	fi

# Run acceptance tests
# Usage: make test [NAME="Definition Name"] [DEBUG=1] [HIGH_VOLUME=1]
# NAME must be a definition name (e.g., "Network Object", "ZTA Profile") matching the name: field in gen/definitions/*.yaml
# It runs the resource and data source tests of this definition, including their variants (e.g. TestAccSecureAccessSite_Sequential)
# HIGH_VOLUME=1 also runs the tests creating hundreds of objects (SECUREACCESS_TEST_HIGH_VOLUME)
.PHONY: test
test:
	@echo "========================================="
	@echo "Running acceptance tests..."
	@echo "========================================="
	@set -o pipefail; \
	$(LOAD_ENV); \
	if [ -z "$${SECUREACCESS_API_KEY}" ] || [ -z "$${SECUREACCESS_API_KEY_SECRET}" ]; then \
		echo "SKIPPED: SECUREACCESS_API_KEY or SECUREACCESS_API_KEY_SECRET is not configured"; \
		echo "To enable tests, configure SECUREACCESS_API_KEY, SECUREACCESS_API_KEY_SECRET and other variables in your .env file"; \
	else \
		TEST_NAME=""; \
		if [ -n "$(NAME)" ]; then \
			MATCH=$$(grep -il '^name: $(NAME)$$' gen/definitions/*.yaml | head -1); \
			if [ -n "$${MATCH}" ]; then \
				DEFNAME=$$(grep -i -m1 -h '^name: $(NAME)$$' "$${MATCH}" | sed 's/^name: //'); \
				CAMEL=$$(echo "$${DEFNAME}" | awk '{for(i=1;i<=NF;i++) $$i=toupper(substr($$i,1,1)) substr($$i,2)} 1' | tr -d ' '); \
				TEST_NAME="^TestAcc(DataSource)?SecureAccess$${CAMEL}(_|$$)"; \
				echo "Resolved definition '$(NAME)' to test pattern: $${TEST_NAME}"; \
			else \
				echo "ERROR: No definition found matching '$(NAME)' in gen/definitions/*.yaml"; \
				exit 1; \
			fi; \
		fi; \
		$(if $(DEBUG),echo "Debug mode enabled - logs will be written to test-output.log";) \
		if [ -n "$${TEST_NAME}" ]; then echo "Running tests matching: $${TEST_NAME}"; fi; \
		TF_ACC=1 \
		$(if $(HIGH_VOLUME),SECUREACCESS_TEST_HIGH_VOLUME=1) \
		$(if $(DEBUG),TF_LOG=Trace) \
		go test -v $${TEST_NAME:+-run "$${TEST_NAME}"} $(TESTARGS) -count 1 -timeout 190m ./internal/provider/... $(if $(DEBUG),2>&1 | tee test-output.log); \
	fi

# Alias of "make test", kept for compatibility
.PHONY: testacc
testacc: test

# Generate code, examples and documentation from definitions
# Usage: make gen [NAME="Definition Name"]
# NAME: The name of a definition, e.g. "Network Object". Without NAME all definitions are rendered (same as "go generate")
.PHONY: gen
gen:
	go run ./gen/generator.go $(if $(NAME),"$(NAME)")
	go run golang.org/x/tools/cmd/goimports -w internal/provider/
	terraform fmt -recursive ./examples/
	go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-name secureaccess --rendered-provider-name terraform-provider-secureaccess
	go run gen/doc_category.go

# Validate the definitions against the generator schema (requires yamale: pip install yamale)
.PHONY: validate
validate:
	yamale -s gen/schema/schema.yaml gen/definitions/
