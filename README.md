# MKSign

MKSign is an independent, unofficial desktop compatibility application for Macedonian institutional electronic-signing workflows that still require Java applets and hardware certificates. It uses a private Pale Moon x86 and Java 8u291 x86 runtime instead of requiring a system-wide legacy browser or Java installation. Install supported vendor token middleware separately; the institutional applet, not MKSign, handles the token and PIN.

## Status and use

The owner confirmed UJP document signing on Windows 10 and Windows 11 with KIBSTrust and Gemalto IDPrime using RC18. The applet reported that signing succeeded; independent server-side verification is not established. RC20-dev7 restores the RC18 navigation flow and exposes the existing local Java and LiveConnect diagnostic through an Initialize Java toolbar button. RC19 automatic in-session initialization was withdrawn after a native runtime-selection failure. RC20-dev7 passed owner Windows 11 local Java initialization, private runtime verification, diagnostic cleanup and normal shutdown cleanup. Physical-token signing regression and fresh-account acceptance remain pending. It is a development build provided as is, without warranty, official endorsement, or production approval.

On an authorized test system, launch MKSign. Before first Java use on a Windows account, click Initialize Java in the institutional toolbar, confirm the GUI action and follow the local diagnostic (no console input required), and let MKSign reopen. Normally initialize only once; repeat manually if needed. Then choose a portal from the toolbar. A recorded local fixture pass is a startup UI hint only, not a requirement for manual navigation or evidence of signing. Application and Browser are presentation modes. Full Browsing is an opt-in, restart-based scope for ordinary websites that uses a separate Java-disabled browser. Keep native warnings enabled. Do not use this build for production transactions.

The institutional signer is expired. HTTPS and revocation concerns, native Java state isolation, OS-level containment, middleware provenance, remain open. RC20-dev7 verified the private Java 8u291 diagnostic runtime on the owner Windows 11 host. Bundled legacy software does not provide modern browsing security. Linux and Makedonski Telekom physical-token acceptance remain roadmap items.

## Build and publication

See [RC20 initialization instructions](docs/RC20-MANUAL-INITIALIZATION.md), [RC18 build instructions](docs/BUILD-RC18.md), [acceptance evidence](docs/RC18-ACCEPTANCE.md), the [cross-platform specification](docs/IMPLEMENTATION.md), and [publication review](docs/PUBLICATION.md). The source snapshot alone cannot reproduce the executable: the private RC18 carrier and verified generated inputs are required. Public source licensing and binary redistribution rights require separate review.
