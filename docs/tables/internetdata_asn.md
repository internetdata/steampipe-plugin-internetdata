---
title: "Steampipe Table: internetdata_asn - Query Autonomous Systems using SQL"
description: "Look up who runs an autonomous system, where it's registered, the prefixes it announces and the networks it connects to."
---

# Table: internetdata_asn - Query Autonomous Systems using SQL

An autonomous system is a network that announces its own IP addresses to the internet, and its number is its ASN. InternetData answers who runs one, where it's registered, the prefixes it announces and the networks it connects to.

## Table Usage Guide

The `internetdata_asn` table answers one row for each autonomous system you ask about, by its number.

**Important Notes**

- You must specify the `asn` in the `where` or `join` clause to query this table.
- A column is `null` where your key's plan leaves the field out.

## Examples

### Look up an autonomous system
See who runs a network and where it's registered.

```sql+postgres
select
  asn,
  name,
  domain,
  country,
  registry,
  allocated
from
  internetdata_asn
where
  asn = 13335;
```

```sql+sqlite
select
  asn,
  name,
  domain,
  country,
  registry,
  allocated
from
  internetdata_asn
where
  asn = 13335;
```

### Compare several networks
List a few networks by the date they were allocated.

```sql+postgres
select
  title,
  country,
  allocated
from
  internetdata_asn
where
  asn in (13335, 15169, 16509)
order by
  allocated;
```

```sql+sqlite
select
  title,
  country,
  allocated
from
  internetdata_asn
where
  asn in (13335, 15169, 16509)
order by
  allocated;
```

### List the prefixes a network announces
Get one row for each prefix, with its RPKI status. This needs a key whose plan answers prefixes.

```sql+postgres
select
  asn,
  p ->> 'prefix' as prefix,
  p ->> 'country' as country,
  p ->> 'rpki_status' as rpki_status
from
  internetdata_asn,
  jsonb_array_elements(prefixes) as p
where
  asn = 13335
limit 20;
```

```sql+sqlite
select
  asn,
  json_extract(p.value, '$.prefix') as prefix,
  json_extract(p.value, '$.country') as country,
  json_extract(p.value, '$.rpki_status') as rpki_status
from
  internetdata_asn,
  json_each(prefixes) as p
where
  asn = 13335
limit 20;
```

### Find the network behind an address
Join an address to the autonomous system that announces it.

```sql+postgres
select
  i.ip,
  a.title,
  a.registry
from
  internetdata_ip as i
  join internetdata_asn as a on a.asn = i.asn
where
  i.ip = '1.1.1.1';
```

```sql+sqlite
select
  i.ip,
  a.title,
  a.registry
from
  internetdata_ip as i
  join internetdata_asn as a on a.asn = i.asn
where
  i.ip = '1.1.1.1';
```
