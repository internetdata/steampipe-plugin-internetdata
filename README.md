# [<img src="https://s3.internetdata.io/internetdata-public/brand/mark.svg" alt="InternetData" height="28"/>](https://internetdata.io/?utm_source=readme&utm_medium=referral&utm_campaign=steampipe-plugin) InternetData Steampipe Plugin

[![license](https://img.shields.io/github/license/internetdata/steampipe-plugin-internetdata)](LICENSE)

The official [InternetData](https://internetdata.io/?utm_source=readme&utm_medium=referral&utm_campaign=steampipe-plugin) plugin for [Steampipe](https://steampipe.io). It answers SQL queries about an IP address, an AS or a domain: where an address is, whose network it's on, and whether it's a VPN, a proxy, a Tor node or hosting.

## Getting Started

Until the [Steampipe Hub](https://hub.steampipe.io) lists the plugin, build it from this repository, with [Go](https://go.dev) 1.26 and Steampipe installed:

```bash
git clone https://github.com/internetdata/steampipe-plugin-internetdata
cd steampipe-plugin-internetdata
make install
mkdir -p ~/.steampipe/config
cp -n config/internetdata.spc ~/.steampipe/config/
```

Once it's listed, Steampipe installs it by its name:

```bash
steampipe plugin install internetdata/internetdata
```

Then run a query. It works without an API key:

```sql
select
  ip,
  country_name,
  asn_name,
  is_tor
from
  internetdata_ip
where
  ip in ('8.8.8.8', '185.220.101.1');
```

```
+---------------+---------------+-------------------------------+--------+
| ip            | country_name  | asn_name                      | is_tor |
+---------------+---------------+-------------------------------+--------+
| 8.8.8.8       | United States | Google LLC                    | false  |
| 185.220.101.1 | Germany       | Stiftung Erneuerbare Freiheit | true   |
+---------------+---------------+-------------------------------+--------+
```

A free key, with no card, answers the basics too, on your organization's own quota. A paid plan, at the volume you need, adds VPNs, hosting, the city and the kind of network, and one that includes them fills the rest, such as the proxies, mobile carriers and the company. The [pricing page](https://internetdata.io/pricing?utm_source=readme&utm_medium=referral&utm_campaign=steampipe-plugin) says which plan answers what. Create a key in the [console](https://app.internetdata.io/api/keys?utm_source=readme&utm_medium=referral&utm_campaign=steampipe-plugin) and set it in `~/.steampipe/config/internetdata.spc`, or in the `INTERNETDATA_API_KEY` environment variable:

```hcl
connection "internetdata" {
  plugin  = "internetdata/internetdata"
  api_key = "YOUR_API_KEY"
}
```

## Tables

| Table | Answers |
|---|---|
| [`internetdata_ip`](docs/tables/internetdata_ip.md) | An address: its location, network, company and abuse contact, and whether it's a VPN, a proxy, a Tor node, a relay or hosting |
| [`internetdata_asn`](docs/tables/internetdata_asn.md) | An AS by its number: its name, country and registry, the prefixes it announces and the networks it connects to |
| [`internetdata_domain`](docs/tables/internetdata_domain.md) | A domain: whether it's registered, its DNS records, the company behind it, and whether it's a disposable email domain |

Each table needs its key in the query: an `ip`, an `asn` or a `domain`. Join one to a table of addresses, such as your access logs, to look up each of them. A column is `null` where your key's plan leaves it out.

## Development

With [Go](https://go.dev) 1.26 and Steampipe installed, `make install` builds the plugin into your Steampipe folder and `make test` runs its tests. `scripts/e2e.sh` runs every example in `docs/` against the real API, in Docker:

```bash
CGO_ENABLED=0 go build -trimpath -o steampipe-plugin-internetdata.plugin .
docker run --rm -v "$PWD:/w" -w /w -e INTERNETDATA_API_KEY debian:bookworm-slim bash scripts/e2e.sh
```

## Other Integrations

There are official InternetData client libraries available for many languages including PHP, Python, Go, Java, and Ruby. See our GitHub at https://github.com/internetdata for more.

## About InternetData

Geolocation, anonymity, ownership, network, service and domain data for any IP address, AS or domain, by API or as databases you download.

[<picture><source media="(prefers-color-scheme: dark)" srcset="https://s3.internetdata.io/internetdata-public/brand/logo-dark.svg"><img src="https://s3.internetdata.io/internetdata-public/brand/logo.svg" alt="InternetData" height="40"/></picture>](https://internetdata.io/?utm_source=readme&utm_medium=referral&utm_campaign=steampipe-plugin)

## License

This project is licensed under the [Apache License 2.0](LICENSE).
