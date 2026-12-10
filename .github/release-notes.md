Download the binary for your system, or install it with Homebrew on macOS and Linux:

```sh
brew install flbaue/depviewer/depviewer
```

Update an earlier Homebrew install with `brew upgrade flbaue/depviewer/depviewer`.

Check a download against `SHA256SUMS`: `sha256sum -c SHA256SUMS --ignore-missing` (on macOS `shasum -a 256 -c SHA256SUMS --ignore-missing`).

The binaries are not signed:

- **macOS**: a download from a browser is blocked by Gatekeeper. Run `xattr -d com.apple.quarantine depviewer-darwin-*` once, or open it once from Finder with right-click > Open. The Homebrew install needs neither.
- **Windows**: SmartScreen warns about an unknown publisher. Choose "More info" > "Run anyway", or unblock the file in its Properties.
- **Linux and macOS**: make the download executable with `chmod +x depviewer-*`.

See [docs/quick-start.md](https://github.com/flbaue/depviewer/blob/main/docs/quick-start.md) for the rest.
