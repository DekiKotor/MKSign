# MKSign NPAPI P1.5 compatibility baseline

**Windows compatibility baseline, not a production release or proof of portability.** Frozen inputs: Pale Moon 35.0.3 x86, complete Oracle Java 8u291 x86, and the P1.4 Go launcher with automatic UJP login compatibility adapter and diagnostics. P1.5 changes only the Java payload from P1.4. The previous Rust implementation remains in the repository.

## External artifact manifest

Artifacts are development inputs, not redistribution authorization. They are not stored in Git.

| Artifact | Location | SHA-256 |
|---|---|---|
[Internal environment reference omitted.]
| Appended P1.5 payload | Within the P1.5 executable | `f0f8fe3e5816ca4c6e9401a8a8353a5579ee4d91d7a7038f5e67bd11e28f4f37` |
| P1.5 package manifest | Adjacent `MKSign-NPAPI-P1.5-Java291.exe.json` | `3d2cb45f63892156095fc92cd6357113b8a455819415eaac42e94266906da06e` |
[Internal environment reference omitted.]
[Internal environment reference omitted.]
[Internal environment reference omitted.]
[Internal environment reference omitted.]

For packaging, verify the external hashes and correction archive checksums; extract only the original browser tree from the verified P1.4 appended payload, compare its files byte-for-byte, and use the full verified Java archive. Reject unsafe extraction paths and unexpected archive types. Use the original Windows x86 stub and the unchanged Python packager as described in [the build instructions](../npapi/README.md). Verify the resulting manifest, payload and executable hashes. The original P1.5 build was 118,030,461 bytes packaged plus 275,826,238 expanded, totaling 393,856,699 bytes before active data.

## Confirmed on Windows

- Automatic UJP login worked. The real signing applet initialized, started, and displayed the token-selection dropdown, PIN field, Refresh and Sign controls. **Physical token signing was not tested.**
- The synthetic fixture reported `FIXTURE_PASS`: private NPAPI, two private JVM instances, Java 1.8.0_291, Java call and LiveConnect all passed. Peak combined RAM was 256,909,312 bytes; peak package plus active data was 562,754,888 bytes. Evidence complete; no child processes remained. Limits are 1,000,000,000 bytes each for RAM and storage. These are fixture measurements, not a guarantee for arbitrary sessions.

## Discovery, trust, and portability

- System Java remained installed. 32-bit HKLM JavaSoft points to installed 8u291; CurrentVersion is 1.8 and BrowserJavaVersion is 11.291.2. MozillaPlugins points to the installed plugin. The enabled Java Web Start entry points to bundled `javaw.exe`; private deployment.config selects etax-specific properties. The expiration decision was `later`. No stale 8u513 paths were found in the inspected settings. A trace referenced the installed Java trust store. Installed-Java independence, mixed-runtime rejection and interrupted-session recovery remain unproven or unimplemented.
- An unauthenticated Windows HTTPS request returned HTTP 200 with no Windows TLS policy errors. Chain: etax-fl.ujp.gov.mk → Sectigo Public Server Authentication CA EV R36 → Sectigo Public Server Authentication Root R46. Leaf validity: 2026-01-13 through 2027-01-25 UTC. This does not explain or resolve Java's reported certificate validation failure.
- Cached Signer.jar: 4,260,788 bytes, 94 bytes above the previously reported size; SHA-256 `4faf42d84c0f03d36fd8fa38cf1485e465ef0eaf5eb552c5b4197502b4ef7cef`. Main-Class is signer.Main, Permissions is all-permissions, and META-INF/UJPKEYAL.SF and .RSA carry SHA-1 signature metadata. The public metadata identifies the UJP revenue administration and Thawte Code Signing CA - G2. Signature trust and revocation remain unresolved; metadata is not a trust verdict.
- The applet attempted to open missing `C:\Program Files (x86)\Gemalto\IDGo 800 PKCS#11\IDPrimePKCS11.dll`. Compatible installed x86 provider middleware and a physical token are required for end-to-end validation. Do not ship or modify vendor middleware.
- Linux remains a mandatory eventual deliverable and is not accepted by this Windows result. Maintain normal browser and Java security and certificate checks on both platforms.
