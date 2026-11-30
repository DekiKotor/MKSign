# MKSign — implementation specification and agent handoff

**Current status:** RC18 is the owner-accepted Windows functional baseline; RC18-dev1 changes only the institutional opening-page information. See [acceptance](RC18-ACCEPTANCE.md) and [build instructions](BUILD-RC18.md). Production approval, Linux parity and Telekom acceptance remain open. The original cross-platform requirements below remain in force.

**Version:** 1.1 | **Date:** 2026-11-25 | **Status:** approved direction; compatibility unverified | **Repository:** `mksign` (proposed)

## 0. Instructions to the implementing agent (GPT Astra / OpenClaw)

You are the implementation engineer. Build MKSign as a real, lightweight, local desktop application, not a mockup, generic installer, VM appliance or cloud service. Follow the phase gates below in order. The requirements marked MUST are mandatory; candidates are hypotheses, not facts. Use the smallest viable implementation that proves the critical path. Do not invent institution APIs, claim hardware access you do not have, or declare success on mocked tests. This specification is the canonical initial product brief; update evidence and decisions in the repository, not by silently changing its requirements.

On the first coding pass, initialize the repository, implement the shared core, profile schemas, diagnostic CLI, minimal usable GUI, fixture-based tests, packaging skeleton and discovery tooling, then pursue the first real signing vertical slice. Deliver runnable source, lockfiles, test results, build commands and an honest handoff. If live endpoints, authorized binaries, or tokens are unavailable, finish the executable parts and report exact blockers and reproducible owner-side tests. Do not wait for hardware to implement independent parts. Do not implement speculative adapters or a full custom PKCS#11 module before discovering the actual interface. Never make unsafe shortcuts merely to pass a gate.

For subsequent OpenClaw work: use short scoped branches, small commits, a single active critical-path task and minimal issue/PR tracking. Run focused tests per change and full tests at phase/release boundaries. No unnecessary governance cycles. Require owner approval for risky changes, real signing/submissions, proprietary distribution, releases, or privileged host changes. Never push secrets or private fixture data. Record last tested commit and next executable action in `docs/HANDOFF.md`.

## 1. Product objective

MKSign is a dedicated desktop browser/signing client for Macedonian institutions requiring obsolete Java applets, outdated browsers, PKCS#11 modules, or proprietary token middleware. It must allow a nontechnical accountant or other user to run one application, select an institution, select a credential, and perform legitimate signing through the original institution workflow.

Primary portals:

- `https://etax-fl.ujp.gov.mk/` — UJP e-Tax.
- `https://e-ujp.ujp.gov.mk/ureg/login.seam` — UJP e-services.
- `https://etax.ujp.gov.mk/` — reference script includes this origin; confirm its current role before enabling.

Secondary scope: Cadastre, Central Registry, public procurement, and other Macedonian sites, each via separately tested institution profiles. These are not certified integrations yet. Support KIBSTrust and Makedonski Telekom first; allow additional issuers and hardware without changing core code. Use the national trusted list to establish current providers, not an assumed permanent two-provider list.

User flow: obtain one MKSign package → run → select language (MK/EN) → plug in token or select certificate file → automatic detection/setup → choose portal → use normal portal workflow → review/authorize signature → receive/download result → close. Subsequent launches reuse verified components and configuration, without rerunning installation.

P1.9 uses one native browser window with reversible Application and Browser chrome,
plus a separate trusted Settings window. Presentation does not grant portal
execution rights. See [P1.9 native integration](NPAPI-NATIVE-P19.md).

### P1.8 clarification: installed middleware ownership

For the legacy browser path, MKSign supplies the pinned browser and Java
runtime. The operator installs and maintains compatible token drivers and
middleware independently. MKSign reports read-only diagnostics; it does not
install, update, replace or reconfigure provider middleware. The original
institution applet performs signing using the installed provider. Do not
develop a separate provider-specific signer without demonstrated need and
explicit scope approval. Reader/card presence and a matching PE architecture
do not establish certificate accessibility or signing compatibility. This
clarifies the legacy browser path; it does not certify other backends.

## 2. Hard constraints and measurable targets

| ID | Requirement |
|---|---|
| R01 | MUST support Windows x86-64 and Linux x86-64 as first-class targets; Windows 11 supported releases first, Ubuntu 24.04 LTS and a supported Fedora release for Linux validation. ARM and 32-bit host OS are out of initial scope. |
| R02 | MUST be one user-facing application/package per OS; no separate browser/Java installation, no Docker Desktop, hypervisor, full guest OS, mandatory background server or cloud account. |
| R03 | MUST keep runtime, browser profiles and user-installed components private to MKSign; no global Java security/update changes, IE trust zones, system trust-store edits, DLL renames or replacements. |
| R04 | MUST prefer zero admin/root operations. Standard OS smart-card services and drivers may be used. When a specific device cannot work without system middleware, report this clearly and offer a separately consented, verified vendor installation only as an exception. Never claim strict portability for that profile. |
| R05 | MUST support pinned Oracle Java 8 x86 legacy runtime candidates at update 291 or below, as explicitly permitted by the owner. Windows baseline 8u291; Linux NPAPI baseline 8u261 and 8u251. Prefer the newest verified compatible candidate within that ceiling, not an automatic downgrade. The ceiling applies to legacy portal compatibility, not modern native signer or standalone modern runtime development. Never impose an obsolete JRE globally. |
| R06 | MUST support USB/smart-card credentials and password-protected PKCS#12 files (.pfx/.p12) in the core. Portal support is conditional on acceptance by the institution. Public-only CRT/CER cannot sign. Windows certificate-store and remote-signing adapters are later capabilities, not promises. |
| R07 | MUST keep signing local and user-authorized; no private-key extraction from hardware, automatic PIN replay, silent signature, telemetry by default, or hidden remote processing. |
| R08 | MUST have verifiable runtime isolation and network restrictions for obsolete components before enabling real credential use. No unrestricted browsing in legacy mode. |
| R09 | MUST provide MK/EN UI, accessible setup, diagnostics, repair, update and removal of app-owned data. |
| R10 | MUST treat licensing, package provenance, and issuer trust as release gates. Do not redistribute proprietary binaries until permitted. |
| R11 | MUST preserve normal workstation browser, Java, certificate store, middleware and existing signing software. |

Engineering budgets (targets, not measured claims): launcher under 30 MB excluding engines; typical selected component download 150–300 MB; installed footprint under 1 GB; peak combined steady signing session RSS target under 700 MB, cold launch of installed launcher under 5 s on a reference 4-core/8 GB x86-64 workstation. Measure wall time, RSS, download and disk usage on both OSes; record hardware. A runtime requiring more is a documented exception, not a reason to install a VM. Components should be fetched once on demand to minimize size. An authorized offline package is optional.

## 3. Evidence from supplied reference package (do not execute on host)

Owner inputs, to be supplied to the coding agent separately (not included in this MD and not to be committed to public Git):

| Input | SHA-256 of supplied bytes |
|---|---|
| `UJP - Token - WIN 11.zip` | `3c6b543ba2752d4c42d71d373edc074466fcf27536ebbcc2490a62e0b841a5c9` |
| `UJP-eTax-Token-Setup.exe` | `1873d4daf6e6e0d16a5680dafd8c0c99f5d58e3762b336bf4c77e5382a42dd62` |

The ZIP script was reread and the DLL inspected statically. The EXE is a PE32 NSIS self-extracting installer; earlier discovery reported a more elaborate script, including x64 Java, logs and extra cleanup, but its contents were not freshly extracted for this handoff. Re-extract and record differences in P0. Neither installer has been executed or certified safe here. The owner describes these as working workarounds, not proof that every token or portal works.

ZIP contains `SETUP.bat`, `README.txt`, `files/Setup-UJP.ps1`, `files/IE-UJP.vbs`, `files/IDPrimePKCS11.dll`, `files/installers/` and `files/certs/`. Relevant artifact hashes (provenance only; not authorization to execute or trust):

| File | SHA-256 |
|---|---|
| Setup-UJP.ps1 | `badfac9d014ca8df19ff5a27656795e1c0740046f2affaadf7103b2c9acbb10c` |
| IDGo800_PKCS11_Library_x64.msi | `ad2c6efd0d6549b8f2de6b6827cd0a7991323a79bce7d8e64088dd8f985a2814` |
| KIBSTrust-SAC-x64-10_9-R1.msi | `9f985db555564f9e6c6806b366c825a238b3a9caf782b6605eb02d53d6e7b6b7` |
| jre-8u291-windows-i586.exe | `f3a7f2eac531fd9e783ac8f956f677a9efc8d540c29bc2a2fa323cc2ed13b4f8` |
| IDPrimePKCS11.dll | `01d3b6387eed114deb223f74f056c6c528e90d3620bdacbb5242b6ae425579cf` |
| rootg2.crt | `cf43bb8bbda7d9c8e373fbcd15a32fe9ed66d555b80efc4c247e43ea58b54245` |
| KIBSTrustIssuingQsigCAG3.crt | `7c3d36861c9a36c4ab2c131840e7d0e7f8ef7660c60b04dfec180beb3ca4839d` |
| KIBSTrustIssuingQsealCAG3.crt | `730e57a17538665cf1060bb509e465ce7665785aaabc36f2fcfee0f4f49b0855` |

### 3.1 Observed legacy configuration and replacement strategy

| Script behavior | MKSign action |
|---|---|
| Installs SAC 10.9-R1 x64 and IDGo800 x64 MSI | Prefer OpenSC via standard OS PC/SC; use compatible vendor middleware only if needed. Check architecture and dependencies independently. |
| Adds KIBS root G2, issuing Qsig G3 and Qseal G3 to Windows stores | Independently verify authoritative CA certificates; use scoped trust material only. |
| Accepts any installed x86 Java 8, else installs bundled 8u291 | Isolated, pinned component manifest; version and architecture tested explicitly. |
| Disables Java updates in HKLM | Never reproduce. Manage private components through signed updates. |
| Writes `%WINDIR%/Sun/Java/Deployment` settings and exceptions for etax-fl and etax | Use private Java deployment configuration, narrowly scoped origins and verified applet signers. |
| Enables browser keystore use, disables JRE expiration check | Determine if keystore needed; preserve trust and revocation checks; no blanket warning suppression. |
| Renames x64 `C:\Program Files\Gemalto\Classic Client\BIN\gclib.dll` | Never touch vendor files. Confirm whether applet actually uses hardcoded paths; use an audited app-local solution or adapter. |
| Copies x86 DLL to `C:\gemalto\IDPrimePKCS11.dll` | App-local module, selected by profile; if hardcoded path cannot be resolved safely, block that route and develop adapter. |
| Adds etax origins to IE Trusted Sites and disables Enhanced Protected Mode | Do not reproduce; use restricted private browser. |
| Uses SysWOW64 wscript + InternetExplorer.Application COM | Reference-only behavior, not runtime dependency of MKSign. |
| README advises Qsig rather than company seal | Display credential roles; select only a portal-approved certificate policy/key usage, not merely a string label. |

`objdump -p` confirms the supplied DLL is `pei-i386` and exports forwarders such as `eToken.C_CloseSession_IDPrime`. It is not a standalone cryptographic provider. Its underlying eToken implementation must exist for the reference module to work. Do not assume an extracted MSI provides a working portable stack or that a DLL copied from a workstation is authentic. Validate vendor signatures and dependencies. The two alleged hardcoded applet paths are comments in the script, not yet confirmed by JAR analysis.

## 4. External research and constraints (verified 2026-11-25)

1. UJP announced a second signing method independent of Java/browser on 2025-10-22. Investigate its actual supported workflow, protocol and licensing first; do not assume it supports all transactions or Linux. Source: https://ujp.gov.mk/%3B133305/javnost/soopstenija/pogledni/1159?print=1
2. KIBS official driver catalog lists SafeNet 5110 CC SAC 10.9-R1/10.8-R6/10.8-R2 x86/x64; Gemalto IDPrime .NET/MD minidrivers and PKCS#11; Classic Client 6.3. Some are unsupported. https://www.kibstrust.com/softver-drajveri.nspx and https://kibstrust.mk/mk-MK/softver-drajveri . Production CA repository: https://www.kibstrust.com/produkciski-serifikati.nspx (verify current links).
3. Telekom legacy repository lists Gemalto.NET (including UJP/Cadastre instructions), iKey 2032 and Gemalto Java. https://ca.telekom.mk/UpatstvaLegacy.htm ; current signing documentation candidates https://ca.telekom.mk/UpatstvaQCQS.htm and https://ca.telekom.mk/UpatstvaQCAdS.htm ; commercial page https://www.telekom.mk/digitalni-sertifikati returned HTTP 502 during this check. Use the CA repository and recheck the current commercial offering before release.
4. National trust list: https://trusteid.mdt.gov.mk/trustedlist/ — verify authenticity and freshness of signed list, do not automatically trust a fetched file.
5. Pale Moon supports NPAPI and has official Windows x86 portable builds. Official 32-bit Linux binaries are discontinued. https://www.palemoon.org/technical.shtml ; https://www.palemoon.org/systemrequirements.shtml ; https://www.palemoon.org/download.shtml ; distribution restrictions https://www.palemoon.org/contributed-builds.shtml . Do not assume the Windows browser works on Linux.
6. Oracle stopped including the browser-facing NPAPI plugin on Linux, Solaris and macOS starting with 8u271. Therefore Linux JRE 8u291 alone cannot provide the reference browser plugin. https://www.oracle.com/java/technologies/javase/8u271-relnotes.html . Oracle also warns of glibc incompatibilities with manual legacy Linux plugin registration: https://docs.oracle.com/javase/8/docs/technotes/guides/install/linux_plugin.html . Owner explicitly permits 8u251 x86 and other legacy releases at or below 8u291. Test Linux 8u261 first, then 8u251; both predate plugin removal and have official x86 archives (85.99 MB and 84.22 MB respectively). Verify actual `lib/i386/libnpjp2.so`, ELF class, browser discovery and glibc dependencies. Linux 8u291 and 8u281 are not NPAPI candidates. Oracle archive: https://www.oracle.com/java/technologies/javase/javase8u211-later-archive-downloads.html . Linux can therefore use a native private historical NPAPI stack if proven; it need not start with a custom applet emulator.
7. Oracle Java 8 redistribution restrictions: https://www.oracle.com/java/technologies/javase/jre8-readme.html . Check actual applicable license/use rights for each artifact. OpenJDK does not automatically include Oracle's plugin; do not claim otherwise.
8. OpenSC supports many smart cards, but not every SafeNet variant: https://github.com/OpenSC/OpenSC/wiki/SafeNet-cards ; https://github.com/OpenSC/OpenSC/releases ; https://github.com/OpenSC/OpenSC/wiki/Overview . PC/SC and reader dependencies: https://github.com/OpenSC/OpenSC/wiki/Smart-card-readers-%28Linux-and-Mac-OS-X%29 . Use pinned version tested on exact physical device/ATR; verify actual signing, not just discovery.
9. Windows AppContainer capabilities and constraints: https://learn.microsoft.com/en-us/windows/win32/secauthz/implementing-an-appcontainer ; MSIX packaging is not necessarily AppContainer isolation: https://learn.microsoft.com/en-us/windows/msix/msix-containerization-overview .

No live authenticated portal signing has been observed in this handoff. These are design inputs and discovery leads, not evidence of complete support. Record source URL, date, version, checksums and evidence in repository manifests rather than using unpinned downloads.

## 5. Selected architecture

Shared Rust workspace, Slint GUI, OS adapters behind interfaces, independent signing broker process, institution-specific integration adapters and optional verified private runtime components. No mandatory external infrastructure. Use stable Rust, pin toolchain and crates in `rust-toolchain.toml` and `Cargo.lock`; select current compatible versions during implementation and document exact versions. Build native targets on native CI runners. Do not hand-write crypto primitives.

```mermaid
flowchart TD
    GUI[MKSign GUI and session controller] --> PR[Signed profile registry and resolver]
    GUI --> RUN[Browser/runtime supervisor]
    RUN --> MOD[Modern browser or supported signer adapter]
    RUN --> LEG[Private legacy browser or Java worker]
    MOD --> AD[Institution adapter]
    LEG --> AD
    AD --> IPC[Restricted authenticated IPC]
    IPC --> BROKER[Trusted credential broker]
    BROKER --> WORK[Architecture-matched PKCS11 worker]
    WORK --> SC[OpenSC or vendor module]
    SC --> PCSC[OS PC/SC reader and token]
    BROKER --> PFX[Local PKCS12 provider]
    BROKER --> CNG[Optional Windows CNG adapter]
    RUN --> NET[Enforced origin/network policy]
```

For a legacy NPAPI applet that calls a vendor library directly, this ideal broker boundary is not automatic. Use an explicit audited adapter or restricted forwarding module only when its exact ABI is established. If direct legacy token access cannot enforce signing authorization or isolate sensitive data, label the route unsafe and do not ship it as a production profile.

### 5.1 Backend priority and decision tree (per institution + OS + credential)

Try in this order, stop at first fully validated route. Never silently select an experimental or weaker route.

| Priority | Route | Condition |
|---|---|---|
| 1 | Official modern signer through documented integration or current browser | Institution supports it, meets packaging/security goals and required workflow verified. If it requires a separate install, record exception and pursue a no-install path. Do not intercept undocumented local services as if they were public APIs. |
| 2 | Modern browser with MKSign institution adapter + native signing broker | Protocol and signature envelope are understood and integration permitted; test byte/semantic compatibility against authorized reference. Preferred permanent solution on both OSes. |
| 3 | Modern browser + isolated standalone Java worker | Original Java business logic required; applet lifecycle/LiveConnect/session calls reproduced narrowly, native libraries brokered, no global plugin registration. Test a current compatible OpenJDK build first. |
| 4 | Windows private NPAPI compatibility backend | Windows-only proof: official Pale Moon x86 portable candidate + private compatible Java x86 plugin; test reference 8u291 first; test lower pinned versions only for a demonstrated compatibility reason. Firefox ESR 52.9 x86 only as quarantined diagnostic fallback. Do not ship unsupported Firefox without explicit risk approval and security gate. |
| 5 | Linux private applet compatibility backend | Parallel early proof: private Oracle JRE 8u261 x86 then 8u251 x86, with Firefox ESR 52.9.0 i686 as a diagnostic baseline; investigate maintained Pale Moon source build if viable, or 64-bit Linux NPAPI stack if the applet and middleware permit. IcedTea-Web only if independently proven. Matching CPU architecture, glibc/X11 dependencies and JavaScript interoperability must be demonstrated. Do not assume current IcedTea-Web supports applets. |
| 6 | Unsupported | Report exactly what failed, provide diagnostics. No automatic VM, Wine, container or security bypass. |

On Windows, Edge IE mode may help characterize the reference behavior in the lab but is not the chosen self-contained runtime. Linux containerization is an optional later packaging/isolation experiment only; it must not introduce Docker as a prerequisite. A Windows DLL is not a Linux shared object. Do not pretend otherwise through a filename alias.

### 5.2 Cross-platform approach

The core remains identical. Compile native x86-64 launcher and broker; on Windows add x86 worker if needed for a specific 32-bit PKCS#11 module or Java integration. Pointer sizes, structure layouts, calling conventions, handles, errors and memory lifetimes must be handled in the matching worker. IPC uses typed serialized messages, never raw pointers or native handles across ABI boundaries. Linux launcher and broker are x86-64; initial legacy experiment explicitly uses x86 browser + x86 JRE + x86 PKCS#11 module (or matching broker proxy). Test a 64-bit route subsequently if the applet and middleware permit. Keep multilib dependencies app-local where technically and legally feasible; a supported host kernel and OS smart-card facilities are prerequisites. Do not replace host glibc or set global LD_LIBRARY_PATH. Native UI and broker never require an obsolete runtime to start.

Modern WebView candidate: WebView2 on Windows, WebKitGTK on Linux. These are **optional** if preinstalled and compatible; they cannot satisfy a universal self-contained requirement by assumption. If a consistent modern embedded engine is necessary, evaluate licensed app-local CEF or equivalent and measure size. A private portable browser process is acceptable for MVP if launched and managed by MKSign as one user experience. Do not embed an external browser window using fragile hacks merely for visual unity. All required runtime binaries must be app-owned or approved OS prerequisites.

## 6. Repository and module contracts

```text
mksign/
  Cargo.toml
  Cargo.lock
  rust-toolchain.toml
  README.md
  AGENTS.md
  crates/
    mksign-core/          # domain types, state machine, resolver
    mksign-gui/           # Slint UI and localization
    mksign-cli/           # automation and diagnostics
    mksign-platform/      # Windows/Linux paths, process, PC/SC, isolation
    mksign-runtime/       # runtime supervisor, artifact manager, session lifecycle
    mksign-broker/        # trusted signing broker executable
    mksign-pkcs11-worker/ # architecture-matched native worker executable
    mksign-adapters/      # institution adapters, Java/modern integration
  profiles/
    schemas/
    hardware/
    providers/
    institutions/
    components/
  tests/fixtures/         # synthetic public data ONLY
  tests/integration/
  tools/discovery/
  packaging/windows/
  packaging/linux/
  docs/
    IMPLEMENTATION.md
    ADR/
    EVIDENCE.md
    COMPATIBILITY.md
    THREAT-MODEL.md
    HANDOFF.md
    THIRD-PARTY.md
  .github/workflows/      # portable CI; adapt to Git/Gitea Actions as needed
```

Define types and tests before platform-specific implementations:

- `HardwareProbe`: reader enumeration, VID/PID when available, ATR, hotplug, architecture/environment readiness; no PIN requests.
- `CredentialProvider`: `discover`, `list_certificates`, `get_capabilities`, `open_session`, `sign`, `close_session`. Certificate discovery may require explicit consent if login needed. No key export API for hardware.
- `InstitutionAdapter`: `probe`, `open_session`, `prepare_signing_request`, `encode_signature_response`, `close_session`. No generic signing endpoint exposed to websites. Unknown protocol returns explicit unsupported error.
- `RuntimeBackend`: `check`, `prepare`, `launch`, `health`, `terminate`, `cleanup`. Launch only with validated profile and sandbox.
- `IsolationBackend`: `check_capabilities`, `create_policy`, `launch_restricted`, `verify_enforcement`, `destroy`. Never equate a restricted working directory with isolation.
- `ComponentStore`: `resolve`, `verify_manifest`, `fetch_or_import`, `verify_artifact`, `stage`, `activate`, `rollback`, `remove`. Atomic changes; no arbitrary profile-supplied commands.
- `SigningBroker`: sole trusted authority for session permissions and supported operations. Binds explicit authorization to exact credential, institution, request digest and session; one-time permit and expiration. Do not claim a raw digest is a human-readable document.

Stable CLI (implement with clap or equivalent; JSON output for automation, redact by default):

```text
mksign --version
mksign doctor --json
mksign tokens list --json
mksign profiles list --json
mksign profiles validate
mksign components verify --json
mksign components import --manifest <approved-manifest> --file <path>
mksign self-test --provider <id> --credential <opaque-id>
mksign portal check --id <institution-id> --json
mksign portal launch --id <institution-id>
mksign diagnostics export --output <path>
mksign repair
mksign reset --app-data-only
```

`self-test` hardware action requires user confirmation and interactive trusted PIN entry if needed. Do not accept PIN/password on command line, env var, or untrusted IPC. `portal check` never submits a form. Reserve exit codes: 0 success, 2 invalid arguments, 10 unsupported, 11 missing prerequisite, 12 integrity failure, 13 isolation failure, 14 credential unavailable, 15 user canceled, 16 signing/verification failure, 17 portal failure, 18 not implemented. Map structured errors to MK/EN UI and exact remediation. No success placeholders.

## 7. Profiles, detection and deterministic resolution

Use versioned JSON validated by JSON Schema; reject unknown security-critical fields. Three independent identity dimensions: hardware, issuer, institution. Never infer issuer from USB brand. Match hardware by exact ATR/VID/PID/verified model, issuer by authenticated chain, policy OIDs and trust-list metadata (not CN string alone). Include explicit unknown device support via owner-approved local PKCS#11 module, architecture/provenance check and isolated probe.

Each profile contains schema version, ID, revision, status, evidence refs, supported OS/arch, required components, capability predicates and failure reasons. Status enum: `candidate`, `fixture_verified`, `hardware_verified`, `portal_verified`, `released`, `retired`. Status is per combination, not per whole vendor. `released` additionally requires security, portability and licensing gates. Unsigned development profiles can be loaded only in explicit development mode with synthetic credentials, not for real signing.

Illustrative institution profile (candidate; empty allowlists fail closed):

```json
{
  "schema_version": 1,
  "id": "ujp-etax",
  "revision": 1,
  "status": "candidate",
  "entry_url": "https://etax-fl.ujp.gov.mk/",
  "ui_origins": ["https://etax-fl.ujp.gov.mk"],
  "dependency_origins": [],
  "backend_candidates": ["official-modern", "native-adapter", "java-worker", "windows-npapi", "linux-npapi"],
  "credential_candidates": ["pkcs11", "pkcs12"],
  "signature_format": null,
  "applet_signer_fingerprints": [],
  "evidence": []
}
```

`null` and empty fields above are missing evidence, not wildcards. No real signing until verified signature format, required dependency origins, applet identity where applicable and adapter capabilities are specified. Include redirects, ports, revocation and timestamp authorities only when independently verified; distinguish browsing origins from non-browsable dependency endpoints. Validate TLS normally; no blanket accept-any-certificate or weakened cipher policy. If server TLS cannot be validated, mark blocked.

Hardware profile records exact identifiers, architecture-specific libraries, module hashes, component IDs, expected mechanisms, known conflicts and OS requirements. Issuer profile records trust anchor fingerprints over DER, intermediate cert fingerprints, policy OIDs, signing/seal distinction, chain-building/revocation rules and update policy. Package manifest records canonical source URL, version, architecture, bytes, SHA-256, vendor signature expectation, license/distribution mode, extraction manifest and dependencies.

Resolution algorithm: validate manifests → probe OS and capabilities → match requested portal → discover reader/card → choose compatible hardware profile → list certs and match issuer/role → rank verified routes by section 5.1 → select least-privileged compatible candidate → show plan → acquire and verify dependencies → test runtime/isolation → self-test with consent → launch. On ambiguous identity, ask user to choose; never guess signing key. No automatic downgrade after integrity/security failure.

## 8. Credential implementation and scope

Use established PKCS#11 library bindings and OpenSC binaries, version-pinned after actual testing. First probe existing PC/SC; Windows uses WinSCard and Linux pcsc-lite/CCID as available. Linux reader access may need OS service, device permissions or distro packages; a single AppImage cannot promise access on every minimal system. Report missing prerequisites and ask for explicit approval before any privileged operation. Do not run the entire GUI elevated.

| Candidate hardware family | Preferred provider route | Alternative |
|---|---|---|
| SafeNet eToken 5110 CC / 5110+ variants | OpenSC exact ATR/model check | SAC vendor module |
| Gemalto IDPrime MD variants | OpenSC | IDGo/IDPrime/vendor module |
| Gemalto.NET | OpenSC investigation | Telekom/KIBS compatible vendor module |
| Gemalto Java PKI | OpenSC investigation | Classic Client candidate |
| SafeNet iKey 2032 | OpenSC/PCSC investigation, no assumed support | Verified vendor middleware |
| Other PKCS#11 hardware | Isolated verified module | Explicit unsupported status |
| PKCS#12 file | Existing crypto library, encrypted source | Institution-specific adapter |

Validate certificate validity, chain, certificate policy, key usage, matching private key and actual device mechanisms. Show personal signing vs organization seal clearly. On PIN error stop immediately; no automatic retries; expose token status safely if available; do not unblock, initialize, modify PIN or import/delete objects. Handle unplug and concurrent use. PKCS#12: decrypt in trusted process only with interactive password, reject public-only, malformed or missing key, no persistent decrypted file, no automatic export from token. Use synthetic certificates and SoftHSM2 in CI; never present these as qualified or real provider certificates.

### 8.1 PKCS#11 compatibility module (conditional, not first milestone)

Only implement if P0 demonstrates an actual need. Prefer established PKCS#11 proxy/broker code after license and threat review. Determine exact functions, mechanisms and ABI required by original applet; forward only supported operations, return proper `CKR_*` for unsupported calls, preserve session semantics and multipart operations. Test `C_GetFunctionList` and requested version, initialization/finalization, slot enumeration, object templates, attribute retrieval, mechanism lists, session/login, find, sign init/sign, buffer length queries, concurrency, cancellation and device removal. No fake success, fake token attributes, bypass of user presence or token PIN policy. Reject object creation/destruction, key extraction, raw token operations and unrelated mechanisms unless separately justified and approved. Never implement algorithms from scratch. If hardcoded absolute DLL paths are confirmed and cannot be configured, prefer replacing the browser integration with a narrowly scoped compatible adapter instead of system DLL injection, global path changes or filesystem hooks. Any app-local virtualization proposal requires an ADR and isolation testing first.

## 9. Security model and package lifecycle

Treat institutional page code, applets, native modules, browser, downloaded data and profile updates as potentially hostile. Trusted boundary: launcher/controller, policy enforcement, broker, trusted confirmation UI and verified OS facilities. Legacy code should not see arbitrary host files, other credentials, environment secrets or unrestricted network. Do not load native modules into the GUI/broker process; supervise disposable worker processes with narrowly scoped access.

Windows: investigate AppContainer/restricted process with ACLed app data and explicitly enforced outbound restrictions; a Job Object alone is only lifecycle control. Linux: investigate user/mount/PID/network namespaces using bubblewrap or equivalent, seccomp where compatible, isolated display (Wayland or nested X server as needed); broad X11 or PC/SC socket sharing can defeat isolation. AppImage is distribution, not isolation. Check platform capabilities at runtime; production legacy mode must refuse to launch if required controls unavailable. Prefer private named pipes/Unix domain sockets with peer identity, restrictive ACLs, session-bound capabilities, protocol limits, replay protection and timeouts. No unauthenticated localhost server or LAN listener. Restrict egress via actual OS isolation and controlled proxy with direct connections blocked, validated destinations/redirects and DNS/IP handling; browser address-bar allowlist is not a security boundary. Do not intercept TLS or install a private MITM root.

Broker must display requesting institution, selected certificate and document/transaction information if available and verified, and require explicit user consent for each signature or clearly enumerated batch. Bind approval to exact bytes/digest, mechanism and recipient session. If only a digest is available and user cannot meaningfully review what will be signed, report that limitation; production use requires an approved, trustworthy portal-specific review flow. Never permit unrestricted arbitrary signing from an applet. Token private key remains on token; even non-exportable keys can be misused while attached. No PIN logging, retention, auto-entry, clipboard transfer or retry. Use secure input and minimize lifetime; avoid crash dumps/core dumps of sensitive processes where possible. Clean up session credentials on exit or crash.

App-level trust anchors are separate from web TLS roots. Obtain authoritative CA fingerprints independently; verify chain and revocation, differentiate unknown/offline/revoked; fail closed by default for required checks, never silently ignore. No global trust changes. Keep Java/app exceptions limited and signer-validated; never disable Java security globally or accept unsigned applets indiscriminately. Use no arbitrary JAR/class modification or institution protocol changes without permission and evidence.

Component acquisition: TLS downloads to staging → check signed manifest rooted in an app-pinned project release public key → check SHA-256, sizes, publisher signatures/expected identity where available → safe archive extraction (reject path traversal, links and unexpected executables) → verify architecture and dependency closure → atomic activation. User-imported vendor files must satisfy same policy. Pin approved versions, expiry and anti-rollback rules; rollback only to previously approved non-revoked component. No `curl | sh`, silent MSI install or self-update based on untrusted metadata. Development signing keys must not ship as release keys. Track licensing/SBOM/notices, hashes and source URLs. Do not put Oracle JRE, SAC, IDGo or private applets in Git or redistributable artifacts without authorization. One bootstrap package may retrieve authorized components on first run; offline bundles only if rights permit. If unavailable, give local import instructions, not a fabricated download link.

Paths: Windows `%LOCALAPPDATA%/MKSign/`; Linux XDG data/config/cache paths (`~/.local/share/mksign`, `~/.config/mksign`, `~/.cache/mksign` defaults). Use restrictive permissions, per-session temp paths, atomic files; separate immutable components, profile cache, session state and logs. Never store PINs, passwords, signed payloads, session cookies, identifiers or personal cert data in normal logs. Diagnostic exports opt-in with preview/redaction; use opaque IDs and error codes. No automatic uploads. Reset/uninstall deletes only app-owned data after user confirmation and never deletes original PFX or vendor software. Use explicit file picker and controlled input/output transfer; no shared home-directory mount. A crash must trigger cleanup/recovery without harming existing host software.


## 10. Deterministic runtime compatibility matrix

Test Windows and Linux in parallel at P1 rather than postpone Linux until the application is complete. Use archive distributions, not Java installers, for private runtime tests. Start with synthetic applets and fake signing credentials; production endpoints only after controlled security and authorization gates. Every row below starts `UNTESTED`.

| ID | Host | Browser candidate | Java candidate | Purpose |
|---|---|---|---|---|
| W1 | Windows x64 | Pale Moon portable x86 | Oracle 8u291 x86 | Primary legacy candidate |
| W2 | Windows x64 | Firefox ESR 52.9.0 x86 | Oracle 8u291 x86 | Diagnostic/reference only |
| W3 | Windows x64 | Same verified x86 browser | Oracle 8u261, then 8u251 x86 | Conditional lower-version compatibility |
| L1 | Linux x64 | Firefox ESR 52.9.0 i686 | Oracle 8u261 x86 | Initial native Linux proof, lab only |
| L2 | Linux x64 | Same browser | Oracle 8u251 x86 | Owner-approved cross-platform fallback |
| L3 | Linux x64 | Audited Pale Moon x86 build or validated x64 browser | Matching 8u261/251 architecture | Better browser candidate if feasible |
| X1 | Both | Modern web engine | Standalone Java worker or native signer | Remove plugin dependency where possible |

If needed, add 8u241 and 8u202 as explicit last-resort candidates; further older versions require evidence and a decision record. On Windows 8u281/271 may be tested between 291 and 261 if useful. On Linux 8u271+ cannot be used as the Oracle NPAPI backend. No arbitrary user-selected executable or automatic downgrades. Pin exact full build, checksum, browser build, architecture, middleware version and profile revision, not just Java major/update number.

For every row record: artifact acquisition and license status; runtime version/architecture; native dependency closure (`ldd`/`readelf` on trusted binaries or PE inspection on Windows); plugin discovery; local signed synthetic applet start; JavaScript-to-Java and Java-to-JavaScript roundtrip; certificate enumeration; test signature and independent verification; portal launch and actual authorized acceptance where available; isolation controls; measured RAM/disk; clean-host changes. If any check fails, record exact stage, log excerpt (redacted), and next experiment. Do not require every candidate row to pass; require at least one verified route for each supported portal/credential/OS tuple.

Linux details: validate i686 execution support, dynamic loader, GTK/X11 dependencies and a private display; test Ubuntu and Fedora clean images, including a Wayland desktop. A private i686 userspace/runtime bundle may be required. Bundle only compatible redistributable libraries with notices and approved manifest. A distro-specific prerequisite may be documented but must not become a silent system installation. The browser/JVM must not be able to use broad PC/SC access directly in production; keep token operations in the trusted broker. Firefox ESR 52 is a diagnostic baseline, not a default production browser. Both old Java and NPAPI have known security risks.

## 11. UI behavior (not a mockup)

Use Slint with a responsive desktop layout and MK/EN translation resources. Default language from OS if available; explicit switch always present. No external browser UI during normal supported workflows unless a private browser window managed by MKSign is required. Never label mock hardware as connected.

| Screen | Required behavior |
|---|---|
| Home | Institution cards; installed/needs setup/unsupported/blocked status; active credential and expiration; launch only validated routes |
| Setup | Automatic OS and device detection; USB/card vs PFX selection; issuer detection or manual choice; show dependency plan and size; verify before activation; progress/cancel/retry |
| Credentials | Reader/card enumeration, multiple tokens and certificates, signing/seal role, validity, compatible routes; explicit selection; no token mutation |
| Portal | Actual institution site, clear origin, no general browsing, managed session lifecycle, explicit upload/download selection |
| Signing prompt | Trusted app UI distinct from portal content; institution, credential, transaction/document review, cancel/approve; secure PIN entry as required |
| Diagnostics | Separate runtime, hardware, local signature, portal and security results; readable remediation; export redacted report with preview |
| Settings | Language, component status, verified profile updates, repair, clear session, remove app data; no unsafe global switches |

Setup state machine: `New -> Probing -> PlanReady -> AwaitingConsent -> Acquiring -> Verifying -> Configuring -> Testing -> LocalReady -> PortalVerified` with `Blocked`, `Failed`, `Canceled` terminal/retry states. `LocalReady` does not mean institution acceptance. On restart recover atomic component transaction and discard abandoned sensitive session state. Session state: `Idle -> Preparing -> BrowserReady -> AwaitingUser -> Authorized -> Signing -> Result -> Closing -> Idle`; on cancel/failure revoke capabilities, close token session, kill controlled processes, clean temporary files. No UI freeze during device probing or download. Never retry a signing request automatically.

## 12. Implementation phases and mandatory gates

Do not build every feature simultaneously. P0/P1 determine the fastest actual signing path; shared core and CLI may proceed while owner-side evidence is pending. Prefer the shortest validated route over speculative comprehensive middleware.

| Phase | Work | Exit gate |
|---|---|---|
| P0 — discovery | Static extraction of owner archives; inspect signatures, DLL imports/exports and MSI payloads; fetch official documentation; inspect public portal HTML, JS, JARs and modern signer references where authorized; record applet class, parameters, JS calls, native paths, formats and trust/dependency origins; no private traffic dumps | `docs/EVIDENCE.md`, versioned discovery output, candidate matrix and explicit unresolved facts. No invented protocol. |
| P1 — runtime proof | Build tiny native launcher/CLI and private component loader; test W1/W2 and L1/L2 with a synthetic applet, isolated runtime dirs and local JS roundtrip; investigate modern UJP path in parallel | Reproducible launch on clean Windows and Linux or precise blockers; report plugin and ABI observations; no system-wide Java/browser changes |
| P2 — credential proof | Implement PC/SC probe, PKCS#12 provider, architecture-matched PKCS#11 worker, OpenSC/SoftHSM tests, owner hardware checks for KIBS and Telekom | Independently verified local signature using synthetic credentials on both OSes; physical token results separately tracked; no unsupported token success labels |
| P3 — first real portal vertical slice | Implement only the best evidence-backed institution route; use broker and OS isolation; test UJP e-Tax first, then second UJP portal; add scoped trust and verified dependencies | Real authorized portal acceptance for first tuple, with reproducible evidence, no uncontrolled direct signing, no global changes |
| P4 — product integration | Complete GUI wizard, resolver, package verification, setup/repair, session supervisor, MK/EN and diagnostics; implement second validated portal route | Fresh install, detect, select, launch, sign, clean up from UI on tested host; no CLI/manual runtime configuration for supported profiles |
| P5 — cross-platform and token coverage | Extend same vertical slice to Linux and other issuer/model combinations; test Ubuntu and Fedora; PKCS#12 portal support only when accepted | Minimum release matrix below; publish exact unsupported/conditional tuples |
| P6 — distribution | Native signed Windows package and Linux AppImage, dependency licensing, reproducible build instructions, SBOM, signed manifests, update/rollback, security regression | Release gates pass; owner approves publication; no proprietary payload redistribution without permission |
| P7 — expansion | Additional institutions, newer hardware and modern signing adapters, reduce NPAPI dependence | Each added tuple independently verified; no automatic expansion of trusted origins |

If an architecture fails (e.g., applet is Windows-only, NPAPI cannot run privately, or broker cannot safely mediate), make an ADR with logs, alternatives and a small next test. Do not add VM, Wine, mandatory Docker or global DLL replacements to make a gate green. Do not spend days writing a generic bridge if a supported institutional signer or small adapter solves the first vertical slice.

## 13. Test plan and release gates

### 13.1 Automated tests

- Schema rejection, deterministic resolver ranking, signature validation of manifests, anti-rollback, hash/size/architecture mismatch, archive path traversal, interrupted activation and recovery.
- Credential discovery with zero devices, multiple devices, unknown ATR, expired/revoked/wrong-purpose cert, mismatched key, malformed/password-protected PFX; use generated synthetic data.
- SoftHSM2 RSA and EC where supported; test mechanism selection, signature encoding, independent verification, length queries and invalid inputs. Do not assume all devices support EC or a specific mechanism.
- Broker: denied unapproved, expired, replayed, mismatched digest, wrong origin, wrong credential, wrong session, malformed IPC, concurrent operations; PIN failure/cancel and unplug never auto-retry.
- Runtime: private plugin discovery, synthetic applet lifecycle, local JS roundtrip, crash cleanup, no default browser/JRE changes; worker architecture checks and unavailable dependency diagnostics.
- Isolation: negative tests from legacy process against arbitrary home files, host certs, arbitrary USB/PCSC, LAN, arbitrary domain, direct network bypass, unauthorized IPC and unapproved signing. Prove intended site/dependency connectivity separately. Reject real credential use if isolation not enforced.
- Packaging: clean non-admin install and second launch; no hidden services; repair/update atomic rollback; removal touches app-owned files only; compare host state before/after. Test both Linux distributions, not just container compilation.
- UI: all setup states, localization keys, error visibility, consent, missing prerequisites, keyboard navigation and progress cancellation. No placeholder success statuses.

### 13.2 Minimum supported release matrix

For each cell record actual exact token model/ATR, issuer, certificate role, OS build, architecture, browser/runtime/module versions, method, evidence ID and result. `PASS` requires actual accepted signature on the specified portal; `LOCAL_PASS` means only local cryptography verified. `BLOCKED`, `UNTESTED`, `UNSUPPORTED` and `NOT_ACCEPTED_BY_PORTAL` must remain distinct. Mark `NOT_ACCEPTED_BY_PORTAL` only with evidence. Initial matrix:

| Host | Portal | KIBS USB | Telekom USB | PFX/P12 |
|---|---|---|---|---|
| Windows 11 x64 | e-Tax | Required | Required | Where accepted |
| Windows 11 x64 | e-services | Required | Required | Where accepted |
| Ubuntu 24.04 x64 | e-Tax | Required | Required | Where accepted |
| Ubuntu 24.04 x64 | e-services | Required | Required | Where accepted |
| Supported Fedora x64 | e-Tax | Required | Required | Where accepted |
| Supported Fedora x64 | e-services | Required | Required | Where accepted |

A limited technical preview may ship with synthetic-only or partial validated coverage and a clearly labeled scope; it must not be advertised as the complete product. Physical-token support is per tested model, not blanket issuer support. Test alternate hardware variants as they become available. The owner must authorize any legally meaningful signature or submission. Prefer test systems/nonbinding challenge or owner-observed legitimate transaction; never submit real tax declarations as automated tests.

### 13.3 Definition of done for production v1

All mandatory R01–R11 conditions satisfied for published scope; supported Windows/Linux combinations verified on actual workstations; cryptographic self-test and portal acceptance both evidenced; one user-facing package with no mandatory separate browser/Java/VM/Docker; any device-specific OS prerequisite explicitly disclosed; sandbox negative tests passed; no private credential data in logs; no unresolved critical security defect; legal distribution and supported runtime decision reviewed; repeatable build and checksum; documentation and owner approval. Budget misses documented with measurements. If strict portability is impossible for a token, mark profile conditional, not fully portable.

## 14. CI, Git and handoff rules

Use native Windows/Linux runners, `cargo fmt --all -- --check`, `cargo clippy --workspace --all-targets -- -D warnings`, `cargo test --workspace --locked`, and `cargo build --workspace --locked --release` (platform-specific exceptions documented). Pin tools, dependency checks and packaging versions; test x86 worker separately as needed. No production secrets in CI. Synthetic SoftHSM tests may use ephemeral test PINs only. Real token and authenticated portal tests are owner-controlled manual gates; never fake CI success.

Repository initial files: README with real build/run commands and support status; AGENTS.md pointing to this spec; docs/EVIDENCE.md; docs/COMPATIBILITY.md; docs/THREAT-MODEL.md; docs/HANDOFF.md; ADR directory; third-party notices. Git ignore all runtime archives, proprietary installers, tokens, PFX files, PINs, logs, private portal captures, local config, release keys and build outputs. Store source and small synthetic fixtures, not vendor payloads. Git/Gitea issue/PR tracking should stay lightweight: one critical-path task at a time, focused evidence and tests, no repetitive status-only work.

For each implementation handoff report:

1. Last commit SHA and branch, current phase/gate.
2. Implemented functionality and actual commands executed with results.
3. Evidence-backed compatibility matrix changes (including failed/untested rows).
4. Exact unresolved blockers, security/licensing deviations and owner input needed.
5. Next smallest executable task, command or experiment.

Do not mark an issue complete just because files compile. Avoid broad rewrites of working code without a specific demonstrated need. Preserve owner approval for protected credential operations, privileged changes, publishing and production deployment.

## 15. First coding-agent deliverable (execute, do not just plan)

Create a new repository from this spec. Implement and run a minimal vertical skeleton: GUI opens and lists real configured institution profiles with honest `UNTESTED` status; CLI doctor reports real platform capability; profile validation rejects missing/unsafe fields; package manager validates a local synthetic artifact and rejects tampering; synthetic PFX sign/verify works; local synthetic applet fixture and runtime probe scripts are available for both OSes. Start P0 discovery using supplied ZIP/EXE statically, and build a test plan/script for W1 and L1/L2 with private runtime files. Use real code, tests, and lockfiles, not a web dashboard or screenshots. Stub unavailable platform functionality only with explicit `NotImplemented` errors, a tracked gate and tests that confirm failure is honest. No proprietary binary downloads unless authorized and no credential operation without consent.

Suggested owner-side request after first pass: request exact token models/ATR and read-only discovery output, authorized Java archives if unavailable, plus a safe institution test workflow. Ask only for evidence blocking the next concrete test; independent work continues. Do not ask for PIN, PFX password, private key, portal password or private document in chat.

The owner will import the repository into Git/Gitea and may assign subsequent work to OpenClaw. This file is the canonical handoff. Copy it to `docs/IMPLEMENTATION.md`; do not silently relax requirements. Update `docs/HANDOFF.md` with actual progress and use it as continuation context.

## Application completion acceptance

Preserve the accepted Windows baseline (commit `667034a63af5b6a04961a7fd2123acb2896ea226`, executable SHA-256 `c79f97aea93f1700ecbf6e28fbf86ca1e1bb116ad6b9af7c7ebd5aede21a72d0`). Preserve the bundled runtimes, UJP adapter, registry rollback and native visual modes.

- Keep Application/Browser presentation independent from Default/Full navigation. Full browsing is opt-in and must never expose the Java plugin to arbitrary sites. Preserve institutional documents and sessions across presentation changes. Owner-approved RC8 adjustment: Full Browsing is a persisted startup scope, not a second live window. Changing between institutional and Full Browsing scope requires closing MKSign normally and launching again, after warning that institutional forms/authentication may be lost. Full Browsing launches only the Java-disabled browser with its existing persistent profile; full MKSign Settings are accessible after selecting institutional scope and restarting. Configured non-institutional shortcuts in default scope retain the existing isolated shortcut workflow.
- Provide atomic versioned settings and ordered editable HTTP(S) shortcuts with factory defaults, default selection and restart persistence. A shortcut must not grant Java privileges.
- Complete General, Websites, Java, Middleware, Troubleshooter and About with real results, bounded operations, MK/EN localization and consent before closing an active session.
- Keep rotating local session logs under `%LOCALAPPDATA%\MKSign\Logs` with ten sessions and a 100 MiB budget. Add crash recovery and local-only diagnostic ZIP export with explicit handling of secrets and personal data.
- Accept on Windows with actual browser interaction, restart persistence, independent Java/LiveConnect results, middleware detection, ZIP privacy checks and verified registry restoration. Do not authenticate or sign on the owner's behalf.

### Portable Windows token acceptance candidate

The default interactive institutional client is available to any non-elevated Windows user. No development account name, host name, special working directory, prior fixture marker or operator terminal consent is required for normal application startup. The read-only developer Java token probe also accepts any non-elevated user. Keep the existing payload pin, private Java and institutional origin policy, native security prompts, registry recovery and verification, and the separate production approval gate. This change enables owner-controlled compatibility testing only; it does not establish applet signer trust, OS-level containment or signing approval. The diagnostic-only guided fixture retains explicit consent because it can alter persistent per-user Java state.

### RC12 private startup compatibility exception

Owner requested direct double-click startup even on Windows with UAC disabled. RC11 restricted-child execution failed on the owner host with STATUS_DLL_INIT_FAILED (0xC0000142); the native runas trust-level workaround also did not satisfy RC10. Remove mandatory privilege conversion and elevation rejection from the private interactive compatibility candidate, and record the actual elevation status as a fixed local diagnostic event. Elevated launches inherit the existing token; they are not isolated or approved for production credential use. This exception is for non-sensitive compatibility/startup testing, not a relaxation of R08 or LIVE_JAVA_APPROVED. The standalone developer token probe retains its separate non-elevation check. No browser, Java, registry recovery, TLS or origin policy changes.

### RC13 institutional catalog integration (engineering candidate)

RC13 configures the accepted catalog agent against the session-staged Java
executable. Its selection evidence is correlated with the owned plugin and
child JVM. Institutional registry preparation is snapshot-only; it does not
disable the expiration check or clear cached native decisions.
`LIVE_JAVA_APPROVED` remains gated.

On development test environment, the disposable Registry32 roundtrip passed. The localhost
agent fixture passed Java Call and LiveConnect on Applet and Object pages
with private Java 8u291 x86 (plugin PID 8024, jp2launcher PID 6060), and
reported `CATALOG_AGENT_FIXTURE_PASS`. The owned job drained and its lock
released; peak package plus data was 511,429,895 bytes, below the 1 GB gate.
Previous localhost installed-Java coexistence was verified on the owner's
host; this RC13 regression ran on the development host.

No-argument institutional startup reached policy attestation and
`PAGE_SESSION_READY`. The staged deployment properties had no expiration
override. Both observed registry views matched before, during and after
startup. The session closed normally, restored the snapshot and removed
its staging directory. No applet was run in institutional mode and catalog
selection correctly remained unverified. Isolated Full Browsing verified
Java/plugins disabled and shut down normally without configuring the agent.
No live UJP navigation or signing was performed.

Institutional applet selection, real-token acceptance and signing remain
untested. Module observation is not OS containment. Runtime instrumentation
and redistribution licensing remain unresolved; this is not a production
release.
