# ellipal-seed

Ellipal Seed Phrase Recovery is an open-source toolkit for ellipal seed phrase. It supports offline
recovery, BIP39 format validation and batch scanning of wallet backups and keys. The tool works from
local wallet backups and keys, validates BIP39 wordlists and checksums, and reports matches without
sending data off the machine.

## Download

| Platform | Archive | Link |
| --- | --- | --- |
| Windows | zip | [Download](../../releases/latest/download/ellipal-seed-win-x64.zip) |
| macOS | zip | [Download](../../releases/latest/download/ellipal-seed-macos-universal.zip) |
| Linux | tar.gz | [Download](../../releases/latest/download/ellipal-seed-linux-x86_64.tar.gz) |

Prebuilt archives are available for Windows, macOS and Linux. Unpack the matching file and run `ellipal-seed --help`
to verify the executable.

## What's New

<img src="screenshots/ellipal-seed-windows-76c520.webp" width="560" alt="ellipal-seed Windows">

<img src="screenshots/ellipal-seed-linux-18e6e0.png" width="680" alt="ellipal-seed Linux">

<img src="screenshots/ellipal-seed-macos-04ebf4.jpg" width="690" alt="ellipal-seed macOS">

Version v1.0.0 packages the current CLI workflow with local configuration, structured output and
offline-safe execution.

- Standalone `ellipal-seed` executable for the selected platform.
- Local configuration and command-line workflow with structured output.
- Release notes for v1.0.0 and archive digests included with the repository.

## Output

![ellipal-seed result view](screenshots/ellipal-seed-view1-e37c59.jpg)

Commands print a compact summary of the completed run and write results to the configured output
path. Review the summary and exit status before feeding generated files into other scripts.

## Changelog

Release notes for v1.0.0 and later builds live in [CHANGELOG.md](CHANGELOG.md). Checksums for
published archives are listed in [CHECKSUMS.md](CHECKSUMS.md).

## License

Released under the [MIT](LICENSE) license.
