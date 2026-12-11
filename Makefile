# make generate rewrites the schema and the four SDKs from the Terraform
# provider that provider/go.mod pins; CI fails when the committed ones differ.
# make build builds the provider plugin and every SDK package into dist/.
#
# The committed SDKs carry no version: builds stamp VERSION (semver), and its
# PyPI form PYPI_VERSION, into the packages.

PACK         := mengi
TFGEN        := pulumi-tfgen-$(PACK)
PROVIDER     := pulumi-resource-$(PACK)
VERSION      ?= 0.0.0-alpha.0+dev
PYPI_VERSION ?= 0.0.0a0+dev
PYTHON       ?= python3
LDFLAGS      := -X github.com/MengiCloud/pulumi-mengi/provider.Version=$(VERSION)
ACC_ENV      ?= .acc/env
ROOT         := $(CURDIR)

.PHONY: generate tfgen schema sdks provider build build_nodejs build_python build_go build_dotnet \
	test testacc bump-tf-provider clean

generate: schema sdks

tfgen:
	cd provider && go build -ldflags "$(LDFLAGS)" -o $(ROOT)/bin/$(TFGEN) ./cmd/$(TFGEN)

schema: tfgen
	bin/$(TFGEN) schema --out provider/cmd/$(PROVIDER)

# Each SDK directory is rewritten whole, so nothing a resource no longer
# needs stays behind. sdk/go.mod sits outside them. The SDKs are generated
# from the schema on disk, so it comes first, also under make -j.
# The .NET generator saves whatever the schema's logoUrl serves as the NuGet
# icon logo.png; NuGet takes only PNG or JPEG, and the logo is an SVG for the
# Pulumi Registry, so the icon is the PNG rendering of it in assets/.
sdks: schema
	rm -rf sdk/nodejs sdk/python sdk/go sdk/dotnet
	bin/$(TFGEN) nodejs --out sdk/nodejs/
	bin/$(TFGEN) python --out sdk/python/
	bin/$(TFGEN) go --out sdk/go/
	bin/$(TFGEN) dotnet --out sdk/dotnet/
	cp assets/logo.png sdk/dotnet/logo.png
	cd sdk && go mod tidy

provider:
	cd provider && go build -ldflags "$(LDFLAGS)" -o $(ROOT)/bin/$(PROVIDER) ./cmd/$(PROVIDER)

build: provider build_nodejs build_python build_go build_dotnet

build_nodejs:
	cd sdk/nodejs && npm install --no-package-lock --no-audit --no-fund && npx tsc
	cp README.md LICENSE sdk/nodejs/package.json sdk/nodejs/bin/
	sed -i.bak -e 's/$${VERSION}/$(VERSION)/' sdk/nodejs/bin/package.json && rm sdk/nodejs/bin/package.json.bak
	mkdir -p dist && cd sdk/nodejs/bin && npm pack --pack-destination $(ROOT)/dist

build_python:
	rm -rf sdk/python/bin
	mkdir -p sdk/python/bin
	cp -R sdk/python/pulumi_mengi sdk/python/pyproject.toml README.md sdk/python/bin/
	sed -i.bak -e 's/^  version = .*/  version = "$(PYPI_VERSION)"/' sdk/python/bin/pyproject.toml && rm sdk/python/bin/pyproject.toml.bak
	$(PYTHON) -m pip wheel --no-deps --wheel-dir dist sdk/python/bin

build_go:
	cd sdk && go build ./... && go vet ./...

build_dotnet:
	echo "$(VERSION)" > sdk/dotnet/version.txt
	cd sdk/dotnet && dotnet build -p:Version=$(VERSION) -p:PackageOutputPath=$(ROOT)/dist

test:
	cd provider && go test ./...

# Lifecycle tests of the TypeScript and Python SDKs against the stack that
# the Terraform provider's scripts/acc-stack.sh starts, whose .acc/env is
# ACC_ENV. They need make build first.
testacc:
	set -a && . $(ACC_ENV) && set +a && cd examples && \
		go test ./... -count=1 -v -timeout 60m $(TESTARGS)

# The regeneration bot's step: pin another commit or tag of the Terraform
# provider (REF=<sha|tag>), then regenerate.
bump-tf-provider:
	@test -n "$(REF)" || { echo "usage: make bump-tf-provider REF=<commit or tag>" >&2; exit 2; }
	cd provider && go get github.com/MengiCloud/terraform-provider-mengi@$(REF) && go mod tidy
	$(MAKE) generate

clean:
	rm -rf bin dist sdk/nodejs/bin sdk/nodejs/node_modules sdk/python/bin sdk/dotnet/bin sdk/dotnet/obj
