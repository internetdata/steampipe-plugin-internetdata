// Package internetdata is the Steampipe plugin for InternetData's lookup API: an IP address, an autonomous system
// or a domain as a row.
package internetdata

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
	"github.com/turbot/steampipe-plugin-sdk/v6/rate_limiter"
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
		// Steampipe looks up every value of an IN list at once, and without a key the API answers an address 600
		// times a minute. A connection's config can raise this one by its name.
		RateLimiters: []*rate_limiter.Definition{{
			Name:           "internetdata_lookups",
			FillRate:       9,
			BucketSize:     10,
			MaxConcurrency: 10,
			Scope:          []string{"connection"},
		}},
		TableMap: map[string]*plugin.Table{
			"internetdata_asn":    tableASN(),
			"internetdata_domain": tableDomain(),
			"internetdata_ip":     tableIP(),
		},
	}
}
