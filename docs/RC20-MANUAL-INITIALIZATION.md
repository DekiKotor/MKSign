# RC20-dev1 — manual Java initialization candidate

RC19 automatic in-session warmup is withdrawn. On 2026-12-01 a native test observed system Java 8u513 and catalog-agent rejection of unexpected target bytes. The guard correctly rejected non-private Java. The precise cause of the competing Java launch is not established.

RC20 starts from RC18-dev1, retains the original Settings Run Java and LiveConnect test action, and adds a bilingual Initialize Java button to the Java-enabled institutional toolbar. The button asks for confirmation, uses the existing authenticated native fixture request, closes the browser normally, runs the original separate local fixture, and reopens MKSign. No automatic applet or catalog initialization is added. The existing first-use console consent and Control Panel flow remain; native prompts must not be accepted automatically. Existing diagnostic-specific behavior is not changed. No new loopback exception, agent changes, or runtime-selection relaxation.

The home page explains first-use initialization and manual retry. Existing payload-scoped local fixture and bootstrap pass markers only control whether a saved startup shortcut is automatically opened. Missing markers or a native catalog/expiration notice keep the home page visible; users can still manually select institutions. A recorded pass is not signing approval. Settings and Full Browsing are unchanged except the localized existing fixture confirmation. Previous known RC18 and RC19 general shell hashes are recognized for controlled upgrades.

Native acceptance is pending: first use on a fresh account (including a competing installed x86 JRE), explicit button and consent, successful local fixture, direct UJP/Math interaction, repeated ordinary restarts without fixture, manual retry, Full Browsing Java-disabled, registry restoration, and physical-token signing. Do not publish as production-approved. RC18's known diagnostic runtime-selection limitation may still affect the separate fixture; do not bypass catalog or private-runtime validation.

## RC20-dev2 upgrade correction

On an existing Windows account, RC20-dev1 failed twice before starting the fixture browser because the persistent diagnostic profile contained a different shell XPI. RC20-dev2 uses a deterministic shell/CSS-specific diagnostic profile, retaining the old profile and refusing unknown files in the new profile. An explicit diagnostic now displays its actual pass/fail result before the launcher attempts to reopen. Native acceptance is still pending.

## RC20-dev3 consent handoff

The confirmed institutional toolbar or Settings fixture request passes its existing consent to the single subsequent local fixture run. The GUI explains persistent per-user deployment changes before confirmation. Direct command-line fixture runs retain the console prompt. No automatic diagnostic is launched during normal startup or navigation. Control Panel closure, native Java prompts, result feedback, and fixture validation remain unchanged.

## RC20-dev4 diagnostic candidate

The owner observed Java Call and LiveConnect on system 8u513, not private 8u291, and a 1 GB storage gate failure (1,633,364,460 bytes). Explicit GUI initialization now requests exact 8u291 and uses the existing checksum-pinned catalog agent in the separate local fixture only. A GUI pass requires exact applet-reported 8u291 x86, correlated catalog selection and private child JVM evidence in addition to all previous gates; explicit CLI agent experiments still cannot write ordinary pass markers. Storage and runtime errors are reported separately, including when both occur. The 1 GB gate remains unchanged. The test page gives English and Macedonian instructions to close the window. Native acceptance pending; installed Java coexistence is not guaranteed. Ordinary institutional navigation and Java security policies are unchanged.

Diagnostic storage is temporary. The fixed private fixture directory is discarded only after owned-job cleanup and deployment/registry recovery, preserving the initialization markers. New troubleshooting history consists of bounded event identifiers held in memory across a launcher invocation; Save Report exports the sanitized report. The active run.log is removed on clean release. On interrupted shutdown it can remain until the next safe startup. Prior-version logs and saved reports are not bulk-deleted.


## RC20-dev7 owner acceptance — 2026-12-01

Verified on Windows 11:

- Manual Initialize Java action without console input.
- Private Java 8u291 x86 selected instead of system Java 8u513.
- Java Call and LiveConnect passed in applet and object modes.
- Private plug-in, JVM and catalog selection verified.
- FIXTURE_PASS and FIXTURE_STORAGE_CLEANED observed.
- Five abandoned browsing session directories recovered.
- Normal application reopening and shutdown.
- No live-page session directories remained after shutdown.
- UJP Signer.jar executed using Java 8u291.

Peak diagnostic package-plus-data storage decreased from
1,892,317,605 to 440,638,397 bytes.

Physical-token signing was not repeated with RC20-dev7.
The previous signing and middleware implementation is preserved.
Without a connected token, UJP attempted to load an incompatible
64-bit Classic Client library; matching x86 libraries are installed.

Fresh-account acceptance, RC20 hardware-token signing regression,
Linux acceptance and third-party redistribution review remain pending.
