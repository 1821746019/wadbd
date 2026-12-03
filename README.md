# Wireless ADB Controller — TLS fork

This fork of [rhythmcache's Wireless ADB Controller](https://github.com/Magisk-Modules-Alt-Repo/wadbd) controls Android 11+'s **native, authenticated TLS Wireless debugging**. It never opens a plaintext ADB port or edits Android's trusted networks or ADB keys. Android chooses the port; `5555` is not the TLS default.

## Install and connect

1. Download the module ZIP from [Releases](https://github.com/1821746019/wadbd/releases) and install it through KernelSU, Magisk, or APatch. Reboot to load the module. If migrating, disable the old Wireless ADB app's TCP mode and its boot option; a separate app can still enable plaintext ADB independently of this module.
2. On Android, open **Developer options → Wireless debugging** and approve your trusted Wi-Fi network if prompted. Pair your computer using the pairing code (or Android Studio's QR flow). The pairing port is not the connection port.
3. Run `adb mdns services` on the computer to look for `_adb-tls-connect._tcp`. After pairing, ADB can auto-connect when discovery works. Otherwise, use `adb connect` with the **IP address & Port** from the main Wireless debugging screen, not the pairing dialog.

## Control

In your module manager's WebUI, use **Wireless debugging (TLS)** and **Enable on Boot**. Or from a root phone shell:

| Command | Behavior |
| --- | --- |
| `wadbd on` | Requests Android's TLS mode; reports success when Android publishes the active port. |
| `wadbd off` | Turns off the native Wireless debugging setting without changing USB debugging or independent legacy TCP ADB. |
| `wadbd status` | Reports the TLS port, any independently configured legacy TCP port, and this module's boot policy. |
| `wadbd enable-on-boot` | Opts in to requesting TLS mode after Android boots and Wi-Fi is connected. Does not turn on the current session. |
| `wadbd disable-on-boot` | Stops this module from requesting TLS at the next boot. Use `wadbd off` too if you want to switch off Android Wireless debugging itself. |

**TLS is the only transport this fork opens; boot activation is opt-in**. The boot job waits up to two minutes for boot completion and Wi-Fi, then attempts native activation once and exits. On a new Wi-Fi network, Android can still require approval. If Wi-Fi connects after the wait, use `wadbd on` or the system switch. Pairing records remain managed by Android; no custom port, automatic trust, or key import is provided.

## Upgrading and removing

The original module ID (`wadbd`) is retained, so this replaces an installed upstream module rather than running alongside it. The old generated fixed-port service is replaced by the bundled TLS-only service; **set the boot preference again** after switching. This fork does not use the upstream update feed. Disable the boot preference and run `wadbd off` before uninstalling if you also want Android's Wireless debugging turned off. Uninstall alone does not reset Android's settings or remove pairing records.

## Development

Run `sh tests/test-wadbd.sh` and `node --test tests/test-webui.cjs`. The shell tests exercise the real CLI and boot entrypoint against simulated Android commands. Build an installable module ZIP from a committed tree with `sh scripts/package.sh HEAD <output.zip>`.

Implementation reference: [AOSP ADB Wi-Fi architecture](https://android.googlesource.com/platform/packages/modules/adb/+/refs/heads/main/docs/dev/adb_wifi.md). Original authorship and license are retained; see [LICENSE](LICENSE).
