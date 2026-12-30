# Changelog

What each release changed for you, newest first. Each line is a commit's summary, linked to its full description and diff.

## 0.0.6 - 2026-12-30

### Fixes

- Take OpenTelemetry 1.48.0, which keeps the credentials in a malformed exporter header out of the log ([`cad0532`](https://github.com/internetdata/steampipe-plugin-internetdata/commit/cad0532f2e51bf15b1fe9dc798d51bf1828bf289))
- Take the Go SDK 3.10.0, which sends your API key to no other host on a redirect ([`cad0532`](https://github.com/internetdata/steampipe-plugin-internetdata/commit/cad0532f2e51bf15b1fe9dc798d51bf1828bf289))

## 0.0.5 - 2026-12-27

### Fixes

- Take the Go SDK 3.7.1, which keeps a base URL's login out of a failed query's error ([`828ad97`](https://github.com/internetdata/steampipe-plugin-internetdata/commit/828ad97f1550a7289cbad605f6c2e413a2c5ee1e))

## 0.0.4 - 2026-12-24

### Fixes

- Take the Go SDK 3.6.0, which waits out a rate limit whose `Retry-After` is 0 or already past ([`35fda3b`](https://github.com/internetdata/steampipe-plugin-internetdata/commit/35fda3b870cb558ceb1b153b206f18df3774fc4a))

## 0.0.3 - 2026-12-23

### Fixes

- Take `golang.org/x/net` 0.64.0, which fixes seven known vulnerabilities in code the plugin calls ([`5c23fee`](https://github.com/internetdata/steampipe-plugin-internetdata/commit/5c23fee7be1a87944aef7602fcb526ca6439a2eb))

## 0.0.2 - 2026-12-23

### Fixes

- Take klauspost/compress 1.20.2, where a crafted zstd stream can't crash the plugin (GHSA-fpmh-frq8-7rj8), and InternetData's Go SDK 3.5.2 ([`d70b804`](https://github.com/internetdata/steampipe-plugin-internetdata/commit/d70b8041a52fa27056c9977b54490f3fdcff24aa))

## 0.0.1 - 2026-12-23

### Features

- Three tables: `internetdata_ip` looks up an IP address, `internetdata_asn` an autonomous system and `internetdata_domain` a domain ([`9dbbc1b`](https://github.com/internetdata/steampipe-plugin-internetdata/commit/9dbbc1b572bf4b70baafa4dabe081e739df372c4))
