# P2.0 UJP verification and live gates

Unauthenticated Windows curl and .NET HTTPS requests on development test environment returned
HTTP 200 without a redirect for both canonical URLs. curl completed DNS/TCP/TLS
to 146.255.79.236 (etax-fl) and 146.255.79.252 (e-ujp), with verification
result 0. Both leaves matched their respective host and were issued by Sectigo
Public Server Authentication CA EV R36. UTC validity: 2026-01-13–2027-01-25
and 2026-11-18–2027-06-04, respectively. Initial HTML showed at most a
same-origin absolute resource hint; this is not a verified runtime allowlist.

Windows trust success is not evidence of pinned Pale Moon NSS trust or
bundled Java trust. Prior Java TLS rejection remains unresolved. The cached
Signer.jar has SHA-1 signature metadata and a Thawte Code Signing CA - G2
issuer; this does not establish signature integrity, trusted timestamp,
signer validity, or revocation. Revocation was previously indeterminate,
not confirmed revoked or proven unreachable. Exact original JAR URL and
invocation remain unknown. No certificate imports or applet execution occurred.

LOCAL_FIXTURE remains available. LIVE_PAGE_ONLY fails closed until a separate
profile, complete plugin disablement, pinned-browser TLS, and deny-by-default
navigation/resource policy are verified. LIVE_JAVA_APPROVED additionally
requires verified signer/revocation, a deployment identity isolated from the
ordinary user's LocalLow and HKCU, and OS-enforced child egress containment.
The diagnostic Control Panel can persist per-user expiration preferences.
A distinct Windows account would separate the user profile but does not
contain egress; AppContainer has a previously observed profile-access blocker.
An administrator-managed process egress policy would require a tested design
for stable executable identity, destination and revocation endpoints, and
smart-card access. No configuration is proposed for application yet, and no
privileged provisioning was performed. Jobs and the browser proxy are not
an OS network sandbox. Existing middleware remains operator-maintained;
the observed absolute Gemalto x86 path and forwarding-shim dependency are
unchanged and physical signing remains untested.

The native prompt's affected bootstrap literal is now ASCII-escaped and passed
directly as Unicode; derived shell scripts explicitly load as UTF-8. The owner
observed corruption only through the native alert path; the exact internal
decoder responsible was not instrumented. Continuity logging is localhost-only:
compare document IDs, initialization counts, and DOM plug-in element identity
across switches, and verify Java Call and LiveConnect again. Element identity
alone cannot prove the JVM's internal applet instance was unchanged.
