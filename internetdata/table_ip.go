package internetdata

import (
	"context"
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

func tableIP() *plugin.Table {
	return &plugin.Table{
		Name:        "internetdata_ip",
		Description: "Where an IP address is, whose network it's on, and whether it's a VPN, a proxy, a Tor node, a relay or hosting.",
		// Steampipe's query cache reads ::ffff:8.8.8.8 and 8.8.8.8 as one address, so the row of one, which Postgres
		// then drops, would answer for the other. The SDK keeps answers by address, so none is asked for twice.
		Cache: &plugin.TableCacheOptions{Enabled: false},
		List: &plugin.ListConfig{
			Hydrate:    listIP,
			KeyColumns: plugin.SingleColumn("ip"),
		},
		Columns: []*plugin.Column{
			// From the query, so an IPv6 address written another way still matches its row.
			{Name: "ip", Type: proto.ColumnType_IPADDR, Description: "The IP address to look up, IPv4 or IPv6.", Transform: transform.FromQual("ip").Transform(queriedAddress)},

			text("hostname", "Hostname", "The address's hostname, from reverse DNS."),
			text("country", "Location.Country", "The country the address is in, as its ISO 3166-1 alpha-2 code."),
			text("country_name", "Location.CountryName", "The country's name."),
			text("continent", "Location.Continent", "The continent's two-letter code."),
			text("region", "Location.Region", "The region or state the address is in."),
			text("region_code", "Location.RegionCode", "The region's ISO 3166-2 code."),
			text("city", "Location.City", "The city the address is in."),
			text("postal_code", "Location.PostalCode", "The postal code of the address's location."),
			coordinate("latitude", "Location.Latitude", "The latitude of the address's location."),
			coordinate("longitude", "Location.Longitude", "The longitude of the address's location."),
			coordinate("accuracy_radius", "Location.AccuracyRadius", "How far the address may be from its coordinates, in kilometers."),
			text("timezone", "Location.Timezone", "The IANA time zone of the address's location."),

			{Name: "asn", Type: proto.ColumnType_INT, Description: "The number of the autonomous system announcing the address.", Transform: transform.FromField("Asn.Asn").NullIfZero()},
			text("asn_name", "Asn.Name", "The autonomous system's name."),
			text("asn_domain", "Asn.Domain", "The autonomous system's domain."),
			text("asn_prefix", "Asn.Prefix", "The announced prefix that holds the address."),
			text("asn_type", "Asn.Type", "The autonomous system's type, such as isp, hosting or business."),
			text("company_name", "Company.Name", "The company the address belongs to."),
			text("company_domain", "Company.Domain", "The company's domain."),
			text("company_type", "Company.Type", "The company's type, such as isp, hosting or business."),
			text("abuse_email", "Abuse.Email", "Where to report abuse from the address."),

			flag("is_anycast", "IsAnycast", "True if the address is announced from many places at once."),
			flag("is_bittorrent", "IsBittorrent", "True if the address was seen on BitTorrent."),
			flag("is_bogon", "IsBogon", "True if the address is private or reserved, so it's never routed on the internet."),
			flag("is_bot", "IsBot", "True if the address belongs to a known bot or crawler."),
			flag("is_carrier", "IsCarrier", "True if the address is on a mobile carrier's network."),
			flag("is_cdn", "IsCdn", "True if the address belongs to a content delivery network."),
			flag("is_dcproxy", "IsDcproxy", "True if the address is a datacenter proxy."),
			flag("is_dns_resolver", "IsDNSResolver", "True if the address answers as a DNS resolver."),
			flag("is_hosting", "IsHosting", "True if the address belongs to a hosting or cloud provider."),
			flag("is_ispproxy", "IsIspproxy", "True if the address is an ISP proxy."),
			flag("is_mobproxy", "IsMobproxy", "True if the address is a mobile proxy."),
			flag("is_place", "IsPlace", "True if the address serves a known place, such as an airport or a hotel."),
			flag("is_pubproxy", "IsPubproxy", "True if the address is an open proxy anyone can use."),
			flag("is_relay", "IsRelay", "True if the address is a privacy relay, such as iCloud Private Relay."),
			flag("is_resproxy", "IsResproxy", "True if the address is a residential proxy."),
			flag("is_satellite", "IsSatellite", "True if the address is on a satellite network."),
			flag("is_smtp", "IsSMTP", "True if the address runs a mail server."),
			flag("is_ssh", "IsSSH", "True if the address runs an SSH server."),
			flag("is_tor", "IsTor", "True if the address is a Tor node."),
			flag("is_vpn", "IsVpn", "True if the address is a VPN server."),
			flag("is_web", "IsWeb", "True if the address runs a web server."),

			object("abuse", "Abuse", "The abuse contact in full."),
			object("bittorrent", "Bittorrent", "What the address was seen sharing on BitTorrent."),
			object("bot", "Bot", "Which bot or crawler the address belongs to."),
			object("carrier", "Carrier", "The mobile carrier."),
			object("cdn", "Cdn", "The content delivery network, and when the address was last seen in it."),
			object("dcproxy", "Dcproxy", "The datacenter proxy's details."),
			object("dns_resolver", "DNSResolver", "The DNS resolver's details."),
			object("hosting", "Hosting", "The hosting provider, and when the address was last seen in it."),
			object("ispproxy", "Ispproxy", "The ISP proxy's details."),
			object("mobproxy", "Mobproxy", "The mobile proxy's details."),
			object("place", "Place", "The place the address serves: its name, category, city and country."),
			object("pubproxy", "Pubproxy", "The open proxy's details."),
			object("relay", "Relay", "The privacy relay's provider, and when the address was last seen in it."),
			object("resproxy", "Resproxy", "The residential proxy's details."),
			object("reverse_ip", "ReverseIP", "The registered domains on the address: how many, and the 10 most popular."),
			object("rwhois", "Rwhois", "The address's RWHOIS record."),
			object("satellite", "Satellite", "The satellite network."),
			object("smtp", "SMTP", "The mail server's details."),
			object("ssh", "SSH", "The SSH server's details."),
			object("tor", "Tor", "When the address was last seen as a Tor node."),
			object("vpn", "Vpn", "The VPN's provider, how confident the answer is, and when the address was last seen in it."),
			object("web", "Web", "The web servers the address runs."),
			object("whois", "Whois", "The address's WHOIS record."),

			{Name: "title", Type: proto.ColumnType_STRING, Description: "The title of the row: the IP address.", Transform: transform.FromField("IP")},
		},
	}
}

func listIP(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (any, error) {
	if isNull(d, "ip") {
		return nil, nil
	}
	// The CIDR form holds the mask, so a range is refused before it costs a lookup.
	inet := d.EqualsQuals["ip"].GetInetValue()
	asked := inet.GetCidr()
	if asked == "" {
		asked = inet.GetAddr()
	}
	ip, err := oneAddress(asked)
	if err != nil {
		return nil, err
	}
	c, err := client(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("internetdata_ip.listIP", "client_error", err)
		return nil, err
	}
	answer, err := c.Lookup(ctx, ip)
	if err != nil {
		plugin.Logger(ctx).Error("internetdata_ip.listIP", "ip", ip, "api_error", err)
		return nil, err
	}
	d.StreamListItem(ctx, answer)
	return nil, nil
}

func queriedAddress(_ context.Context, d *transform.TransformData) (any, error) {
	inet, ok := d.Value.(string)
	if !ok {
		return nil, nil
	}
	return oneAddress(inet)
}

// oneAddress reads the address in what Steampipe passes for a Postgres inet, which writes 8.8.8.8 as 8.8.8.8/32, and
// ::ffff:8.8.8.8 as 8.8.8.8/128. A range is refused: the row would answer for its first address alone.
func oneAddress(inet string) (string, error) {
	text, mask, masked := strings.Cut(inet, "/")
	addr, err := netip.ParseAddr(text)
	if err != nil {
		return "", fmt.Errorf("ip must be an IPv4 or IPv6 address, not %q", inet)
	}
	if addr.Is4() && mask == "128" {
		return "::ffff:" + addr.String(), nil
	}
	if masked && mask != strconv.Itoa(addr.BitLen()) {
		return "", fmt.Errorf("ip must be one address, not the range %s", inet)
	}
	return addr.String(), nil
}
