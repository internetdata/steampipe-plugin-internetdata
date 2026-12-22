package internetdata

import (
	"context"
	"errors"

	sdk "github.com/internetdata/sdk-go/v3"
	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

func tableDomain() *plugin.Table {
	return &plugin.Table{
		Name:        "internetdata_domain",
		Description: "A domain: whether it's registered, its DNS records, the company behind it, and whether it's a disposable email domain.",
		List: &plugin.ListConfig{
			Hydrate:    listDomain,
			KeyColumns: plugin.SingleColumn("domain"),
		},
		Columns: []*plugin.Column{
			// From the query: the API answers a domain in lowercase, and Postgres drops a row whose key isn't the query's.
			{Name: "domain", Type: proto.ColumnType_STRING, Description: "The domain to look up, such as github.com.", Transform: transform.FromQual("domain")},

			flag("is_registered", "IsRegistered", "True if the domain is registered."),
			flag("is_disposable", "IsDisposable", "True if the domain gives out disposable email addresses."),
			flag("has_a", "HasA", "True if the domain has an A record."),
			flag("has_aaaa", "HasAaaa", "True if the domain has an AAAA record."),
			flag("has_cname", "HasCname", "True if the domain has a CNAME record."),
			flag("has_mx", "HasMx", "True if the domain has an MX record, so it can take email."),
			flag("has_ns", "HasNs", "True if the domain has an NS record."),
			text("company_name", "Company.Name", "The company that owns the domain."),
			text("company_country", "Company.Country", "The company's country, as its ISO 3166-1 alpha-2 code."),
			text("company_type", "Company.Type", "The company's type, such as isp, hosting or business."),
			text("web_title", "Web.Title", "The title of the domain's home page."),
			text("web_description", "Web.Description", "The description of the domain's home page."),

			object("backlinks", "Backlinks", "The domains that link to it."),
			object("disposable", "Disposable", "The disposable email service's details."),
			object("dns", "DNS", "Its A, AAAA, CNAME, MX and NS records."),
			object("hosting", "Hosting", "The networks that host it."),
			object("ip_ranges", "IPRanges", "The IP ranges of the organization that owns it."),
			object("redirects", "Redirects", "Where it redirects, and what redirects to it."),
			object("reverse_ip", "ReverseIP", "The other domains on its first IPv4 address: how many, and the 10 most popular."),
			object("reverse_mx", "ReverseMx", "The domains that use it as their mail server: how many, and the 10 most popular."),
			object("reverse_ns", "ReverseNs", "The domains that use it as their nameserver: how many, and the 10 most popular."),
			object("web", "Web", "Its home page: title, description and links."),

			{Name: "title", Type: proto.ColumnType_STRING, Description: "The title of the row: the domain.", Transform: transform.FromField("Domain")},
		},
	}
}

func listDomain(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (any, error) {
	domain := d.EqualsQualString("domain")
	if domain == "" {
		return nil, nil
	}
	c, err := client(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("internetdata_domain.listDomain", "client_error", err)
		return nil, err
	}
	answer, err := c.LookupDomain(ctx, domain)
	// A domain the API can't read answers no row, so one typo in a list of sign-ups doesn't fail the rest.
	if refused := (*sdk.Error)(nil); errors.As(err, &refused) && refused.Kind == sdk.KindBadRequest {
		plugin.Logger(ctx).Warn("internetdata_domain.listDomain", "domain", domain, "refused", err)
		return nil, nil
	}
	if err != nil {
		plugin.Logger(ctx).Error("internetdata_domain.listDomain", "domain", domain, "api_error", err)
		return nil, err
	}
	d.StreamListItem(ctx, answer)
	return nil, nil
}
