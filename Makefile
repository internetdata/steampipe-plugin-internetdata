STEAMPIPE_INSTALL_DIR ?= ~/.steampipe
BUILD_TAGS = netgo

install:
	CGO_ENABLED=0 go build -o $(STEAMPIPE_INSTALL_DIR)/plugins/hub.steampipe.io/plugins/internetdata/internetdata@latest/steampipe-plugin-internetdata.plugin -tags "${BUILD_TAGS}" *.go

test:
	go vet ./...
	go test ./...
