# RC14 engineering candidate

- RC12 base: `ed67fca963277d1598fc8f72c06c200a2e065487`
- RC13 source preservation commit: `75e7e89b7d4d407737982f0027907638a4d48f2a`
- RC14 implementation commit: `02cce8a9ebc62a87c0979473f94271423e6aafe2`
- RC13 executable SHA-256: `75426577040c58524d25099ecd60be1060e4c9b4392411cc873265c47122acd1`
- RC14 executable SHA-256: `0fd222ff445b972072ef2cc088821c32315451d40f84593582e63b1cfa2c28df`
- RC14 executable bytes: 122924157
- Windows test executable SHA-256: `6d6bcfaf72c7a84254b8208bb56967650ef8184082a538f5eeea5a77b1ecbb1f`
- Embedded runtime payload SHA-256: `f0f8fe3e5816ca4c6e9401a8a8353a5579ee4d91d7a7038f5e67bd11e28f4f37`
- Catalog agent JAR SHA-256 (private build input): `96ce30cf593bcd37477023acd86c00f9791b5e4a416f36695a5e668b623e0d4b`
- Shell extension SHA-256: `98e6ad699faf42238c62cbf44319f1c08443c86214287640e4cd5a79ab685f4b`
- Token probe class SHA-256: `ff3bdac9df4a0e40eefc3373760deaa7389d0c04f2f7f2193337e8c407383e68`
- Go test log SHA-256: `dc60f4302b8f5ec480d4101a2db5a966100b8207d9897b0486a9cc7ea256ed8a`
- Shell test log SHA-256: `db9c2316e5d7989bdfa19b1385007f8c1299c4d7f900710cc2afc725b22e6dfb`

## Acceptance

RC13 with the owner-applied process-local PATH workaround: physical KIBSTrust IDPrime token enumerated and UJP applet reported document signed on 2026-11-30. Private Java 8u291 observed; registry restored. Independent server-side acceptance and applet signer trust are unverified.

RC14: source compared against the completed local build tree. Native physical-host acceptance of automatic middleware selection, normal startup and custom Java websites is pending. Do not represent this as production approval or as validated Telekom/Linux support.

## Rebuild notes

Build from the RC14 implementation commit with the existing private, verified embed inputs and pinned runtime payload. The catalog-agent source and build script are tracked; the generated agent JAR and ASM dependency remain in private build storage. Retain the exact tested JAR or regenerate using the pinned ASM 9.8 dependency and Java 8 target, and record the resulting hash. The source tree does not include proprietary runtime payloads, portal archives, vendor DLLs, credentials or acceptance logs. See npapi/catalog-agent/build.sh and the existing private build procedure. Rebuilding from this commit is not a substitute for native acceptance of the resulting executable. Resolve distribution and third-party licensing before release.
