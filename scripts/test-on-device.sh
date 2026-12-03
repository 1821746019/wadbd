#!/bin/sh
# Runs device-shell tests without installing a module or changing Android settings.
set -eu
serial=${1:?Usage: sh scripts/test-on-device.sh ADB_SERIAL}
root=$(adb -s "$serial" shell 'mktemp -d /data/local/tmp/wadbd-test.XXXXXX' | tr -d '\r')
case "$root" in /data/local/tmp/wadbd-test.??????) ;; *) exit 1 ;; esac
trap 'adb -s "$serial" shell "rm -rf $root" >/dev/null' EXIT
adb -s "$serial" shell "mkdir -p $root/system/bin $root/tests"
adb -s "$serial" push system/bin/wadbd "$root/system/bin/wadbd"
adb -s "$serial" push service.sh "$root/service.sh"
adb -s "$serial" push tests/test-wadbd.sh "$root/tests/test-wadbd.sh"
adb -s "$serial" shell "TMPDIR=$root /system/bin/sh '$root/tests/test-wadbd.sh'"
adb -s "$serial" shell "su -c 'WADBD_MODULE_DIR=$root /system/bin/sh $root/system/bin/wadbd status'"
