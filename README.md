# Wireless ADB Controller — fixed-port TLS fork

Use **`adb connect PHONE_IP:5555`** with Android's native, authenticated Wireless debugging on Android 11+ (ARM64). The relay binds the Wi-Fi IPv4 address, forwards only to the native TLS listener on the same phone, and passes the ADB TLS negotiation through unchanged. It rejects the legacy ADB `AUTH`/`CNXN` response before sending it back to the computer. The relay does not terminate TLS, manage keys or approve networks.

## Install and connect

1. **Before changing your current connection**, open **Developer options → Wireless debugging**. On the phone, approve the trusted Wi-Fi network if prompted and pair the computer using the pairing code or Android Studio's QR flow. Verify a connection to the dynamic endpoint shown on the main screen, or keep a USB connection available. The pairing port is not the connection port.
2. If an old Wireless ADB app or module is using plaintext `5555`, turn off its boot setting **and** its active plaintext listener. The TLS module will not take over an occupied port or modify an unrelated ADB transport.
3. Install the ARM64 ZIP from [Releases](https://github.com/1821746019/wadbd/releases) through KernelSU, Magisk or APatch, then reboot to load it.
4. Open the module's WebUI and enable **Wireless debugging (TLS :5555)**, or run `wadbd on` in a root phone shell. When `wadbd status` reports `Fixed TLS endpoint`, run:

   ```sh
   adb connect PHONE_IP:5555
   adb devices -l
   ```

   Keep the pairing done in step 1. The relay follows changes to the phone's Wi-Fi IPv4 address and native TLS port. It only uses port 5555 as the front door; Android's own dynamic listener remains separate. No plaintext fallback is provided. If a separate app opens `5555`, a successful TCP connect on its own does not prove TLS; check the module status and disable the app.

## Start on boot

The resident relay has no periodic timer or `getprop` subprocess. It waits for Android property notifications, Wi-Fi link/address events, and module marker changes. The WebUI updates when opened, when brought back into focus, or after an operation, not on an interval. The one-time enable command still waits briefly for Android's TLS listener and the relay to report ready.

Use WebUI **Enable on Boot (TLS)** or `wadbd enable-on-boot` to opt in. The module waits up to two minutes for boot completion and Wi-Fi, then requests native activation once. Android can still require approval on a new Wi-Fi network. If no native TLS listener starts, the module does not open `5555`; use the system switch and then `wadbd on`. Use `wadbd disable-on-boot` to remove the module's boot preference and `wadbd off` to close its relay and turn off Android Wireless debugging. This does not stop USB ADB or unrelated legacy TCP ADB. Android may remember its own wireless setting independently.

`wadbd status` distinguishes the fixed endpoint, native dynamic port, and any independent legacy port. `relay.log` in the module directory records relay setup errors. This pre-release is scoped to Wi-Fi IPv4; use a router DHCP reservation if you also need the phone IP to stay fixed. Do not forward the port to the public Internet.

## Upgrading and removing

The original module ID (`wadbd`) is retained. Upgrades from this fork preserve the TLS boot preference. The original upstream plaintext boot script is replaced; if upgrading from upstream, set the boot preference again. This fork does not follow the upstream update feed. Before uninstalling, use `wadbd off` if you also want Android Wireless debugging turned off. The module does not delete pairing records.

## Development

Run `go test ./...`, `sh tests/test-wadbd.sh` and `node --test tests/test-webui.cjs`. The Go tests exercise actual TLS handshakes between separate test endpoints, including a rejected unpaired client and a rejected plaintext ADB response. The shell tests use simulated Android commands. Build the ZIP from a committed tree using Go 1.22+, Python 3 and Android NDK r27c: set `ANDROID_NDK_HOME` and run `sh scripts/package.sh HEAD <output.zip>`. CGO is used only to call Android's native property interface; the relay does not terminate TLS.

References: [AOSP ADB Wi-Fi architecture](https://android.googlesource.com/platform/packages/modules/adb/+/refs/heads/main/docs/dev/adb_wifi.md), [upstream Wireless ADB Controller](https://github.com/Magisk-Modules-Alt-Repo/wadbd). Original authorship and license are retained; see [LICENSE](LICENSE).
