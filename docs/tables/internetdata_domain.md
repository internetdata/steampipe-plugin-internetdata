---
title: "Steampipe Table: internetdata_domain - Query Domains using SQL"
description: "Look up whether a domain is registered, its DNS records, the company behind it, and whether it's a disposable email domain."
---

# Table: internetdata_domain - Query Domains using SQL

InternetData answers whether a domain is registered, which DNS records it has, the company behind it, where it's hosted, and whether it gives out disposable email addresses.

## Table Usage Guide

The `internetdata_domain` table answers one row for each domain you ask about. Join it to a list of sign-up emails or customers to check their domains.

**Important Notes**

- You must specify the `domain` in the `where` or `join` clause to query this table.
- A domain that isn't written like one, such as `gmail..com`, answers no row.
- A column is `null` where your key's plan leaves the field out.

## Examples

### Look up a domain
See whether a domain is registered and which records it has.

```sql+postgres
select
  domain,
  is_registered,
  has_a,
  has_mx,
  has_ns
from
  internetdata_domain
where
  domain = 'github.com';
```

```sql+sqlite
select
  domain,
  is_registered,
  has_a,
  has_mx,
  has_ns
from
  internetdata_domain
where
  domain = 'github.com';
```

### Find domains that can't take email
Pick out the domains in a list with no mail server.

```sql+postgres
select
  domain,
  is_registered
from
  internetdata_domain
where
  domain in ('github.com', 'githubusercontent.com', 'cloudfront.net')
  and not has_mx;
```

```sql+sqlite
select
  domain,
  is_registered
from
  internetdata_domain
where
  domain in ('github.com', 'githubusercontent.com', 'cloudfront.net')
  and has_mx = 0;
```

### Check for disposable email domains
See whether a domain gives out throwaway addresses. This needs a key whose plan answers disposable domains.

```sql+postgres
select
  domain,
  is_disposable,
  disposable -> 'providers' as providers
from
  internetdata_domain
where
  domain in ('mailinator.com', 'github.com');
```

```sql+sqlite
select
  domain,
  is_disposable,
  json_extract(disposable, '$.providers') as providers
from
  internetdata_domain
where
  domain in ('mailinator.com', 'github.com');
```

### Read a domain's mail servers
Get one row for each MX record. This needs a key whose plan answers DNS records.

```sql+postgres
select
  domain,
  mx ->> 'host' as mail_server
from
  internetdata_domain,
  jsonb_array_elements(dns -> 'mx') as mx
where
  domain = 'github.com';
```

```sql+sqlite
select
  domain,
  json_extract(mx.value, '$.host') as mail_server
from
  internetdata_domain,
  json_each(dns, '$.mx') as mx
where
  domain = 'github.com';
```
