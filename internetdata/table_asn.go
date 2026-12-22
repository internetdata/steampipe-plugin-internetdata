package internetdata

import (
	"context"
	"fmt"
	"math"

	sdk "github.com/internetdata/sdk-go/v3"
	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

func tableASN() *plugin.Table {
	return &plugin.Table{
		Name:        "internetdata_asn",
		Description: "An autonomous system: who runs it, where it's registered, the prefixes it announces and the networks it connects to.",
		List: &plugin.ListConfig{
			Hydrate:    listASN,
			KeyColumns: plugin.SingleColumn("asn"),
		},
		Columns: []*plugin.Column{
			{Name: "asn", Type: proto.ColumnType_INT, Description: "The autonomous system's number, such as 13335.", Transform: transform.FromQual("asn")},

			text("name", "Name", "The autonomous system's name."),
			text("domain", "Domain", "The domain of the organization that runs it."),
			text("country", "Country", "The country it's registered in, as its ISO 3166-1 alpha-2 code."),
			text("registry", "Registry", "The regional registry that allocated it."),
			text("allocated", "Allocated", "The date it was allocated."),
			text("type", "Type", "Its type, such as isp, hosting or business."),
			// 0 is the API's for a network it has no rank for.
			{Name: "rank", Type: proto.ColumnType_INT, Description: "Its rank among all autonomous systems, where 1 is the largest.", Transform: transform.FromField("Rank").NullIfZero()},
			flag("tier1", "Tier1", "True if it's a tier 1 network."),
			integer("num_ips", "NumIps", "How many IPv4 addresses it announces."),
			integer("num_prefixes4", "NumPrefixes4", "How many IPv4 prefixes it announces."),
			integer("num_prefixes6", "NumPrefixes6", "How many IPv6 prefixes it announces."),
			integer("num_peers", "NumPeers", "How many peers it has."),
			integer("num_upstreams", "NumUpstreams", "How many upstream networks it has."),
			integer("num_downstreams", "NumDownstreams", "How many downstream networks it has."),
			integer("rpki_valid", "RpkiValid", "How many of its prefixes are valid by RPKI."),
			integer("rpki_invalid", "RpkiInvalid", "How many of its prefixes are invalid by RPKI."),
			integer("rpki_not_found", "RpkiNotFound", "How many of its prefixes RPKI doesn't cover."),

			object("prefixes", "Prefixes", "The prefixes it announces."),
			object("peers", "Peers", "The numbers of its peers."),
			object("upstreams", "Upstreams", "The numbers of its upstream networks."),
			object("downstreams", "Downstreams", "The numbers of its downstream networks."),
			object("reverse_asn", "ReverseAsn", "The registered domains it hosts: how many, and the 10 most popular."),
			object("whois", "Whois", "Its WHOIS record."),

			{Name: "title", Type: proto.ColumnType_STRING, Description: "The title of the row: the number and name.", Transform: transform.FromValue().Transform(asnTitle)},
		},
	}
}

func listASN(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (any, error) {
	if isNull(d, "asn") {
		return nil, nil
	}
	asn := d.EqualsQuals["asn"].GetInt64Value()
	if asn < 0 || asn > math.MaxUint32 {
		return nil, fmt.Errorf("asn must be between 0 and %d, not %d", uint32(math.MaxUint32), asn)
	}
	c, err := client(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("internetdata_asn.listASN", "client_error", err)
		return nil, err
	}
	answer, err := c.LookupASN(ctx, uint32(asn))
	if err != nil {
		plugin.Logger(ctx).Error("internetdata_asn.listASN", "asn", asn, "api_error", err)
		return nil, err
	}
	d.StreamListItem(ctx, answer)
	return nil, nil
}

func asnTitle(_ context.Context, d *transform.TransformData) (any, error) {
	answer, ok := d.Value.(*sdk.AsnLookupResponse)
	if !ok || answer == nil {
		return nil, nil
	}
	if answer.Name == "" {
		return fmt.Sprintf("AS%d", answer.Asn), nil
	}
	return fmt.Sprintf("AS%d %s", answer.Asn, answer.Name), nil
}
