<p align="center"><strong>English</strong> · <a href="README.ru.md">Русский</a></p>

<p align="center">
  <a href="https://github.com/horizon-rust/horizon">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/media/readme/title-dark.png">
      <img src="docs/media/readme/title-light.png" alt="Horizon" width="320">
    </picture>
  </a>
  &nbsp;&nbsp;&nbsp;&nbsp;
  <a href="https://ely.by"><img src="docs/media/elyhorizon/elyby-logo.png" alt="Ely.by logo" width="104" height="104"></a>
</p>

<h1 align="center">Elyhorizon</h1>

<p align="center">
  <b>Horizon with Ely.by accounts.</b><br>
  Play existing worlds and servers with Ely.by accounts.
</p>

<p align="center">
  <a href="https://github.com/kkerneldev/Elyhorizon/releases"><img src="docs/media/readme/download-button.png" alt="Download the Elyhorizon launcher for Windows, macOS and Linux" width="400"></a>
</p>

<p align="center">
  <a href="https://github.com/kkerneldev/Elyhorizon/actions/workflows/elyhorizon-release.yml"><img src="https://github.com/kkerneldev/Elyhorizon/actions/workflows/elyhorizon-release.yml/badge.svg" alt="Elyhorizon build"></a>
  <img src="https://img.shields.io/badge/Windows-x64-5b3fd6" alt="Windows x64">
  <img src="https://img.shields.io/badge/Linux-x86__64-208260" alt="Linux x86_64">
  <img src="https://img.shields.io/badge/macOS-Apple%20Silicon%20%7C%20Intel-555555" alt="macOS Apple Silicon and Intel">
  <img src="https://img.shields.io/badge/Ely.by-Browser%20OAuth-208260" alt="Ely.by browser sign-in">
</p>

<p align="center">
  <a href="docs/elyby-account.md"><b>Ely.by setup</b></a> ·
  <a href="docs/native-client.md"><b>Install and run</b></a> ·
  <a href="docs/elyhorizon-releases.md"><b>Release guide</b></a> ·
  <a href="https://github.com/horizon-rust/horizon"><b>Original Horizon</b></a>
</p>

<p align="center">
  <img src="docs/media/readme/hero-lookout.webp" alt="A player looking over a Minecraft village from a wooden lookout" width="100%">
</p>

<p align="center">
  <img src="docs/media/readme/signs.webp" alt="Horizon performance and mod features" width="100%">
</p>

<h2 align="center">What you get</h2>

- **Vanilla Minecraft:** survival, creative and hardcore across every dimension, with familiar terrain, mobs, villagers and redstone.
- **Multiplayer:** join vanilla-compatible servers and play over LAN where supported.
- **Ely.by accounts:** sign in through your browser, select an account, refresh sessions and load Ely.by skins.
- **Rust performance:** native client, fast startup and low overhead without Java running the game.
- **Portable releases:** Windows installer or ZIP, Linux AppImage or tar.gz, and macOS DMG or app ZIP.

<h2 align="center">What you need</h2>

- **Your own copy of Minecraft: Java Edition.** Elyhorizon ships no Minecraft files. Install version 26.3 and start it once so required files exist.
- **Windows, macOS or Linux:** Windows x64, macOS 12+ on Apple Silicon or Intel, or Linux x86_64 with glibc 2.35+.
- **A compatible GPU and drivers** for your platform.

## Download

Open [Releases](https://github.com/kkerneldev/Elyhorizon/releases) and choose your platform.

| Platform | Recommended download | Portable option |
| --- | --- | --- |
| Windows x64 | `Elyhorizon-<version>-windows-x64-setup.exe` | `windows-x64.zip` |
| Linux x86_64 | `linux-x86_64.AppImage` | `linux-x86_64.tar.gz` |
| macOS Apple Silicon | `macos-arm64.dmg` | `macos-arm64.zip` |
| macOS Intel | `macos-x64.dmg` | `macos-x64.zip` |

### Linux AppImage

```sh
chmod +x Elyhorizon-<version>-linux-x86_64.AppImage
./Elyhorizon-<version>-linux-x86_64.AppImage
```

If FUSE is unavailable, run the AppImage with `--appimage-extract-and-run`.

### Windows portable ZIP

Extract the complete folder. Keep `horizon-launcher.exe` and `horizon-client.exe`
together, then run `horizon-launcher.exe`.

### macOS

Open the DMG and drag `Elyhorizon.app` to Applications. Builds are ad hoc signed,
not Apple-notarized; macOS may ask for approval in **System Settings → Privacy & Security**.

## Ely.by sign-in

Elyhorizon opens Ely.by in your system browser. Enter credentials and two-factor
codes there; tokens stay in the system credential store. The local callback uses
S256 PKCE and needs no client secret or hosted backend.

Ely.by accounts and skins work with servers configured for Ely.by authentication.
Server access using Microsoft authentication depends on each server's requirements.
See [Ely.by setup](docs/elyby-account.md).

## Screenshots

<p align="center">
  <img src="docs/media/readme/launcher-home.webp" alt="Elyhorizon launcher home screen" width="49%">
  <img src="docs/media/readme/survival.webp" alt="Minecraft survival in Horizon" width="49%">
</p>

## Build from source

Development needs Rust, Python 3.10+ and JDK 25. See
[client documentation](docs/native-client.md) and [CONTRIBUTING.md](CONTRIBUTING.md).

```sh
git clone https://github.com/kkerneldev/Elyhorizon.git
cd Elyhorizon
cargo build --release --locked -p horizon-client --bin horizon-client
cargo build --manifest-path launcher/Cargo.toml --release --locked --bin horizon-launcher
```

Keep `horizon-launcher` and `horizon-client` in one folder for Ely.by support.
Game files stay outside the repository in ignored `.local/` data.

## Build a release

Open **Actions → Elyhorizon release → Run workflow**, enter a version such as
`0.2.1`, and enable `publish`. A successful run checks packages and publishes
installer, archives, images and checksums. See the [release guide](docs/elyhorizon-releases.md).

## Credits and license

Elyhorizon is an independent distribution built on [Horizon](https://github.com/horizon-rust/horizon),
the Rust Minecraft client created by [Ludovic Marie](https://github.com/ludovic111)
and Horizon contributors. [Ely.by](https://ely.by) provides account and skin services.

Source code is distributed under the [MIT license](LICENSE); dependencies retain
their own licenses ([notices](THIRD_PARTY_NOTICES.md)). Logos belong to their
respective projects; see [image sources](docs/media/elyhorizon/README.md).

Elyhorizon is not an official Minecraft product and is not affiliated with Mojang
or Microsoft. Minecraft code and assets are not distributed in this repository.
