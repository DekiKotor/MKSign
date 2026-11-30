# Changelog

## RC18-dev1

- Updated the institutional opening page with project information, a development disclaimer and a non-navigable placeholder URL.
- No intended changes to signing, Java, the browser shell or the pinned runtime.
- Newly built artifact requires its own Windows startup smoke test; it does not inherit the original executable's acceptance.

## RC18 — 2026-11-30 owner acceptance

- Owner-confirmed Windows 10 and 11 UJP signing with KIBSTrust and Gemalto IDPrime.
- Independent server verification and production approval are outstanding. See [acceptance and limitations](docs/RC18-ACCEPTANCE.md).

## RC19-dev1 (candidate)

- Automatically initialize the bundled Java applet and LiveConnect in the institutional session before the first approved Java shortcut. No manual Settings fixture is required by the new flow; native Windows acceptance is pending.
- First-run catalog initialization uses the existing consent-backed bootstrap only when deployment.properties is absent. Native security decisions remain unchanged.

## RC19-dev2 (candidate)

- Removed the repository information section from the
  application opening page.
- Automatic Java initialization and signing logic unchanged.
- Native Windows acceptance remains pending.


### RC19-dev2 native verification

- Owner Windows startup test passed without the manual Java diagnostic.
- Automatic Java Call and LiveConnect initialization observed.
- Private runtime selection and normal registry restoration verified.
- 34 shell tests and 35 focused Go tests passed.
- Hardware-token signing regression remains pending.
