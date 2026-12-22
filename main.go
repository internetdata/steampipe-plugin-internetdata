package main

import (
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"

	"github.com/internetdata/steampipe-plugin-internetdata/internetdata"
)

func main() {
	plugin.Serve(&plugin.ServeOpts{PluginFunc: internetdata.Plugin})
}
