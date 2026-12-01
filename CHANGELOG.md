# Changelog

## RC18-dev1

- Updated the institutional opening page with project information, a development disclaimer and a non-navigable placeholder URL.
- No intended changes to signing, Java, the browser shell or the pinned runtime.
- Newly built artifact requires its own Windows startup smoke test; it does not inherit the original executable's acceptance.

## RC18 — 2026-11-30 owner acceptance

- Owner-confirmed Windows 10 and 11 UJP signing with KIBSTrust and Gemalto IDPrime.
- Independent server verification and production approval are outstanding. See [acceptance and limitations](docs/RC18-ACCEPTANCE.md).

## RC20-dev1 (candidate)

- Withdraw RC19 automatic Java warmup; restore RC18 navigation and runtime selection.
- Add manual Initialize Java toolbar button using the existing Settings diagnostic.
- Show first-use instructions; a prior verified fixture pass permits existing saved startup navigation. Manual navigation remains available.
- Remove opening-page repository reference. Native Windows acceptance pending.

## RC20-dev2 (candidate)

- Scope the persistent local diagnostic browser profile to the embedded shell and stylesheet hashes, leaving older profiles untouched.
- Show a native success or failure result for the explicitly requested local Java diagnostic before reopening MKSign.
- No changes to Java selection, trust, signing, or ordinary institution navigation.

## RC20-dev3 (candidate)

- Reuse the institutional GUI initialization confirmation for the one requested fixture; no duplicate console input.
- Explain persistent per-user deployment state before confirmation. Direct CLI diagnostics still require explicit consent. Native Java prompts and runtime validation remain unchanged.

## RC20-dev4 (candidate)

- Add bilingual diagnostic window closure instructions.
- Request private 8u291 and verify existing catalog agent evidence in explicit GUI fixture only.
- Report storage and external Java evidence failures separately without weakening gates.

### RC20-dev5

- Temporary Java diagnostic profiles, caches, traces and logs are cleared after safe job cleanup and on the next safe startup after interruption.
- Troubleshooting retains bounded, sanitized event history in memory across GUI diagnostic transitions; only explicit report export persists new diagnostic history.
- Keep the private runtime, settings, initialization markers, saved reports and pending recovery records.

### RC20-dev6

- Treat accumulated package/cache storage as an advisory benchmark in GUI Java initialization, without changing CLI acceptance, process evidence, memory, runtime selection or cleanup checks.

### RC20-dev7

- Retry abandoned institutional session directory cleanup after safe startup recovery, and retry transient file locks on clean shutdown. Preserve the cached payload, settings, reports and recovery records.


### RC20-dev7 native acceptance

- Owner Windows 11 private Java initialization passed.
- Both applet and object Java Call and LiveConnect tests passed.
- Abandoned session storage recovered.
- Normal shutdown leaves no temporary institutional session directories.
- Development candidate accepted for integration.
- Hardware-token signing regression remains pending.
