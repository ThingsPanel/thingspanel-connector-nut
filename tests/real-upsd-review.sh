#!/usr/bin/env bash
set -euo pipefail
# Isolated fake UPSes only; never use production config, drivers, or commands.
root="$(mktemp -d)"
a= b= server=
cleanup() {
  for pid in "${a:-}" "${b:-}" "${server:-}"; do
    if [[ -n "$pid" ]]; then kill -CONT "$pid" 2>/dev/null || true; kill "$pid" 2>/dev/null || true; fi
  done
  wait || true
  cat "$root"/*.log 2>/dev/null || true
  rm -rf "$root"
}
trap cleanup EXIT
mkdir "$root/conf" "$root/state"
export NUT_CONFPATH="$root/conf" NUT_STATEPATH="$root/state" NUT_ALTPIDPATH="$root/state"
export NUT_REVIEW_PORT=23493 DEVICE_ALLOWED_CIDRS=127.0.0.1/32
printf 'LISTEN 127.0.0.1 %s\nMAXAGE 5\nMAXCONN 64\n' "$NUT_REVIEW_PORT" >"$root/conf/upsd.conf"
touch "$root/conf/upsd.users"
cat > "$root/conf/ups.conf" <<EOT
[a]
 driver = dummy-ups
 port = $root/conf/a.dev
 mode = dummy-once
[b]
 driver = dummy-ups
 port = $root/conf/b.dev
 mode = dummy-once
EOT
printf 'ups.status: OB LB\nbattery.charge: 42\n' >"$root/conf/a.dev"
printf 'ups.status: OL CHRG\nbattery.charge: 0\n' >"$root/conf/b.dev"
driver="$(dpkg -L nut-server | grep '/dummy-ups$' | head -1 || true)"
if [[ ! -x "$driver" ]]; then driver="$(find /lib/nut /usr/lib/nut -name dummy-ups -type f 2>/dev/null | head -1 || true)"; fi
[[ -x "$driver" ]]
"$driver" -F -a a -u "$(id -un)" >"$root/a.log" 2>&1 & a=$!
"$driver" -F -a b -u "$(id -un)" >"$root/b.log" 2>&1 & b=$!
upsd_bin="$(dpkg -L nut-server | grep '/lib/nut/upsd "$(id -un)" >"$root/upsd.log" 2>&1 & server=$!
sleep 1
if ! kill -0 "$server" 2>/dev/null; then
  cat "$root/upsd.log"; wait "$server"; exit 1
fi
NUT_REVIEW_A=ready go test -race -v -count=1 -run '^TestRealUPSD$' .
kill -STOP "$a"
NUT_REVIEW_A=stale go test -race -v -count=1 -run '^TestRealUPSD$' .
kill -CONT "$a"
NUT_REVIEW_A=ready go test -race -v -count=1 -run '^TestRealUPSD$' .
kill "$a"; wait "$a" || true; a=
NUT_REVIEW_A=disconnected go test -race -v -count=1 -run '^TestRealUPSD$' .
"$driver" -F -a a -u "$(id -un)" >>"$root/a.log" 2>&1 & a=$!
NUT_REVIEW_A=ready go test -race -v -count=1 -run '^TestRealUPSD$' .
 | head -1)"
[[ -x "$upsd_bin" ]]
"$upsd_bin" -D -F -u "$(id -un)" >"$root/upsd.log" 2>&1 & server=$!
sleep 1
if ! kill -0 "$server" 2>/dev/null; then
  cat "$root/upsd.log"; wait "$server"; exit 1
fi
NUT_REVIEW_A=ready go test -race -v -count=1 -run '^TestRealUPSD$' .
kill -STOP "$a"
NUT_REVIEW_A=stale go test -race -v -count=1 -run '^TestRealUPSD$' .
kill -CONT "$a"
NUT_REVIEW_A=ready go test -race -v -count=1 -run '^TestRealUPSD$' .
kill "$a"; wait "$a" || true; a=
NUT_REVIEW_A=disconnected go test -race -v -count=1 -run '^TestRealUPSD$' .
"$driver" -F -a a -u "$(id -un)" >>"$root/a.log" 2>&1 & a=$!
NUT_REVIEW_A=ready go test -race -v -count=1 -run '^TestRealUPSD$' .
