# Third-party dependencies

Cargo resolves exact Rust crates in `Cargo.lock`. The preview uses Slint 1.13.1 and winit for desktop UI, OpenSSL for PKCS#12/signature checks, cryptoki for PKCS#11, libloading for native PC/SC access and ed25519-dalek for test-manifest verification. The vendored OpenSSL dependency is linked from the crate-provided source. Slint distribution requires selection of an applicable upstream license and compliance with its terms. No project license or release terms are inferred from this source handoff.

- [Slint licensing](https://slint.dev/pricing) and [upstream license options](https://github.com/slint-ui/slint/blob/v1.13.1/LICENSE.md).
- [OpenSSL licensing](https://www.openssl.org/source/license.html).
- [cryptoki source and licenses](https://github.com/parallaxsecond/rust-cryptoki).
- Embedded Noto Sans Regular and Bold are SIL OFL 1.1 fonts. The [font notice](../crates/mksign-gui/ui/fonts/NOTICE.txt) ships with staged packages.
- SoftHSM2, 7-Zip, osslsigncode, msitools and OpenJDK are external development or investigation tools. They are not embedded in the source export.

Before distributing binaries, generate and review dependency notices and an SBOM for the exact build and resolve all applicable terms. The historical Rust preview does not bundle those components. The private Windows compatibility executable carries Pale Moon and Oracle Java; vendor middleware and institutional applets are external. The catalog agent uses ASM 9.8 (BSD-3-Clause); review its notice obligations and Oracle instrumentation terms before distribution. Access to an owner-provided reference does not authorize redistribution or production use.
