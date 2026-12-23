---
organization: InternetData
category: ["security", "internet"]
icon_url: "/images/plugins/internetdata/internetdata.svg"
brand_color: "#0057FF"
display_name: "InternetData"
short_name: "internetdata"
description: "Steampipe plugin to query the location, network, company and VPN, proxy and Tor status of IP addresses, and to look up ASNs and domains, from InternetData."
og_description: "Query IP addresses, ASNs and domains with SQL! Open source CLI. No DB required."
og_image: "/images/plugins/internetdata/internetdata-social-graphic.png"
engines: ["steampipe", "sqlite", "postgres", "export"]
---

# InternetData + Steampipe

[InternetData](https://internetdata.io/?utm_source=steampipe&utm_medium=referral&utm_campaign=steampipe-plugin) answers where an IP address is, whose network it's on, and whether it's a VPN, a proxy, a Tor node or a hosting address. It also looks up autonomous systems and domains.

[Steampipe](https://steampipe.io) is an open-source zero-ETL engine to instantly query cloud APIs using SQL.

For example:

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

## Documentation

- **[Table definitions & examples →](/plugins/internetdata/internetdata/tables)**

## Get started

### Install

Download and install the latest InternetData plugin:

```bash
steampipe plugin install internetdata/internetdata
```

### Credentials

The plugin works without an API key: the API then answers the basics, which are the country, the autonomous system, the hostname, and whether the address is Tor, a relay or anycast.

A free key, with no card, answers the same basics on your organization's own quota. With a [paid plan](https://internetdata.io/pricing?utm_source=steampipe&utm_medium=referral&utm_campaign=steampipe-plugin), at the volume you need, more columns are filled, and that page says which plan fills which. A column the key's plan leaves out is `null`.

Create a key in the [console](https://app.internetdata.io/api/keys?utm_source=steampipe&utm_medium=referral&utm_campaign=steampipe-plugin) with the Lookups scope.

### Configuration

Installing the latest InternetData plugin will create a config file (`~/.steampipe/config/internetdata.spc`) with a single connection named `internetdata`:

```hcl
connection "internetdata" {
  plugin = "internetdata/internetdata"

  # An InternetData API key. Make one at https://app.internetdata.io/api/keys.
  # Optional: without one, the API answers the basics. The INTERNETDATA_API_KEY
  # environment variable sets it too, and the key here wins.
  # api_key = "mk_4f8a1c0e9b7d2a63"
}
```

- `api_key` - An InternetData API key. Optional. The `INTERNETDATA_API_KEY` environment variable sets it too.

## Rate limits

The plugin sends up to 9 lookups a second for each connection, so a long list of addresses isn't refused as a burst. To send more with your key, raise the `internetdata_lookups` limiter in `internetdata.spc`:

```hcl
plugin "internetdata/internetdata" {
  limiter "internetdata_lookups" {
    fill_rate       = 50
    bucket_size     = 50
    max_concurrency = 50
    scope           = ["connection"]
  }
}
```

## Multiple connections

One connection is enough for most people, since each lookup answers the same for any key on the same plan. To query with more than one key, add a connection for each. See [Using Aggregators](https://steampipe.io/docs/managing/connections#using-aggregators) to query several at once.
