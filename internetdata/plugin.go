// Package internetdata is the Steampipe plugin for InternetData's lookup API: an IP address, an autonomous system
// or a domain as a row.
package internetdata

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

// version is the release, as CHANGELOG.md's newest section names it.
const version = "0.0.1"

// Plugin is the plugin's definition, which Steampipe calls once as it starts.
func Plugin(_ context.Context) *plugin.Plugin {
	return &plugin.Plugin{
		Name:             "steampipe-plugin-internetdata",
		DefaultTransform: transform.FromGo(),
		ConnectionConfigSchema: &plugin.ConnectionConfigSchema{
			NewInstance: func() any { return &connectionConfig{} },
		},
		TableMap: map[string]*plugin.Table{
			"internetdata_asn":    tableASN(),
			"internetdata_domain": tableDomain(),
			"internetdata_ip":     tableIP(),
		},
	}
}
