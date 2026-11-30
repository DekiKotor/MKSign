# P1.8 local institution development preview

The UJP canonical profile URLs are displayed but never visited by this build.
Open starts a synthetic institution page, not the real portal. Application /
Browser switching hides or reveals the same sandboxed iframe; it does not
reload it. Close discards the frame's active document. Back, Forward and
Reload apply to the local frame. Language links reload the dashboard; change
language before entering a session if preserving that session matters.

The private package data directory stores selected-institution.txt. Additional
JSON profiles may be explicitly supplied under approved-institutions in that
directory. Use schema_version 1, unique lowercase id, HTTPS entry_url, and
a matching ui_origins array containing exactly that origin. These profiles are
display-only and open the same synthetic fixture; profile data cannot enable
live access. The alternate etax.ujp.gov.mk profile is not included.

Smart-card diagnostics use Windows WinSCard context, reader enumeration and
zero-wait reader status. Known paths are checked as files and parsed as PE
without loading DLLs. A matching architecture is not a dependency, symbol,
provider, certificate or signing test. The observed UJP applet path is
C:\Program Files (x86)\Gemalto\IDGo 800 PKCS#11\IDPrimePKCS11.dll.
The previously inspected x86 forwarding shim requires vendor middleware.
Its necessity with a correctly installed vendor DLL has not been shown.
Alternative applet-supported paths or Windows certificate services are not
verified. A private path cannot transparently satisfy the observed absolute
load path without applet support or a separately validated mechanism.

## Live gate

The desktop uses a rejecting loopback proxy, sandboxed frame, local request
validation and CSP. Java is disabled in the desktop profile. Java compatibility
uses the separate localhost fixture and retains its bounded Job Object.
Neither the proxy nor Job Object restricts arbitrary network access by child
code at OS level. No verified standard-user boundary for legacy Java network
and code-source restrictions was established; additionally, the diagnostic
Control Panel can persist a per-user expiration preference and the portal
trust and applet revocation findings remain unresolved. Live launch is denied.
No vendor installers, shim, signing engine, PIN handling or token operations
are included.
