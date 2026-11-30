# P2.2.1 compatibility evidence and scope

Both UJP leaves chain through Sectigo Public Server Authentication CA EV R36
(DER SHA-256 7a1a24285e25e94df27ce8b344b1bb6b32f0254ff0d7b5ab6e856ae90cfde55c).
Windows built and validated both chains. OpenSSL independently verified
server purpose and exact hostnames using that intermediate as an untrusted
chain certificate and the Ubuntu ca-certificates R46 root as anchor. The
root matched Windows byte-for-byte; it was absent from the pinned cacerts.

npapi/trust/prepare.py verifies the root fingerprint, copies pinned cacerts,
and imports only the root into a new output file. Run with Python 3 and the
pinned JRE directory plus a new output path. For the read-only diagnostic,
compile trust/P21TLS.java with a supported JDK using javac --release 8.
Run it with bundled Java and process-local -Djavax.net.ssl.trustStore=<copy>
and -Dcom.sun.security.enableAIAcaIssuers=true. On development test environment, pinned Java
8u291 x86 returned HTTP 200 for both canonical URLs under default JSSE
validation with these settings. The intermediate is not a trust anchor.
This test does not certify revocation enforcement or plugin JVM use. Do not
integrate AIA egress into a live applet session until containment is proven.
No NSS trust changes were applied.

Public discovery found no external scripts on the initial eTax page. All four
same-origin JSF/PrimeFaces scripts linked from e-services returned 200 and
had no applet, JAR, JNLP, LiveConnect or PKCS11 hints in a bounded text scan.
Current applet identity is not established. From an already approved owner
environment, share only public signer/timestamp metadata, sanitized artifact
URL (no session parameters), SHA256, class, codebase, deployment parameters
and LiveConnect method names. Do not share profiles, traces or credentials.

The desktop retains read-only PE/WinSCard diagnostics. No newly validated
provider library or hardware acceptance exists. The live Java gate remains
closed: no plugin-launch trust proof, current applet signer proof, native
deployment isolation or OS-enforced child egress. No elevated containment
or account provisioning was applied. Existing diagnostic bootstrap side
effects remain disclosed. Portal rendering still awaits graphical evidence.
