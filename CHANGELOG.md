# Changelog

What each release changed for you, newest first. Each line is a commit's summary, linked to its full description and diff.

## 0.0.2 - 2026-12-23

### Fixes

- Take klauspost/compress 1.20.2, where a crafted zstd stream can't crash the plugin (GHSA-fpmh-frq8-7rj8), and InternetData's Go SDK 3.5.2 ([`d70b804`](https://github.com/internetdata/steampipe-plugin-internetdata/commit/d70b8041a52fa27056c9977b54490f3fdcff24aa))

## 0.0.1 - 2026-12-23

### Features

- Three tables: `internetdata_ip` looks up an IP address, `internetdata_asn` an autonomous system and `internetdata_domain` a domain ([`9dbbc1b`](https://github.com/internetdata/steampipe-plugin-internetdata/commit/9dbbc1b572bf4b70baafa4dabe081e739df372c4))
