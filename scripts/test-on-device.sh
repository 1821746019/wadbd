#!/bin/sh
# Runs device-shell tests without installing a module or changing Android settings.
set -eu
serial=${1:?Usage: sh scripts/test-on-device.sh ADB_SERIAL [ANDROID_RELAY_BINARY]}
root=$(adb -s "$serial" shell 'mktemp -d /data/local/tmp/wadbd-test.XXXXXX' | tr -d '\r')
case "$root" in /data/local/tmp/wadbd-test.??????) ;; *) exit 1 ;; esac
trap 'adb -s "$serial" shell "rm -rf $root" >/dev/null' EXIT
adb -s "$serial" shell "mkdir -p $root/system/bin $root/tests"
adb -s "$serial" push system/bin/wadbd "$root/system/bin/wadbd"
adb -s "$serial" push service.sh "$root/service.sh"
adb -s "$serial" push tests/test-wadbd.sh "$root/tests/test-wadbd.sh"
adb -s "$serial" shell "TMPDIR=$root /system/bin/sh '$root/tests/test-wadbd.sh'"
adb -s "$serial" shell "su -c 'WADBD_MODULE_DIR=$root /system/bin/sh $root/system/bin/wadbd status'"
if [ "$#" -eq 2 ]; then
    adb -s "$serial" shell "mkdir -p $root/bin"
    adb -s "$serial" push "$2" "$root/bin/wadbd-relay"
    adb -s "$serial" shell "chmod 755 $root/bin/wadbd-relay"
    # Without an enable marker the real ARM64 daemon must exit without listening.
    adb -s "$serial" shell "su -c '$root/bin/wadbd-relay serve $root'"
    if adb -s "$serial" shell "su -c '$root/bin/wadbd-relay status $root'"; then
        printf 'FAIL: Disabled Android relay reported itself active.\n' >&2
        exit 1
    fi
    printf 'PASS: Android ARM64 relay runs and opens no listener when disabled\n'
fi
