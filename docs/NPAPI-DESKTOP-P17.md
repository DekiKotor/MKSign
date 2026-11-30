# MKSign P1.7 desktop development build

Default launch opens the accepted native Pale Moon XUL shell (baseline
7d12e1c3e6de205038f79abc5bcfcfd3c1fba7a6) with a local desktop dashboard.
Institution choices are display-only. The dashboard disables Java and routes
external browser requests to a local endpoint that never forwards them.
This is browser-level restriction, not an OS network sandbox. Do not use
this build for portal access, general browsing, tokens, or signatures.

Use Diagnostics to close the dashboard, run the full localhost fixture, and
return to the dashboard with this session's result. If prompted, read the
consent warning in the launcher console. The bundled Control Panel can
persist per-user Java deployment settings, including the expiration-check
preference. That limitation is not a production policy. MKSign only supplies
the expiration setting to the localhost fixture, and never writes Java
registry keys. A versioned bootstrap record does not mean current health.
The Settings section is informational; no provider is reported usable.

Windows uses a named mutex for exclusive recovery and a kill-on-close named
Job Object for owned processes. Recovery does not trust PIDs. The temporary
configuration must match the expected fixture config and share file identity
with its ownership hard link. Unrecognized legacy PID locks and unexpected
configs are preserved. A filesystem supporting hard links is required.

To test the deadline, run -mode fixture-timeout and leave the localhost
window open. No applet result is accepted in that mode. The launcher requests
window close at 88 seconds, terminates the owned job by the 90-second
deadline if necessary, reports FIXTURE_TIMEOUT and never reports FIXTURE_PASS.
The dashboard itself does not have the fixture deadline.

Build with Windows 386 CGO_ENABLED=0 and the verified embed inputs documented
in npapi/README.md. Rewrap the verified P1.6.3 executable, preserving payload
SHA-256 f0f8fe3e5816ca4c6e9401a8a8353a5579ee4d91d7a7038f5e67bd11e28f4f37.
Graphical desktop startup, real applet regression, recovery after interruption,
and graphical containment remain owner acceptance tests. Live UJP, token
providers, full Java isolation, and Linux desktop integration remain pending.
