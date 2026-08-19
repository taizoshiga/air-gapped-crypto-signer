# Air Gapped Crypto Signer

Air Gapped Crypto Signer builds and signs transactions on an isolated machine, prints a human-readable review screen, and exports the signed payload by QR or file for broadcasting elsewhere. It is a small offline tool for cold storage operators who keep signing hardware away from the network.

Supports Windows, macOS, and Linux.

## Download

| OS | Package | Download |
| --- | --- | --- |
| Windows | zip | [Download](../../releases/latest/download/air-gapped-win-x64.zip) |
| macOS | zip | [Download](../../releases/latest/download/air-gapped-macos-universal.zip) |
| Linux | tar.gz | [Download](../../releases/latest/download/air-gapped-linux-x86_64.tar.gz) |

## What's New

<img src="screenshots/air-gapped-windows-611aab.jpg" width="730" alt="Air Gapped Crypto Signer Windows">

<details><summary>Extended run view</summary>

<img src="screenshots/air-gapped-linux-3fd2d3.webp" width="610" alt="Air Gapped Crypto Signer Linux">

<img src="screenshots/air-gapped-macos-6f6fa6.webp" width="710" alt="Air Gapped Crypto Signer macOS">

</details>

Version v1.0.0 adds the offline review screen, deterministic canonical digests, and signature verification for exported payloads.

## Output

![Air Gapped Crypto Signer console log](screenshots/air-gapped-view1-161c9f.png)

The review screen lists asset, chain, total inputs, total outputs, fee, recipients, and warnings before any signature is produced. The signed payload is written as JSON for transfer by file or QR.

## Changelog

- v1.0.0: initial release with review, digest, signing, and verification.

See [CHANGELOG.md](CHANGELOG.md) for the full history.

## Development

```
air-gapped-crypto-signer/
  go.mod
  cmd/air-gapped-crypto/main.go
  pkg/airgapped/engine.go
  pkg/airgapped/types.go
  pkg/airgapped/engine_test.go
```

Run the test suite and build locally with the standard Go toolchain:

```
go test ./...
go build ./...
```

The CLI accepts `-request`, `-key`, `-out`, `-review`, and `-json` flags for offline review and signing.

## License

MIT. See [LICENSE](LICENSE).
