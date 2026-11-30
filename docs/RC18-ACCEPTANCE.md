# RC18 Windows functional baseline

- Code commit: `19c372a4ef8502bc02b20e25468d2ace88c0bc5f`
- RC16 executable SHA-256: `d9426851b18f7e9b1034a0b2c04378ce9f2a864928bedade984c5d8bd0ff503f`
- RC18 executable SHA-256: `a9998b569d8bb01f96c993de6a9d796d3e0fe0558b2d1b579b2993845bb70c65`
- Windows tests SHA-256: `b3ca3b7f92168bc852bdf7b4dfff2f26983ee79e32ee392d490ced6ec8ff7ce7`
- Shell XPI SHA-256: `a4288c523756e583bfcbb8df8d6e2525cf3e4fbe907f046d7fd2a7dc205e9a25`
- Catalog agent JAR SHA-256 (private): `96ce30cf593bcd37477023acd86c00f9791b5e4a416f36695a5e668b623e0d4b`
- Runtime payload SHA-256: `f0f8fe3e5816ca4c6e9401a8a8353a5579ee4d91d7a7038f5e67bd11e28f4f37`
- Go test log SHA-256: `06458d4f3e7bfe276bc7d8d799197354ca4cf93345bfd3a1a9b31ee464069a4c`
- Shell test log SHA-256: `e484c10e315d020af8b4e395df0234895796e26366875570a4e8d12bff31cea7`

## Functional evidence (2026-11-30)

Owner reports successful physical KIBSTrust signing on two Windows 11 computers, one with no system Java. Local fixture on Java-free host passed Java Call, LiveConnect and private catalog selection. Ordinary RC16 showed intermittent native expiration blocks. The owner reports repeated applet openings with the experimental probe and signing success; the detailed console demonstrates private Java, token-key access and submission initiation. Independent server acceptance and exact probe-arm marker were not supplied in that trace.

RC18 introduces a reversible, explicit per-user legacy compatibility test preference, default off, and keeps verbose diagnostic tracing separate. It does not synthesize native expiration decisions or modify certificate/revocation policy. It adds final native expiration state reporting before the existing restore. Automatic catalog seeding and real isolation are not established. First-run recovery uses the bundled Control Panel.

## Release blockers

Invalid HTTPS server certificate reported; signer revocation status unknown; Thawte OCSP/CRL HTTP requests returned 403 through the restricted proxy. Resolve independently and preserve security checks. No production signing approval, OS containment or full shared-state isolation. Confirm normal RC18 startup, consent persistence, repeated UJP/Math applet startup, registry restoration and unchanged installed Java on both physical hosts. Telekom, Linux and distribution licensing remain pending.

Do not commit portal traces, cookies, personal certificates, credentials, token details, proprietary payloads, generated private agent JARs or binaries. Build requires verified private inputs. RC18 native functional acceptance is complete. Production approval remains outstanding.


## Final owner functional acceptance

Acceptance date: 2026-11-30.

This section supersedes the earlier pending functional
acceptance statements. Security and production limitations
remain in force.

- Windows 10: PASS (owner confirmed).
- Windows 11: PASS (owner confirmed).
- UJP real hardware-token signing: PASS.
- KIBSTrust certificate integration: PASS.
- Gemalto IDPrime PKCS#11 integration: PASS.
- Private Java runtime and catalog selection observed.
- Successful live signing using Java 8u291 confirmed.
- Java expiration did not prevent accepted signing.
- Native registry restoration observed.
- Normal session termination observed.

### Sanitized signing evidence

- Java plugin: 11.291.2.10.
- JRE: 1.8.0_291-b10, HotSpot Client VM.
- Institutional applet: UJP Signer.jar.
- Middleware: Gemalto IDPrimePKCS11.dll.
- Token slot: 0.
- Signing key: RSA 2048-bit hardware token object,
  sensitive and unextractable.
- Applet result: Документот е потпишан.
- Translation: The document has been signed.

Evidence consists of owner acceptance, application
session logs and actual Java console output.

Independent server-side signature verification has
not been established by the supplied console output.

### Known outstanding findings

- Diagnostic fixture selected Java 8u513 from another
  cached MKSign package on Windows 10 and correctly
  rejected the non-private runtime evidence.
- Actual UJP signing subsequently succeeded with Java
  8u291. The diagnostic defect remains open.
- A hidden Java confirmation window was suspected in
  an apparent Windows 10 hang. Signing subsequently
  succeeded. Root cause was not independently verified.
- Complete middleware provenance remains unverified.
- Shared native Java state isolation remains incomplete.
- Institutional signer trust, HTTPS and revocation
  validation require separate assessment.
- OS-level containment is not established.
- Makedonski Telekom acceptance remains outstanding.
- Linux implementation and acceptance remain outstanding.
- Distribution licensing remains outstanding.

### Release classification

RC18 is the owner-accepted Windows functional
integration baseline, not a production-approved release.

Original implementation commit:
19c372a4ef8502bc02b20e25468d2ace88c0bc5f

Original executable:
MKSign-Application-RC18-Candidate.exe

Original executable SHA-256:
a9998b569d8bb01f96c993de6a9d796d3e0fe0558b2d1b579b2993845bb70c65

Original executable size: 122953853 bytes.

Preserve the accepted executable unchanged.
Future development distributions must have separate
version identifiers, provenance and checksums.

RC18-dev1 is an informational derivative, not a new hardware-token acceptance.
The original acceptance tag and executable remain unchanged.
