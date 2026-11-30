# P2.1 validation checkpoint

Pale Moon 35.0.3 build 20261026100706 xul.dll contains plugin.disable,
plugin.scan.plid.all and plugin.default.state. The candidate environment flag
MOZILLA_DISABLE_PLUGINS was not found as an ASCII string in that binary.
The localhost probe uses a fresh profile, rejects external traffic, removes
Java environment overrides and refuses a pre-existing deployment.config.

Actual Windows probe: java_enabled=false, java_mime_available=false,
java_call=false, liveconnect=false; no npjp2.dll, jvm.dll or jp2launcher.exe
in 883 samples; no deployment.config. Owned job drained. Browser reached
FIXTURE_TIMEOUT and exited 1. Sampled module evidence cannot exclude transient
loads, nor prove preference locking. No gate PASS was emitted.

The candidate IPv4 CONNECT transport remains unattached. It permits only the
two exact UJP HTTPS authorities, validates DNS results and dials a validated
address without terminating TLS. Native navigation policy, locked settings,
unsampled image-load evidence, Pale Moon NSS TLS and graphical rendering
remain unverified. No live executables were published.

OpenJDK 21.0.13.1 jarsigner strict: exit 16, treated as unsigned under
disabled SHA1/SHA1withRSA policy, with warnings about nonexistent signed
entries. No trusted timestamp or successful chain/revocation verification.
Signer expired 2016-05-02; intermediate expired 2020-02-07. OCSP for both:
http://ocsp.thawte.com; CRLs: http://cs-g2-crl.thawte.com/ThawteCSG2.crl
and http://crl.thawte.com/ThawtePCA.crl. No revocation verdict.

Pinned Java 8u291 default JSSE HEAD, from Windows, both portals:
javax.net.ssl.SSLHandshakeException: sun.security.validator.ValidatorException:
PKIX path building failed: sun.security.provider.certpath.SunCertPathBuilderException:
unable to find valid certification path to requested target.
No security policy or trust-store modifications were applied.

## Owner acceptance and integration

The owner verified LockedPageProbe SHA-256
78d80a117b8aadbdccdf575ed3ddcb691deca9b2a83d1bc708c71ee109582370
and observed all Java activation flags false, no deployment config, 93
successful samples, locked plugin preferences, normal automatic exit, zero
remaining children, and exit 0. Polling is not complete image-load tracing.

The explicit live-page mode now stages a separate browser and profile,
retains the plugin locks, and adds locked manual proxy preferences. CONNECT
is not armed until trusted chrome validates the preferences and exercises
the content policy. This is a browser-level development control, not an OS
sandbox. Native proxy attestation and actual UJP TLS/rendering require the
owner desktop test. No applet execution is authorized.

P2.1.2 owner run passed the integrated plugin, proxy, navigation and
authenticated attestation checks and opened CONNECT authorization. The
launcher then propagated exit status 1 from browser Wait; the browser-side
reason was not established. P2.1.3 explicitly disarms its startup timer on
attestation and records browser exit code and owned-job cleanup separately.

Owner exit isolation: A, B and C each survived 20 seconds and exited 0
on scheduled normal close. D verified policy then exited 1 before its
scheduled close; E was not run. D adds XPCOM content policy registration
and HTTP request/response observers. The secondary-window close handler
was already present in C, but may interact with D. The precise trigger
remains unproven. The localhost-only subdivision diagnostic tests D1
(content policy), D2 (HTTP observers), and D3 (both plus original window
handling). It makes no production policy change.

## P2.1.4 promotion
On 2026-11-27 the owner confirmed R1, R2 and R3 survived 20 seconds,
closed normally (exit 0), and drained their owned jobs. R2 denials
did not terminate the browser. R3 additionally verified locked Java and
proxy policy, accepted authenticated attestation, and confirmed Java disabled.
External CONNECT remained denied in these diagnostic runs. The exact single
change responsible for the original termination was not isolated.
The live build uses the accepted R3 policy without the diagnostic closure
timer. Native external TLS and rendering await owner verification.
