# MKSign implementation handoff

## Current P0/P1 branch

Branch `feat/p0-p1-ujp-runtime` adds machine-readable Linux isolation prerequisite diagnostics and records refreshed public discovery. Both target portal probes return HTTP 502 from development test environment while the UJP announcement and requested provider pages return HTTP 200. The Java-independent method remains visible only as an e-PDD announcement whose installer link is inside the authenticated workflow. A dedicated lab VM is required for real L1/L2 execution because this host has no Bubblewrap and denies user, mount and network namespace creation. Do not install or execute a historical runtime on development test environment.

Branch `main`. Tested source commit `f5376a6a3b7b66ded464812bffd45f8d5847a6d0`. The follow-up commit records this reference. See [canonical phases](IMPLEMENTATION.md#12-implementation-phases-and-mandatory-gates), [evidence](EVIDENCE.md) and the [compatibility matrix](COMPATIBILITY.md).

## Gate state

- **P0 open.** Both supplied archives were fingerprinted and extracted statically. The Windows 8u291-b10 Java runtime reconstructed successfully. Its x86 NPAPI plugin and Firefox ESR 52.9.0 were checked as W2 static artifacts. Public probes to both UJP portals returned HTTP 503 in the workspace. An authenticated e-Tax signing method, supported transaction type, signer identity and protocol remain unobserved.
- **P1 open.** Rust launcher/CLI, candidate validators, signed fixture import, runtime static probes and signed synthetic applet are available. No historical browser ran the applet. Windows restricted launch is unimplemented. Linux namespace entry failed in this workspace. Linux 8u261/8u251 authorized archives and matching runtime dependencies are still required. Windows Pale Moon and a private, scoped launch route remain to be verified.
- **P2 local fixture pass, gate open.** PKCS#12 RSA sign/verify passed on Debian x86-64, with modified payload rejection. SoftHSM2 performed RSA and P-256 signing with public-key verification in a separate worker. Linux PC/SC reported `SERVICE_UNAVAILABLE`. Windows execution and physical KIBSTrust/Telekom token cryptography are untested. Provider policy, automatic module selection and chain/revocation validation are incomplete.
- **P3–P6 blocked for production.** UJP launch fails closed, and real signing remains unavailable. The cross-platform preview UI, CLI, packaging scripts and native test workflows are implemented. Windows packages and clean-workstation checks remain unverified. There is no approved production component key or distribution review.

## Verified in the workspace

- Rust 1.88.0, Slint 1.13.1. `cargo fmt --all -- --check`, `cargo clippy --workspace --all-targets --locked -- -D warnings`, `cargo test --workspace --locked`, and `cargo build --workspace --locked --release` passed on Debian 13 x86-64.
- `python3 -m unittest discover -s tests/integration` passed the static PE and ELF candidate checks. `python3 tests/integration/smoke.py target/release` passed profile, broker, local signature, diagnostics, atomic test component and refusal checks.
- The SoftHSM2 test used Debian's 2.6.1 module, SHA-256 `f2c19104e9b4b52681f224e07ff35b02982cde2ddac5c5afc851e37262f753fd`. The worker reported RSA and P-256 `LOCAL_PASS`.
- The synthetic applet compiled with OpenJDK 21 and was signed and verified locally. The disposable self-signed certificate produced expected trust and timestamp warnings.
- `sh packaging/linux/build.sh` made a tarball and, with pinned appimagetool and type-2 runtime, an unsigned AppImage. The AppImage extract-and-run test opened the Slint window under Xvfb, switched MK/EN and executed the actual companion broker. The visible status confirmed the local PKCS#12 signature. The workspace required an isolated X11 display and a process-local TTF Fontconfig override. No FUSE or physical desktop acceptance is implied.
- Windows native CI is configured in `.github/workflows/ci.yml`. No Windows runner executed during this handoff.

## Continue with one evidence-backed UJP workflow

1. On an owner workstation with legitimate e-Tax access, identify the signing option that appears immediately before a permitted nonbinding test transaction. Start with the public probe below. For the authenticated step, collect only the offered method name, title/version of any signer, official documentation or installer URL, and transaction type. Keep session data and filings private. UJP's e-PDD announcement does not establish e-Tax coverage.
2. Record the evidence in `docs/EVIDENCE.md`. If an official modern signer has a supported interface for that workflow, validate its permitted integration and license before implementing the adapter. If only the applet is offered, obtain permission to inspect the exact JAR and calling page and record archive hashes, signer, LiveConnect surface, configured native path and signing envelope. Use the signed synthetic fixture to prove private runtime compatibility before using credentials.
3. Run `mksign tokens list --json` on Windows 11 and Ubuntu 24.04 with one intended physical token at a time. Record model, ATR, OS architecture and vendor middleware version. Validate open/read/sign per exact module and issuer role. Never send credentials, PIN, PFX passwords or personal certificate contents. Owner authorization is required for any real signature or filing.

```sh
python3 tools/discovery/public_portal.py ujp-etax
python3 tools/discovery/public_portal.py ujp-eservices
sh tools/discovery/runtime-linux.sh --row L2 --java /private/jre8u251 --browser /private/firefox/firefox
```

Windows static check:

```powershell
./tools/discovery/runtime-windows.ps1 -Row W2 -Java 'C:\private\jre8u291' -Browser 'C:\private\firefox\firefox.exe'
```

The runtime wrappers deliberately stop before launching a legacy executable. Use isolated profiles and a restricted display when implementing and testing the controlled browser phase.

## Second pass

Original baseline 0468617d9e1ec04184bfaf44a0e1cc3415f22995. The exact export HEAD is in EXPORT-REVISION.txt at the archive root. Retain the native build, hardware-validation and Gitea import instructions above and in README.md.

On a Linux lab workstation with working unprivileged Bubblewrap, Xvfb, Python 3.11+, and x86 dependencies, build the signed fixture using tools/discovery/build_applet_fixture.py. Prepare two operator-verified ZIPs with paths relative to their component roots (browser executable at firefox, Java at bin/java). Preserve executable modes. Confirm the publisher and distribution license independently before using the SHA-256 pins.

    sh tools/discovery/runtime-linux.sh --fixture-session --row L2 --java /private/jre.zip --java-sha256 JAVA_SHA256 --browser /private/firefox.zip --browser-sha256 BROWSER_SHA256 --jar /private/fixture.jar

For read-only hardware discovery, use the trusted architecture-specific OpenSC binary. No login is attempted.

    python3 tools/discovery/module_inventory.py --module /private/approved-module.so --sha256 MODULE_SHA256 --opensc-tool /usr/bin/pkcs11-tool

This pass verified the baseline Git bundle and both reference hashes, ran the existing CLI smoke test against the retained release binaries, compiled the Python tools and ran the integration unit suite. The workspace lacks the pinned Rust toolchain in this session. No Rust source changed. Bubblewrap returned EPERM while creating loopback. Runtime interoperability, real hardware and native Windows execution remain untested. Next validate the isolated Linux fixture and dependency closure, implement Windows AppContainer execution, then connect the certificate inventory and reviewed signing operation to the native broker. The OpenSC diagnostic does not establish private-key association or provider trust.

## Application Completion candidate
Integrated the supplied patch against 3acacc40e1fb9930238ac6c7d2e1f04cddd26868 and regenerated the shell XPI. Verified genuine fixture, compatibility extension and CA inputs against the existing functional worktree. No payload changes.
- PASS: 19 shell tests, two fixture JS cases, institution regression, Go suite, Windows x86 application and test builds.
- PASS: 44 Windows Go tests, exit 0, in the limited interactive development test environment session. The first test launch lacked main.go in its working directory; supplying this source fixture fixed the test setup without code changes.
- NOT RUN: all graphical acceptance rows, including double-click, interface and scope switching, portal and institutional Java interaction, registry restoration, website settings, diagnostics, ZIP UI, and browser security enforcement. An existing Pale Moon process was active in the interactive session and was not interrupted. No UJP login or signing was performed.
- Candidate Windows path: C:/MKSignDev/CleanTest/MKSign-Application.exe
- Candidate SHA-256: c5953b76b29be353a1153c595051ac50b51dbbd8761562038261a78e17922117
- Next engineering action: verify in a free interactive session; finish runtime repair, interactive session recovery, crash evidence collection, independent Java diagnostics, PKCS#11 slot enumeration, About/licenses and localization. The existing fixture's separate plugin.ping Java Call failure is not fixed by these tests.

## RC6 Full Browsing correction

Integrated the supplied patch. The pinned shell XPI matched; 21 shell tests, seven focused Go tests, Windows x86 builds and pinned-payload packaging passed. Delivered `MKSign-Application-RC6.exe` (SHA-256 `00222c63272bffaa685a032388d2d66634b295eb07d9b3b2b6876166a137c9f0`) and verified the Windows hash. Both previous executables were preserved. Graphical acceptance and the actual existing general-profile extension upgrade await the owner; no profile was modified during delivery.

### RC7 — Single visible window

Owner feedback is partial manual RC6 acceptance: normal browsing and tested controls worked, but switching left the institutional window visible. RC7 switches visibility only for job-owned windows, retaining both sessions and leaving both windows visible if foreground activation fails. Six focused Go tests and the Windows x86 build passed. The RC6 extension and pinned runtime payload are unchanged. RC7 graphical acceptance and signing were not tested.

### RC8 — Restart-based browsing

The owner rejected RC7's dual-window switching. RC8 persists the browsing scope and applies it at restart instead of switching foreground windows. Full Browsing starts the separate Java-disabled general browser using its existing profile. For the reported abandoned registry backup at startup, RC8 validates recovery records under the session mutex and checks that the prior named job is inactive; invalid backups remain untouched.

The shell hash, 21 shell tests, 11 focused Go tests, Windows x86 application/test builds and pinned-payload packaging passed. Windows RC8 SHA-256: `c2c48e4262e6fc3c2bc010f96eb68bcb3a70462421b3d3d29d57899bbe371cd0`. All four previous executables retained their hashes. The rollback XPI was preserved outside the profile. No Windows launch, live registry recovery, profile upgrade, or graphical acceptance was performed.

### RC9 — Registry recovery

Windows PowerShell 5.1 serialized absent registry values as an empty object, which RC8 rejected while decoding the pending Java registry snapshot. RC9 accepts that legacy representation only for absent values, emits null for new absent values, and validates snapshots before mutation and verifies restoration before retiring the backup. Startup errors are persisted and reported in a native dialog unless suppressed for scripting. The RC8 shell and restart-based browsing are unchanged.

Focused Go tests and Windows x86 builds passed. Under the limited interactive development test environment account, TestNativeRegistryBackupWindowsRoundtrip passed in 18.90 seconds (exit 0) using a disposable HKCU Registry32 key. RC9 was not launched: recovery against the owner's real backup remains pending owner acceptance.

### RC10 — Portable physical-token candidate

Removed the historical development test environment username restriction from the launcher and standalone token probe while retaining non-elevated launch enforcement and the independent production approval gate. All 13 focused Go tests and both Windows x86 builds passed. Native TestJavaAcceptanceWindowsLaunch passed under the limited interactive development test environment token (elevated=false, launch_allowed=true). Alternate-account startup and physical-token testing remain pending. The candidate was not launched; the shell and runtime payload were unchanged.

Windows candidate SHA-256: b2fa602e7316b774049f7540e5a8ddb0ee89548930d71bb6f3e125d8ae2be412.

### RC11 — Double-click privilege reduction

Integrated the supplied restricted-token launcher. All 13 focused Go tests and Windows x86 application and test builds passed. TestJavaAcceptanceWindowsLaunch and TestReducedLaunchGroupPolicy passed under the limited interactive development test environment account (elevated=false, launch_allowed=true). The Windows test host reported EnableLUA=1. No authorized elevated interactive parent was available, so TestReducedLaunchNative and packaged elevated startup were NOT RUN. UAC-disabled startup and physical-token acceptance are pending. The browser shell and pinned payload were unchanged.

Windows candidate SHA-256: `bd702da066b3507b8a8b475f6f83ca2605745a9cae5224adbc2eb331f7712140`.

### RC12 — Direct startup for private compatibility testing

On the owner's computer, RC11's restricted child exited with STATUS_DLL_INIT_FAILED (0xC0000142). RC12 removes privilege conversion and the compatibility launcher's elevation-based rejection, records actual elevation, and retains the separate production approval gate and standalone token probe's non-elevation requirement. Elevated compatibility execution is unisolated and is not production authorization or authorization to use real credentials. The shell and pinned runtime payload are unchanged.

All 14 focused Go tests and Windows x86 application and test builds passed. Native TestJavaAcceptanceWindowsLaunch passed under the existing interactive development test environment account: elevated=false, launch_allowed=true, event=JAVA_ACCEPTANCE_NOT_ELEVATED. No packaged application or elevated launch was exercised; the owner will perform the elevated double-click smoke test.

Windows candidate SHA-256: `8368e14e13e6ef990ec9fd1cd9940e4a3bd9149e4fb7ab3c8676243350d8b71f`.
