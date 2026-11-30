# RC19-dev1 — automatic Java initialization candidate

Owner reproduction (2026-11-30): on two Windows systems, UJP and other approved Java sites (including Math) do not initialize their applets until the Settings Java/LiveConnect diagnostic has been run. RC18 checks java.exe -version before starting institutional browsing, but that does not initialize the browser plugin or an applet. The precise native state responsible for the observed behavior remains unconfirmed.

This candidate initializes the existing signed synthetic fixture in the same browser and session-staged JRE before dispatching the first Java-enabled shortcut (including saved/default shortcuts). No token, PIN or institution document is used. It automatically checks Java Call, the exact Java version and LiveConnect roundtrip; the launcher must also have observed the private plugin/child catalog selection. Success is scoped to this session; later shortcuts do not repeat it. While initialization is in progress, a new shortcut selection in the same tab replaces the pending selection. Failure/timeouts do not dispatch the queued shortcut. Selecting a shortcut again retries. Existing Settings diagnostics remain available.

The launcher serves only three fixed new loopback resources after policy attestation. It adds only that session's loopback origin to its staged Java exception list, not arbitrary local or external origins. Java-disabled browsing is unchanged. Native prompts, certificate/revocation checks, explicit legacy expiration preference, process monitoring, and registry recovery remain. If the owner consents to the existing Control Panel action, the existing guided-fixture helper can now create the initial per-user catalog **only if deployment.properties is absent**. Existing files are never overwritten by this helper. This may persist shared Java state; consent is required. No automatic acceptance of native prompts. No new OS containment guarantee. The warmup is applied to shortcut dispatch, not arbitrary typed URL navigation in browser mode.

## Build and verification

Use `bash scripts/build-rc19-dev1.sh ORIGINAL_RC18_EXE PRIVATE_NPAPI_DIR NEW_OUTPUT_DIR` with the pinned RC18 toolchains and verified inputs. RC18 carrier and runtime payload are retained. The new browser shell is versioned and its previous accepted RC18 hash is explicitly recognized for safe upgrades. Private build dependencies remain as documented in BUILD-RC18.md. No proprietary binaries should be committed.

Native acceptance is pending. Required: fresh Windows 10 and 11 accounts with no prior MKSign Java fixture, direct default UJP launch, Math custom Java shortcut, repeat launch, existing RC18 profiles, installed competing JRE, Java-disabled Full Browsing, graceful shutdown and registry restoration. Observe JAVA_STARTUP_READY, JAVA_STARTUP_PRIVATE_RUNTIME_OBSERVED, then PAGE_NAVIGATION_DISPATCHED; verify real applet interaction. Do not treat a version check or fixture alone as portal signing acceptance. Test failure/cancel behavior. Preserve original accepted RC18 release, tags, and artifacts. No public distribution or production approval.


## RC19-dev2 — owner Windows test, 2026-11-30

Automatic Java initialization completed successfully without
manually running the Settings diagnostic.

Observed evidence:

- JAVA_STARTUP_PRIVATE_RUNTIME_OBSERVED
- JAVA_STARTUP_READY java_call=true liveconnect=true
  private_runtime_observed=true signing_unverified=true
- PAGE_NAVIGATION_DISPATCHED institution=ujp-etax
- Custom institution navigation dispatched.
- JAVA_ACCEPTANCE_CATALOG_SELECTION_OBSERVED private_child=true
- JAVA_EXPIRATION_FINAL_STATE block=false
- JAVA_NATIVE_REGISTRY_RESTORED
- SESSION_END

A competing system Java 8u513 installation was detected, but
the private Java runtime was selected.

No hardware token was connected during this test.

Build source:
84b5670ad14fdfd2f87ae1bfb77a48af0dddad28

Executable:
MKSign-Application-RC19-dev2.exe

SHA256:
d678d3a1c20c307eb9a7fd7a3860ed2b572e8c0ef71870395931d8ada05e7cc3

Result: native startup and navigation verification passed
on the tested system. Full fresh-account and physical-token
regression acceptance remain pending.
