#!/system/bin/sh

WADBD_MODULE_DIR=${0%/*}
[ -f "$WADBD_MODULE_DIR/tls-on-boot" ] || exit 0
set -- --apply-boot
. "$WADBD_MODULE_DIR/system/bin/wadbd"
