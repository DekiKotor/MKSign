# MKSign v1.0.0-rc1 — development acceptance only

This private development package rewraps the owner-supplied pinned payload.
Do not redistribute the bundled proprietary runtime without permission.
See THIRD-PARTY.md and the original vendor terms. No production signing use.

- Live-page creates a disposable browser/profile and stages only the verified
  EV R36 intermediate with NSS trust flags ",,". No root or exception added.
  Its fingerprint is documented in NPAPI-P221.md. Pale Moon effectiveness
  and both real page renderings await graphical acceptance.
- Local fixture prepares a separate R46 trust-store copy from pinned cacerts
  with pinned keytool, and supplies its path to child JVMs through
  JAVA_TOOL_OPTIONS. No AIA is enabled by this configuration. Actual plugin
  consumption and controlled HTTPS fixture success are not yet verified.
- MKSign-PKCS11-x86.exe is a diagnostic helper. Use Test-Middleware.ps1 with
  only a verified vendor DLL at a supported path and an independently
  approved digest. Synthetic Windows x86 test returned two slots, one with
  token. No signing, PIN or certificate access is tested. Vendor DLLs not bundled.
- Get-AppletMetadata.ps1 reads one selected JAR and separately supplied
  public source information; it never transmits. Test-AppletArtifact.ps1
  runs unchanged strict verifier policies and displays signer certificates.
  Provenance and revocation are independent gates.
- WFP helper is an experimental **block-only** prototype and is not used
  by MKSign. It has no broker allow rule or effective-policy verifier.
  Do not install it for acceptance. No account or policy was provisioned.
  If an authorized developer independently installs its filters, rollback
  is MKSign-WFP-Experimental.exe rollback "{same-instance-GUID}" in an
  elevated shell. No host rollback is needed for this package.
- Native profile isolation is not implemented. Live Java remains closed.
  The standalone readiness report does not substitute for runtime evidence.

Build launcher as Windows 386 after python3 shell/build.py. Rewrap preserved
P2.2.1 with its verified unchanged payload. Build PKCS helper with
i686-w64-mingw32-gcc -municode -Os npapi/rc/pkcs11.c. The WFP prototype
is Windows x64. Keep all binaries out of Git.

Owner: verify checksum list. Run acceptance script with -Mode readiness,
live-page, fixture or desktop. Inspect both public pages without login.
For the fixture, only use the isolated test account and read the bootstrap
consent prompt. End sessions before changing modes. Uninstall is not needed;
after all owned processes exit, remove only this release directory if desired.
Do not remove shared runtime state. / Проверете ги контролните суми и
тестирајте без најава или потпишување.
