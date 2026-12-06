NAME=bepinex-mods-installer
OUT=bin/$(NAME)
COVERAGE_REPORT=test/coverage.out
COVERAGE_REPORT_HTML=test/coverage.html

.PHONY: all
all: build-win

.PHONY: build
build:
	@CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(OUT) ./...

.PHONY: build-win
build-win:
	@GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(OUT).exe ./...

.PHONY: run
run:
	@go run -tags dev ./...

.PHONY: test
test:
	@mkdir -p test
	@go test -tags dev -cover -coverprofile=$(COVERAGE_REPORT) ./...

.PHONY: test-cicd
test-cicd:
	@mkdir -p test
	@CGO_ENABLED=1 go test -tags dev -v -race -cover -coverprofile=$(COVERAGE_REPORT) ./...

.PHONY: coverage
coverage: test
	@go tool cover -html=$(COVERAGE_REPORT) -o=$(COVERAGE_REPORT_HTML)
	@xdg-open $(COVERAGE_REPORT_HTML)

.PHONY: lint
lint:
	@golangci-lint run

.PHONY: clean
clean:
	@rm -r bin

.PHONY: gitclean
gitclean:
	@git clean -xdf
