# v5.2.0-tls.1

- Remove recurring relay and WebUI polling. Wait for native Android property, Wi-Fi and module-state events.
- Replace the boot readiness polling loop with an event-driven, time-bounded wait. Preserve the TLS boot preference on upgrade.

# v5.1.0-tls.1

- Provide a fixed Wi-Fi IPv4 entrypoint at port 5555 on ARM64. Android still terminates TLS and authenticates the host.
- Refuse a legacy ADB response rather than forwarding it. Leave conflicts with independent plaintext listeners untouched and report them.

# v5.0.0-tls.1

- Use Android's native, authenticated TLS Wireless debugging for CLI, WebUI, and optional boot activation. No plaintext fallback.
- Report the Android-assigned TLS port separately from any independent legacy TCP setting.
- Remove the fixed-port and manual key-management controls; Android manages pairing and Wi-Fi approval.
- Stop following the upstream legacy release feed.

# v4.7 (upstream)

- Bug fixes.
