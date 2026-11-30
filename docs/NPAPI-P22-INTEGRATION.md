# P2.2 integration evidence

The owner confirmed P2.1.5 shortcut dispatch, restricted CONNECT to both
canonical portals and normal closure; that does not prove browser rendering.

P2.2 preserves buffered bytes and TCP half-close semantics in the relay and
records byte counts without content. The isolated TLS regression checks a
complete verified HTTPS response through the same relay. Windows curl
returned HTTP 200 and TLS verification result 0 for both portals directly and
through the production CONNECT handler. Native Pale Moon TLS and rendering
remain pending. Document progress and HTTP status are not rendering claims.

Direct SNI chain inspection returned one certificate per endpoint and
OpenSSL verification error 21. Both leaves identify Sectigo Public Server
Authentication CA EV R36 as issuer and advertise
http://crt.sectigo.com/SectigoPublicServerAuthenticationCAEVR36.crt as AIA.
The omitted intermediate is concrete chain evidence, not proof that it is
the only cause of the pinned Java PKIX failure. No private trust store was
installed or enabled. An independently validated issuer and anchor chain and
successful pinned JSSE and plugin-runtime validation are still required.

Unauthenticated landing pages returned 200 and did not expose an applet,
JAR or JNLP reference in initial HTML. This is not a complete script or
authenticated-resource inventory. The cached historical artifact was not
promoted. Work with the institution or use owner-controlled evidence limited
to artifact URL, hash, invocation and public signer metadata; no secrets.

Windows Job Objects remain lifetime containment only. No proof of enforced
Java child egress or isolated native deployment state exists. Live Java is
unavailable, including login and signing acceptance. No firewall or registry
changes were made. Middleware diagnostics parse PE headers and report bounded
static imports at existing candidate paths without loading DLLs. Import names
are not resolved dependency or provider readiness evidence.

Build from npapi with Go 1.23.12: python3 shell/build.py, then
GOOS=windows GOARCH=386 CGO_ENABLED=0 go build -trimpath -o /private/stub.exe .
Use rewrap.py with the verified P2.1.5 executable, private stub and unchanged
payload hash f0f8fe3e5816ca4c6e9401a8a8353a5579ee4d91d7a7038f5e67bd11e28f4f37.
The external verified fixture embed inputs are as documented in npapi/README.md.
