# P1.5 metadata-only Java acceptance

The owner ran the P1.5 synthetic fixture on development test environment after uninstalling Oracle Java 8u291 x86. No global Java MozillaPlugins registration was present. The bundled Pale Moon 35.0.3 x86 and Java 8u291 x86 were unchanged. The only test registration was temporary machine-wide discovery metadata pointing to the bundled runtime.

Owner-observed results: JAVA_CALL:JAVA_OK; JAVA_ENV:version=1.8.0_291; arch=x86; LIVECONNECT:ROUNDTRIP_PASS; FIXTURE_PASS. Both JVM module paths and the NPAPI plugin were private. Peak RAM was 259,522,560 bytes; peak package plus active data was 614,198,290 bytes. Evidence was complete; zero children remained.

## Exact temporary discovery values

All entries were REG_SZ under the 32-bit HKLM SOFTWARE\JavaSoft view. JRE denotes the P1.5 private runtime at `%LOCALAPPDATA%\MKSign-NPAPI-P1\f0f8fe3e5816ca4c6e9401a8a8353a5579ee4d91d7a7038f5e67bd11e28f4f37\payload\java`.

| Subkey | Name | Value |
| --- | --- | --- |
| Java Runtime Environment | CurrentVersion | 1.8 |
| Java Runtime Environment | BrowserJavaVersion | 11.291.2 |
| Java Runtime Environment\1.8 | JavaHome | JRE |
| Java Runtime Environment\1.8 | RuntimeLib | JRE\bin\client\jvm.dll |
| Java Runtime Environment\1.8.0_291 | JavaHome | JRE |
| Java Runtime Environment\1.8.0_291 | RuntimeLib | JRE\bin\client\jvm.dll |
| Java Plug-in\11.291.2 | JavaHome | JRE |
| Java Web Start\11.291.2 | Home | JRE\bin |

## Metadata-free fixture (confirmed)

All eight temporary values were removed after the successful test. The enabled Java deployment catalog entry for the bundled Java 8u291 javaw.exe was preserved and the deployment files were verified unchanged. The installed runtime and its uninstall registration remain absent. The bundled standalone Java preflight passed, but standalone startup does not establish applet or LiveConnect startup.

This experiment establishes fixture operation without installed Java binaries **when temporary machine-wide discovery metadata is available**. It does not establish registry-independent portability, fresh-profile startup, or equivalence on another machine. The owner-run fixture tested the existing populated catalog without the eight values. No authenticated UJP workflow or physical signing was tested in this comparison. Temporary administrative registry setup is not a product requirement.

The owner confirmed the metadata-free comparison passed with system Java uninstalled, the eight temporary HKLM values absent, no global Java MozillaPlugins registration, and the previously populated deployment catalog preserved. Results: JAVA_CALL:JAVA_OK; JAVA_ENV:version=1.8.0_291; arch=x86; LIVECONNECT:ROUNDTRIP_PASS; FIXTURE_PASS. Both JVM instances and the NPAPI plugin were private. Peak RAM was 256,385,024 bytes; peak package plus active data was 614,197,564 bytes. Evidence was complete and no child processes remained.

This establishes subsequent startup with the populated catalog, not first-launch portability. The next comparison uses a fresh standard Windows user and a catalog containing only the nine bundled-runtime properties. No clean-user fixture result is available yet.
