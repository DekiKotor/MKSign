# Threat model

Threats include hostile legacy web content, unauthorized native modules, tampered archives, substituted credentials, accidental real signatures and sensitive diagnostic leakage.

## Enforced in this preview

- Portal profiles are embedded candidates. The CLI reports their launch as blocked and returns exit 10 if asked to launch one. The GUI offers no portal launch or credential access from web content.
- No legacy execution or browser session, egress proxy, IPC listener, system Java configuration, certificate store changes, automatic download, or telemetry exists.
- The GUI starts a sibling broker process for its built-in test. Approval for the generated test key is single-use, expires, and binds session, digest, requesting origin, credential and mechanism. There is no production signing IPC and no arbitrary-payload signing operation.
- PFX parsing requires an interactive local password in the CLI, checks that certificate and key match, and reports validity. It neither trusts the issuer nor signs that credential. Default OpenSSL providers are used. Older encrypted containers that the default provider cannot open fail with a local error.
- PC/SC checks readers without PIN entry, certificate probing or token mutation. Diagnostic exports omit ATRs, reader labels and certificate information. The development SoftHSM2 worker can run an explicitly chosen and hash-checked trusted module in a separate process using an ephemeral store. It has the same user privileges and is not a security boundary for hostile DLLs.
- Synthetic component verification uses a pinned Ed25519 fixture public key, checks expiration, hash, size and content, and accepts a single bounded regular text member. Activation replaces one local state file atomically under a lock. Older revisions are rejected relative to current authenticated state. No archive content is executed or extracted into the home directory.

## Production gates still blocking credentials

A verified portal adapter and review context are required before building production IPC. Bind authorization to the exact payload, verified certificate/issuer role, mechanism, transaction and session. Establish issuer policy and revocation checks. Validate OS-enforced filesystem and network denial, restricted IPC, process cleanup and native worker isolation before granting any obsolete component access to a live workflow. Negative tests must cover host files, X11/Wayland, smart-card services, LAN/Internet egress bypass and signing replay. Loopback without isolation is insufficient.

The reference DLL forwards to vendor middleware. The preview supplies no proxy ABI, loader substitution, registry mechanism or compatibility shim. Windows AppContainer and Linux namespace/display strategies have no production implementation. Patent, licensing and publisher trust must be reviewed before shipping any binary package or third-party components.

The optional Linux laboratory tool extracts pinned ZIP snapshots inside a disposable directory, rejects traversal and links, mounts components read-only, clears the environment, creates fresh namespaces, starts its own Xvfb and serves the fixture on private loopback. CPU time is bounded by an outer wall-clock timeout. The shared OS /usr tree and native libraries are visible. The lab accepts operator-reviewed artifacts only. Hashes identify bytes and do not establish publisher identity. The DOM callback is evidence for a trusted synthetic fixture only. The read-only OpenSC diagnostic loads native code with user privileges and must only receive an authenticated vendor or OS module. Its local output includes public certificate fingerprints.
