---
title: "Steampipe Table: internetdata_ip - Query IP Addresses using SQL"
description: "Look up where an IP address is, whose network it's on, and whether it's a VPN, a proxy, a Tor node, a relay or hosting."
---

# Table: internetdata_ip - Query IP Addresses using SQL

InternetData answers where an IPv4 or IPv6 address is, the autonomous system and company behind it, its abuse contact, and whether it's a VPN, a proxy, a Tor node, a relay or a hosting address.

## Table Usage Guide

The `internetdata_ip` table answers one row for each address you ask about. Join it to a table of addresses, such as your access logs or your cloud's public IPs, to see who is behind each one.

**Important Notes**

- You must specify the `ip` in the `where` or `join` clause to query this table.
- Each address is one lookup. An address asked about again soon after is answered from memory.
- A column is `null` where your key's plan leaves the field out.

## Examples

### Look up an address
Find where an address is and whose network it's on.

```sql+postgres
select
  ip,
  hostname,
  country_name,
  asn,
  asn_name
from
  internetdata_ip
where
  ip = '8.8.8.8';
```

```sql+sqlite
select
  ip,
  hostname,
  country_name,
  asn,
  asn_name
from
  internetdata_ip
where
  ip = '8.8.8.8';
```

### Find the Tor nodes and relays in a list of addresses
Pick out the addresses that hide who is behind them.

```sql+postgres
select
  ip,
  is_tor,
  is_relay,
  country
from
  internetdata_ip
where
  ip in ('185.220.101.1', '8.8.8.8', '1.1.1.1')
  and (is_tor or is_relay);
```

```sql+sqlite
select
  ip,
  is_tor,
  is_relay,
  country
from
  internetdata_ip
where
  ip in ('185.220.101.1', '8.8.8.8', '1.1.1.1')
  and (is_tor = 1 or is_relay = 1);
```

### Name the VPN behind an address
See which provider an address belongs to, and when it was last seen there. This needs a key whose plan answers VPNs.

```sql+postgres
select
  ip,
  is_vpn,
  vpn ->> 'provider_name' as vpn_provider,
  vpn ->> 'last_seen' as last_seen
from
  internetdata_ip
where
  ip = '146.70.116.98';
```

```sql+sqlite
select
  ip,
  is_vpn,
  json_extract(vpn, '$.provider_name') as vpn_provider,
  json_extract(vpn, '$.last_seen') as last_seen
from
  internetdata_ip
where
  ip = '146.70.116.98';
```

### Count addresses by country
Group a list of addresses by where they are.

```sql+postgres
select
  country_name,
  count(*) as addresses
from
  internetdata_ip
where
  ip in ('8.8.8.8', '1.1.1.1', '185.220.101.1', '2001:4860:4860::8888')
group by
  country_name
order by
  addresses desc;
```

```sql+sqlite
select
  country_name,
  count(*) as addresses
from
  internetdata_ip
where
  ip in ('8.8.8.8', '1.1.1.1', '185.220.101.1', '2001:4860:4860::8888')
group by
  country_name
order by
  addresses desc;
```

### Look up every address in another query
Join the table to addresses from anywhere, such as a log table or a list.

```sql+postgres
with visitors(ip) as (
  values
    ('8.8.8.8'::inet),
    ('185.220.101.1'::inet)
)
select
  v.ip,
  i.country,
  i.asn_name,
  i.is_tor
from
  visitors as v
  join internetdata_ip as i on i.ip = v.ip;
```

```sql+sqlite
with visitors(ip) as (
  values
    ('8.8.8.8'),
    ('185.220.101.1')
)
select
  v.ip,
  i.country,
  i.asn_name,
  i.is_tor
from
  visitors as v
  join internetdata_ip as i on i.ip = v.ip;
```
