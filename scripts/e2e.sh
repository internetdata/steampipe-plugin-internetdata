#!/bin/bash

# Runs every Postgres example of docs/ against the real API: Steampipe from its own release in a Debian container,
# this repo's plugin in it as a local one. Build the plugin first:
#
#   CGO_ENABLED=0 go build -trimpath -o steampipe-plugin-internetdata.plugin .
#   docker run --rm -v "$PWD:/w" -w /w -e INTERNETDATA_API_KEY debian:bookworm-slim bash scripts/e2e.sh
#
# With no key it asks for the basics. An example that errors fails the run. So does one that answers no row, unless
# it reads a field only a paid key answers and there is no key.

set -euo pipefail

STEAMPIPE_VERSION=2.6.0

if [ "$(id -u)" = 0 ] ; then
    apt-get update -qq > /dev/null
    apt-get install -y -qq curl ca-certificates jq > /dev/null 2>&1
    curl -sSfLo /tmp/steampipe.deb \
        "https://github.com/turbot/steampipe/releases/download/v${STEAMPIPE_VERSION}/steampipe_linux_$(dpkg --print-architecture).deb"
    apt-get install -y -qq /tmp/steampipe.deb > /dev/null 2>&1
    # Steampipe refuses to run as root.
    useradd -m steampipe
    exec setpriv --reuid steampipe --regid steampipe --init-groups env HOME=/home/steampipe bash "$0"
fi

home="${HOME}/.steampipe"
mkdir -p "${home}/plugins/local/internetdata" "${home}/config"
install -m 755 steampipe-plugin-internetdata.plugin "${home}/plugins/local/internetdata/internetdata.plugin"
sed 's|plugin = "internetdata/internetdata"|plugin = "local/internetdata"|' config/internetdata.spc \
    > "${home}/config/internetdata.spc"
export STEAMPIPE_UPDATE_CHECK=false
steampipe service start > /tmp/start.log 2>&1 || { cat /tmp/start.log; exit 1; }

queries="$(mktemp -d)"
for doc in docs/index.md docs/tables/*.md ; do
    awk -v out="${queries}/$(basename "$doc" .md)" '
        /^### / { needs = 0 }
        /This needs a key/ { needs = 1 }
        /^```sql(\+postgres)?$/ { n++; file = out "-" n (needs ? ".paid" : ".any") ".sql"; on = 1; next }
        /^```$/ { on = 0 }
        on { print > file }' "$doc"
done

failed=0
for query in "$queries"/*.sql ; do
    name="$(basename "$query" .sql)"
    if ! steampipe query --output json "$(cat "$query")" > /tmp/rows.json 2> /tmp/error.txt ; then
        echo "FAIL ${name}: $(head -c 300 /tmp/error.txt)"
        failed=1
        continue
    fi
    rows="$(jq '.rows | length' /tmp/rows.json)"
    if [ "$rows" = 0 ] && { [ "${name##*.}" = any ] || [ -n "${INTERNETDATA_API_KEY:-}" ]; } ; then
        echo "FAIL ${name}: no row"
        failed=1
        continue
    fi
    echo "ok   ${name}: ${rows} row(s) $(jq -c '.rows[0]' /tmp/rows.json | cut -c1-200)"
done
# Two ways to write one address, and a join's NULL: the row of one must never be the other's, nor missing.
for case in "1 ip = '8.8.8.8'" "1 ip = '::ffff:8.8.8.8'" "1 ip = '8.8.8.8'" \
    "2 ip in (select a from (values ('8.8.8.8'::inet), (null), ('1.1.1.1'::inet)) as l(a))" ; do
    want="${case%% *}"
    rows="$(steampipe query --output json "select ip from internetdata_ip where ${case#* }" | jq '.rows | length')" || rows=error
    [ "$rows" = "$want" ] && echo "ok   ${case#* }: ${rows} row(s)" && continue
    echo "FAIL ${case#* }: ${rows} row(s), want ${want}"
    failed=1
done
steampipe service stop --force > /dev/null 2>&1 || true
exit "$failed"
