#!/bin/sh
# Runs the actual CLI in a subprocess; only Android's command boundary is fake.
set -eu
repo=$(cd "$(dirname "$0")/.." && pwd)
export WADBD_TEST_SOURCE="$repo/system/bin/wadbd"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export WADBD_MODULE_DIR="$work/module"
export WADBD_TEST_LOG="$work/log"
mkdir "$WADBD_MODULE_DIR"

run_wadbd() {
    sh -c '
        id() { printf "0\n"; }
        getprop() {
            case "$1" in
                ro.build.version.sdk) printf "%s\n" "${TEST_SDK:-33}" ;;
                ro.adb.secure) printf "%s\n" "${TEST_SECURE:-1}" ;;
                sys.boot_completed) printf "%s\n" "${TEST_BOOT_COMPLETE:-1}" ;;
                persist.adb.tls_server.enable) printf "%s\n" "${TEST_TLS_ENABLE:-1}" ;;
                service.adb.tls.port) printf "%s\n" "${TEST_TLS_PORT-37099}" ;;
                service.adb.tcp.port) printf "%s\n" "${TEST_LEGACY_PORT:--1}" ;;
            esac
        }
        settings() {
            case "$*" in
                "get global adb_wifi_enabled")
                    if [ "${TEST_ACCEPT_REQUEST:-0}" = 1 ] && grep -qx "put global adb_wifi_enabled 1" "$WADBD_TEST_LOG"; then
                        printf "1\n"
                    else
                        printf "%s\n" "${TEST_WIFI_ENABLED:-0}"
                    fi
                    ;;
                "put global adb_wifi_enabled "*) printf "%s\n" "$*" >> "$WADBD_TEST_LOG" ;;
                *) return 99 ;;
            esac
        }
        cmd() {
            [ "$*" = "wifi status" ] || return 99
            printf "%s\n" "${TEST_WIFI_STATUS:-Wifi is connected to a trusted network}"
        }
        sleep() { :; }
        setprop() { printf "setprop %s\n" "$*" >> "$WADBD_TEST_LOG"; }
        stop() { printf "stop %s\n" "$*" >> "$WADBD_TEST_LOG"; }
        start() { printf "start %s\n" "$*" >> "$WADBD_TEST_LOG"; }
        su() { :; }
        ip() { :; }
        . "$WADBD_TEST_SOURCE"
    ' "$WADBD_TEST_SOURCE" "$@"
}

assert_equal() {
    if [ "$1" != "$2" ]; then
        printf 'FAIL: %s\nExpected: %s\nActual: %s\n' "$3" "$1" "$2" >&2
        exit 1
    fi
    printf 'PASS: %s\n' "$3"
}

mkdir -p "$WADBD_MODULE_DIR/bin"
cat > "$WADBD_MODULE_DIR/bin/wadbd-relay" <<'RELAY'
#!/bin/sh
if [ "$1" = wait-boot ]; then
    [ "${TEST_BOOT_COMPLETE:-1}" = 1 ]
    exit $?
fi
[ "$1" = status ] && [ "${TEST_RELAY_READY:-0}" = 1 ] || exit 1
printf '192.168.1.8:5555\n'
RELAY
chmod +x "$WADBD_MODULE_DIR/bin/wadbd-relay"

export TEST_WIFI_ENABLED=1 TEST_RELAY_READY=1
: > "$WADBD_TEST_LOG"
output=$(run_wadbd on)
assert_equal 'TLS wireless ADB is listening on port 37099.
Fixed TLS endpoint: adb connect 192.168.1.8:5555' "$output" 'on reports native TLS plus its fixed endpoint'
assert_equal '' "$(cat "$WADBD_TEST_LOG")" 'already enabled TLS does not rewrite settings or start legacy adbd'

export TEST_LEGACY_PORT=5555
if run_wadbd on > "$work/result" 2>&1; then exit 1; fi
assert_equal '' "$(cat "$WADBD_TEST_LOG")" 'legacy 5555 conflict leaves unrelated ADB untouched'
assert_equal 'tls_port=37099
legacy_port=5555
boot=off
endpoint=' "$(run_wadbd status --machine)" 'legacy 5555 is never reported as the TLS endpoint'
unset TEST_LEGACY_PORT

export TEST_WIFI_ENABLED=0 TEST_TLS_PORT=''
if run_wadbd on > "$work/result" 2>&1; then exit 1; fi
assert_equal 'put global adb_wifi_enabled 1' "$(cat "$WADBD_TEST_LOG")" 'requests only Android wireless debugging'
assert_equal 'No TLS listener yet. Open Android Wireless debugging and approve this Wi-Fi network if prompted. No legacy fallback was enabled.' "$(cat "$work/result")" 'missing native TLS cannot open the fixed endpoint'

: > "$WADBD_TEST_LOG"
if TEST_WIFI_STATUS='Wifi is not connected' run_wadbd on > "$work/result" 2>&1; then exit 1; fi
assert_equal '' "$(cat "$WADBD_TEST_LOG")" 'disconnected Wi-Fi does not modify settings'
if TEST_SECURE=0 run_wadbd on > "$work/result" 2>&1; then exit 1; fi
assert_equal '' "$(cat "$WADBD_TEST_LOG")" 'insecure native ADB is refused'
if TEST_SDK=29 run_wadbd on > "$work/result" 2>&1; then exit 1; fi
assert_equal '' "$(cat "$WADBD_TEST_LOG")" 'pre-Android 11 never falls back to plaintext'
if run_wadbd on 5555 > "$work/result" 2>&1; then exit 1; fi
assert_equal '' "$(cat "$WADBD_TEST_LOG")" 'port is fixed; former plaintext syntax cannot enable it'

cp "$repo/service.sh" "$WADBD_MODULE_DIR/service.sh"
mkdir -p "$WADBD_MODULE_DIR/system/bin"
cp "$WADBD_TEST_SOURCE" "$WADBD_MODULE_DIR/system/bin/wadbd"
run_boot() {
    TEST_BOOT_COMPLETE=${TEST_BOOT_COMPLETE:-1} WADBD_TEST_SOURCE="$WADBD_MODULE_DIR/service.sh" run_wadbd
}
run_boot > "$work/result"
assert_equal '' "$(cat "$WADBD_TEST_LOG")" 'default installation does not enable wireless debugging'
run_wadbd enable-on-boot > /dev/null
assert_equal '' "$(cat "$WADBD_TEST_LOG")" 'saving boot policy does not change live settings'
TEST_BOOT_COMPLETE=0 run_boot > "$work/result"
assert_equal '' "$(cat "$WADBD_TEST_LOG")" 'incomplete boot exits its bounded wait without changing Android settings'
export TEST_TLS_PORT=37099
TEST_ACCEPT_REQUEST=1 run_boot > "$work/result"
assert_equal 'put global adb_wifi_enabled 1' "$(cat "$WADBD_TEST_LOG")" 'boot requests native TLS and uses the same relay as the CLI'
run_wadbd disable-on-boot > /dev/null
[ ! -f "$WADBD_MODULE_DIR/tls-on-boot" ]
run_wadbd off
[ ! -f "$WADBD_MODULE_DIR/.relay-enabled" ]
assert_equal 'put global adb_wifi_enabled 1
put global adb_wifi_enabled 0' "$(cat "$WADBD_TEST_LOG")" 'off disables fixed endpoint and native TLS, not independent transports'
