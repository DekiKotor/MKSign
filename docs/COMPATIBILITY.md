# Compatibility

`LOCAL_PASS` identifies actual fixture cryptographic evidence. It carries no qualified-signature or portal coverage claim.

| Check | Debian 13 x86-64 workspace | Windows 11 x64 | Ubuntu 24.04 x64 | Fedora x64 |
|---|---|---|---|---|
| Rust preview | Built and tested | Native CI configured, untested | Native CI configured, untested | Untested |
| PKCS#12 generated RSA | LOCAL_PASS | Untested | Untested | Untested |
| SoftHSM2 generated RSA and P-256 | LOCAL_PASS | Untested | Untested | Untested |
| PC/SC reader enumeration | Probe ran, physical device unavailable | Untested | Untested | Untested |
| KIBSTrust physical USB and chain/policy | Untested | Untested | Untested | Untested |
| Telekom physical USB and chain/policy | Untested | Untested | Untested | Untested |

## Legacy candidate rows

| Row | Private runtime candidate | Artifact / execution evidence |
|---|---|---|
| W1 | Pale Moon x86 + Java 8u291 x86 | 8u291-b10 x86 archive reconstructed and NPAPI binary inspected. Pale Moon pin, Windows isolation and launch proof missing. |
| W2 | Firefox ESR 52.9.0 x86 + Java 8u291 x86 | Static x86 PE match verified with 8u291 and Firefox ESR 52.9.0. Diagnostic only. Windows isolation and browser launch still blocked. |
| W3 | Matching browser + Java 8u261/8u251 x86 | Candidate. Authorized artifacts and isolation proof missing. |
| L1 | Firefox ESR 52.9.0 i686 + Java 8u261 x86 | No approved archive pins or runtime observations. Namespace setup in the workspace returned `Operation not permitted`. |
| L2 | Firefox ESR 52.9.0 i686 + Java 8u251 x86 | Same blockers as L1. The synthetic ELF probe covers the version and ABI rules only. |
| L3 | Reviewed Pale Moon build or compatible x64 route | Candidate selection and evidence missing. |
| X1 | Modern official signer or modern browser + MKSign adapter | UJP notice is an investigation lead. Authenticated workflow, distribution and integration details unavailable. |

All live browser discovery, applet lifecycle, LiveConnect interop and legacy network/file negative tests are untested. The synthetic applet was compiled for Java 8, signed with a disposable fixture certificate and verified with OpenJDK 21 tools. No browser ran it. The self-signed fixture does not authorize changes to system trust.

The current development test environment host cannot execute L1/L2 safely: Bubblewrap is absent and its execution policy denies unprivileged user, mount and network namespace creation with `EPERM`. This is an isolation-prerequisite failure before browser launch, not Java plugin evidence. Use `python3 tools/discovery/isolation_probe.py` on a dedicated Linux lab VM before staging any historical runtime.

## Required release cells

| Host | Portal | KIBSTrust USB | Telekom USB | PKCS#12 |
|---|---|---|---|---|
| Windows 11 x64 | e-Tax | UNTESTED | UNTESTED | UNTESTED |
| Windows 11 x64 | e-services | UNTESTED | UNTESTED | UNTESTED |
| Ubuntu 24.04 x64 | e-Tax | UNTESTED | UNTESTED | UNTESTED |
| Ubuntu 24.04 x64 | e-services | UNTESTED | UNTESTED | UNTESTED |
| Supported Fedora x64 | e-Tax | UNTESTED | UNTESTED | UNTESTED |
| Supported Fedora x64 | e-services | UNTESTED | UNTESTED | UNTESTED |

Application launch is blocked for every cell. A first physical pass needs exact OS, token model/ATR, middleware architecture and version, cert role and owner-authorized portal evidence. No system middleware, trust roots or runtime installers were changed by the preview.

### Lab measurements

The Debian 13 x86-64 preview GUI was approximately 15.4 MB, and its first test AppImage was approximately 13.5 MB. The AppImage reached its X11 window in about 0.33 seconds in one Xvfb launch using AppImage extract-and-run mode. The lab supplied a process-local Fontconfig rule to select a TTF family because the workspace font configuration defaults to a WOFF2 family unsupported by the Slint font loader. The GUI includes Noto Sans for Cyrillic. FUSE, Wayland, standard workstation packaging, signing-session memory and Windows performance remain unmeasured.

## Second pass

L1/L2 now have a synthetic-only Linux session harness. Namespace setup on the implementation host failed at NETLINK_ROUTE with EPERM. The end-to-end Java callback remains UNTESTED. Public certificate inventory is an operator diagnostic requiring a trusted, architecture-matched OpenSC pkcs11-tool and a pinned module. Hardware signing stays blocked.
