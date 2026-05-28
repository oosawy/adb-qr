# adb-qr

Pair Android devices over Wi-Fi from your terminal using the ADB QR pairing flow (Android 11+).

## How it works

1. Generates a QR code in the terminal
2. You scan it from **Settings > Developer options > Wireless debugging > Pair device with QR code**
3. Discovers the device via mDNS and runs `adb pair` automatically
4. Optionally runs `adb connect` once the device is ready

## Requirements

- `adb` in your PATH ([Platform-Tools](https://developer.android.com/tools/releases/platform-tools))
- Android 11 or later with Wireless debugging enabled

## Installation

```sh
go install github.com/oosawy/adb-qr@latest
```

Or download a pre-built binary from [Releases](https://github.com/oosawy/adb-qr/releases).

## Usage

```sh
adb-qr [flags]
```

| Flag | Default | Description |
|---|---|---|
| `--timeout` | `120` | mDNS browse timeout in seconds |
| `--no-connect` | `false` | Skip automatic `adb connect` after pairing |

## License

[MIT](LICENSE)
