.PHONY: version name package all dist clean cover vet fmt test report report-live report-clean bench bench-pkg bench-compare install-hooks

# Functions
not-containing = $(foreach v,$(2),$(if $(findstring $(1),$(v)),,$(v)))

# Executable names
APP_NAME := most-frequent-items

# Git specific information
SHA              := $(shell git rev-parse --short HEAD)
BRANCH           := $(subst /,-,$(shell git rev-parse --abbrev-ref HEAD))
VER              := $(shell git describe --abbrev=0 --tags && echo $? || echo "0.0.1")
VERSION          := $(VER)-$(BRANCH)
BUILD            := $(SHA)-$(BRANCH)

# Custom go path for project
DIR              := ${PWD}
CMD_DIR          := $(DIR)/cmd
INTERNAL_DIR     := $(DIR)/internal
TMP_DIR          := $(DIR)/tmp
DIST_DIR         := $(DIR)/dist
BIN_DIR          := $(DIR)/bin
FILES            := `go list ./pkg/...`

# Go setup
GO           := go
TEST         := ${GO} test
LIST         := ${GO} list
TIMEOUT      := 60m

# Sources and Targets
EXECUTABLES  := $(BIN_DIR)/$(APP_NAME)

# Build Binaries setting main.version and main.build vars
LDFLAGS      := -ldflags "-X main.version=$(VERSION) -X main.build=$(BUILD)"

# Package target
PACKAGE      := ${DIST_DIR}/$(APP_NAME)-$(VERSION).tar.gz

.DEFAULT: all

all: | clean vet fmt lint $(EXECUTABLES)

# print the version
version:
	@echo $(VERSION)

# print the name of the app
name:
	@echo $(APP_NAME)

# print the package path
package:
	@echo $(PACKAGE)

$(RUN_TEST)
ifneq ($(RUN),)
	RUN_TEST:=-run $(RUN)
endif

# This defines the req's for each binary
# if you only have one then these can be placed under
# $(EXECUTABLES): Target
# you must define the main file for each binary that will
# be placed in bin.
# For Example:
# -----------
# binary #1
# bin/$(APP_NAME): main.go pkg/* $(DEPENDENCIES_DIR)
# binary #2
# bin/my_other_bin: other.go pkg/* $(DEPENDENCIES_DIR)
$(BIN_DIR)/$(APP_NAME): $(CMD_DIR)/$(APP_NAME)/main.go pkg/* internal/pkg/*

$(EXECUTABLES):
	$(GO) build $(LDFLAGS) -race -o $@ $<

test: vet fmt lint
	$(TEST) -v -timeout $(TIMEOUT) -cover $(FILES) $(RUN_TEST)

bench: vet fmt lint
	$(TEST) -bench . $(FILES)

report:
	@if [ -f benchmarks_raw.log ]; then \
		echo "Found pre-saved benchmarks_raw.log. Generating report from cache..."; \
		go run cmd/benchviz/main.go -file benchmarks_raw.log; \
	else \
		echo "No benchmarks_raw.log found. Running live benchmark suite..."; \
		go run cmd/benchviz/main.go; \
	fi

report-live:
	@echo "Forcing a live benchmark suite run..."
	go run cmd/benchviz/main.go

# Run the benchmarks of one package only, instead of the full ./pkg sweep.
# Usage: make bench-pkg PKG=./pkg/frequency/countmin COUNT=5
# COUNT (default 1) is passed through to `go test -count`; use >=5 if you
# intend to feed the resulting log into `make bench-compare` below, since a
# single sample (COUNT=1) can't support the significance check.
PKG   ?= ./pkg/...
COUNT ?= 1
bench-pkg:
	@echo "Running benchmarks for $(PKG) (count=$(COUNT))..."
	go run cmd/benchviz/main.go -pkg "$(PKG)" -count $(COUNT)

# Compare two previously-saved benchmark logs (e.g. one from before a change,
# one from after) and report the %% change per benchmark, flagging whether
# each change looks significant relative to its own run-to-run noise.
# Usage: make bench-compare OLD=before.log NEW=after.log
bench-compare:
	@if [ -z "$(OLD)" ] || [ -z "$(NEW)" ]; then \
		echo "Usage: make bench-compare OLD=<path> NEW=<path>"; \
		exit 1; \
	fi
	go run cmd/benchviz/main.go -old "$(OLD)" -new "$(NEW)"

report-clean:
	@echo "Cleaning up generated reports and raw benchmark logs..."
	rm -f benchmark_report.html benchmarks_raw.log

cover: test
	@for d in $(FILES); do \
		echo "Running code coverage for $$d"; \
		$(TEST) -coverprofile=coverage.out -timeout $(TIMEOUT) $$d; \
		$(GO) tool cover -html=coverage.out; \
		rm -f coverage.out; \
	done

clean:
	@echo Cleaning Workspace...
	rm -dfR $(BIN_DIR)
	rm -dfR $(DIST_DIR)

$(PACKAGE): all
	@echo Packaging Binaries...
	@mkdir -p $(TMP_DIR)/$(APP_NAME)/bin
	@cp -R $(BIN_DIR) $(TMP_DIR)/$(APP_NAME)/
	@mkdir -p $(DIST_DIR)
	tar -cf $@ -C $(TMP_DIR) $(APP_NAME);
	@rm -r $(TMP_DIR)

dist: $(PACKAGE)

vet:
	$(GO) vet $(FILES) 

fmt:
	$(GO) fmt $(FILES)

lint:
	staticcheck ./...

# Point git at the repo-tracked hooks in .githooks/, so pre-commit (vet +
# staticcheck) and pre-push (full test suite) run locally for anyone who
# runs this once after cloning. This is enforcement on the contributor's own
# machine only, not a server-side gate - a PR can still be pushed with
# --no-verify or from a client that never ran this target.
install-hooks:
	git config core.hooksPath .githooks
	chmod +x .githooks/pre-commit .githooks/pre-push
	@echo "Git hooks installed (core.hooksPath=.githooks)."
