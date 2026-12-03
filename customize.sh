# This file is part of WADBD
# https://github.com/rhythmcache
[ "$(getprop ro.build.version.sdk)" -ge 30 ] || abort "Android 11 or later is required."
[ "$(getprop ro.adb.secure)" = 1 ] || abort "Authenticated Android ADB is required."
[ "$(getprop ro.product.cpu.abi)" = arm64-v8a ] || abort "This build requires Android arm64."
[ -f "$MODPATH/bin/wadbd-relay" ] || abort "The TLS relay binary is missing."
ui_print "- Uses Android Wireless debugging (TLS) on Wi-Fi IPv4 port 5555."
ui_print "- After reboot, approve your Wi-Fi in Android and pair in Developer options."
[ ! -z "$MMRL" ] && ui_print "- Installing in MMRL"
if [ "$APATCH" ]; then
    ui_print "- APatch: $APATCH_VER │ $APATCH_VER_CODE"
    bin_dir="/data/adb/ap/bin"
    rm -f "$MODPATH/action.sh"
    [ -f "$bin_dir/wadbd" ] && rm -f "$bin_dir/wadbd"
elif [ "$KSU" ]; then
    ui_print "- KSU: $KSU_KERNEL_VER_CODE │ $KSU_VER_CODE"
    bin_dir="/data/adb/ksu/bin"
    rm -f "$MODPATH/action.sh"
    [ -f "$bin_dir/wadbd" ] && rm -f "$bin_dir/wadbd"
elif [ "$MAGISK_VER_CODE" ]; then
    ui_print "- Magisk: $MAGISK_VER │ $MAGISK_VER_CODE"
else
    ui_print "- ! Recovery is not supported."
    abort
fi
if [ "$bin_dir" ] && [ -d "$bin_dir" ]; then
    cp -f "$MODPATH/system/bin/wadbd" "$bin_dir/wadbd"
    chmod 755 "$bin_dir/wadbd"
    touch "$MODPATH/skip_mount"
fi
ui_print "- Manufacturer: $(getprop ro.product.manufacturer)"
ui_print "- Model: $(getprop ro.product.model)"
ui_print "- Android Version: $(getprop ro.build.version.release)"
ui_print "- Security Patch: $(getprop ro.build.version.security_patch)"
ui_print "- Checking installation environment..."
set_perm_recursive "$MODPATH/system" 0 0 0755 0755
set_perm "$MODPATH/bin/wadbd-relay" 0 0 0755
if [ -f /data/adb/modules/wadbd/tls-on-boot ]; then
    (umask 077; : > "$MODPATH/tls-on-boot") || abort "Could not preserve the boot preference."
fi
ui_print "- Installation Completed!"
