# MKSign

MKSign is an independent, unofficial desktop compatibility application for Macedonian institutional electronic-signing workflows that still require Java applets and hardware certificates. It uses a private Pale Moon x86 and Java 8u291 x86 runtime instead of requiring a system-wide legacy browser or Java installation. Install supported vendor token middleware separately; the institutional applet, not MKSign, handles the token and PIN.

## Status and use

The owner confirmed UJP document signing on Windows 10 and Windows 11 with KIBSTrust and Gemalto IDPrime using RC18. The applet reported that signing succeeded; independent server-side verification is not established. RC19-dev2 introduces automatic Java initialization before institutional shortcut navigation, eliminating the need to manually run the Settings Java diagnostic in the tested session. It also removes the repository reference from the opening page. It is a development build provided as is, without warranty, official endorsement, or production approval.

On an authorized test system, launch MKSign and choose a portal from the institutional toolbar. Application and Browser are presentation modes. Full Browsing is an opt-in, restart-based scope for ordinary websites that uses a separate Java-disabled browser. Keep native warnings enabled. Do not use this build for production transactions.

The institutional signer is expired. HTTPS and revocation concerns, native Java state isolation, OS-level containment, middleware provenance, and a diagnostic runtime-selection defect remain open. Bundled legacy software does not provide modern browsing security. Linux and Makedonski Telekom physical-token acceptance remain roadmap items.

## Build and publication

See [RC18 build instructions](docs/BUILD-RC18.md), [acceptance evidence](docs/RC18-ACCEPTANCE.md), the [cross-platform specification](docs/IMPLEMENTATION.md), and [publication review](docs/PUBLICATION.md). The source snapshot alone cannot reproduce the executable: the private RC18 carrier and verified generated inputs are required. GitHub publication and public binary distribution have not been approved.


## RC19-dev2 development candidate

- Automatic Java and LiveConnect initialization.
- Verified private Java runtime selection.
- Successful direct institution navigation in an owner Windows test.
- 34 browser shell tests and 35 focused Go tests passed.
- Normal shutdown and native registry restoration observed.
- Fresh-account acceptance on both Windows versions and RC19
  hardware-token signing regression remain pending.

See [RC19 startup fix](docs/RC19-STARTUP-FIX.md).

Development releases and distribution status:
https://github.com/DekiKotor/MKSign/releases

Public source availability does not establish a source license,
third-party redistribution permission or production approval.
