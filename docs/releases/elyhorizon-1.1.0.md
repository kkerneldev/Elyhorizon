🤖 Agent: ELYHorizon 1.1.0 release notes.

## Ely.by identity and skins

- Fixed Windows launch preparation replacing the bundled Ely.by-capable client with the upstream Nightly executable. Bundled clients now keep their original installed executable path, preserving support for Ely.by sessions and textures.
- Added a regression test that launches the selected bundled executable rather than the version directory's replacement.
- Included the previously merged selected-account name fallback: native launches receive the active Ely.by profile name through `HORIZON_PLAYER_NAME`, including per-launch account selection.
- Added isolated CI validation and tests for the player-name fallback.

## ELYHorizon native setup wizard

- Rebranded the wizard's window title, install/uninstall messages, completion screens, and launch button as **ELYHorizon**.
- Updated the application name, publisher, default installation folder, and shortcuts to **ELYHorizon**.
- Windows application information now links to the Elyhorizon repository.
- The portable Windows ZIP now includes **ELYHorizon-setup.exe**. Extract the entire ZIP and run this file to use the native wizard with the matching bundled client.
- Updated English, Russian, and Chinese wizard strings and the Windows package instructions.
- Existing setup executable names remain recognized for compatibility.

## Downloads

- **Windows x64:** the standalone `*-windows-x64-setup.exe` still uses **Inno Setup 6**. For the newly branded native wizard, use **ELYHorizon-setup.exe inside the portable ZIP**. Keep the launcher and client together.
- **Linux x86_64:** AppImage, Flatpak, and tar.gz packages.
- **macOS:** Intel x64 and Apple Silicon arm64 packages, subject to successful platform builds. Builds are not notarized by Apple.
- **SHA256SUMS** contains package checksums.

Minecraft **26.4 is available through Java instances** using Mojang's version catalog. The bundled native Rust client remains based on **26.3**. These changes do not port the Rust client to 26.4.

## Contributors

- **@kkerneldev (Denis Hetemov)** — project maintainer and contributor; reported the Ely.by identity/skin issue and directed the ELYHorizon setup branding and 1.1 release.
- **@testedesite22222-dot** — selected Ely.by player-name fallback and its tests/CI validation in [#1](https://github.com/kkerneldev/Elyhorizon/pull/1).

[Full changes since 1.0](https://github.com/kkerneldev/Elyhorizon/compare/elyhorizon-v1.0.0...elyhorizon-v1.1.0).
