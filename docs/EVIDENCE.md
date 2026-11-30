# Evidence

Observations were collected on 2026-11-25. The [machine-readable reference inventory](reference-discovery.json) records owner input and member hashes plus static inspection results. Reference packages were extracted in scratch. Their code, installers and DLLs were never run or committed.

## P0 reference findings

- Both archive SHA-256 values match the canonical specification. The EXE is a PE32 NSIS-3 Unicode wrapper. Among the shared files inspected, the setup PowerShell and VBS files differ. The VBS change is an attribution comment. The EXE adds an Oracle x64 Java installer alongside the shared x86 installer.
- The NSIS script adds vendor-version checks, MSI logs and a PowerShell transcript. It configures both machine and user Java deployment settings, invokes Java cache clearing, and renames Classic Client DLLs at three candidate global paths. The ZIP only renames an x64 DLL at one path. Both create a legacy IE launcher and change global workstation settings. These behaviors are evidence about the reference workaround.
- The shared `IDPrimePKCS11.dll` is an x86 PE forwarding DLL. Its exports point into `eToken`, including `C_CloseSession_IDPrime`. The correct eToken architecture and dependency closure need their own check. The wrapper is unsigned. The shared DLL and vendor payloads contain signatures, but full verification failed with the lab trust configuration. The IDGo MSI lists three files, including both IDPrime DLL variants, while SAC lists eToken and related modules. Member names alone do not establish runtime dependency closure.
- The hash-pinned x86 installer contains a base JRE archive and a BSDIFF delta. Applying the delta offline reconstructs the 8u291 ZIP, with x86 PE files at `bin/java.exe` and `bin/plugin2/npjp2.dll`. The outer installer identifies build `1.8.0_291-b10`. The plugin imports x86 Visual C++ runtime DLLs and Windows UCRT APIs. Registration, execution and license remain unverified.
- The two alleged hardcoded applet locations are comments and setup behavior. The portal applet class, parameters, LiveConnect calls, actual path selection, signature envelope and required origins are still unidentified. The installer payload cannot establish them.

## P0 institution and provider leads

- UJP's October 2025 notice describes a signing option independent of browser and Java in the e-PDD workflow reached through e-services. The notice says the workflow links to an additional software installation. UJP's earlier e-services FAQ identifies DigPotpis for associating a certificate with the account. It does not establish that the 2025 flow uses the same client or release. There is no verified integration contract or e-Tax coverage from either document. [UJP October notice](https://ujp.gov.mk/e/javnost/soopstenija/pogledni/1159?print=1) · [UJP e-services FAQ](https://www.ujp.gov.mk/uploads/File/%D0%9D%D0%B0%D1%98%D1%87%D0%B5%D1%82%D0%BE%20%D0%BF%D0%BE%D1%81%D1%82%D0%B0%D0%B2%D1%83%D0%B2%D0%B0%D0%BD%D0%B8%20%D0%BF%D1%80%D0%B0%D1%88%D0%B0%D1%9A%D0%B0%20%D0%B2%D0%B5%D0%B1.pdf)
- Public entry-page retrieval from the implementation environment returned HTTP 503 for both portals before any portal interaction. A public index shows the e-services login and e-Tax's old help pages. No authenticated access, form submission, proprietary signer download or protocol implementation took place. [e-Tax public help](https://etax-fl.ujp.gov.mk/includes/main.jsp) · [e-services entry](https://e-ujp.ujp.gov.mk/ureg/login.seam)
- Provider research sources are the vendor driver catalogs and national trust list. No issuer anchors, policy OIDs or revocation behavior are approved in the registry. [KIBSTrust software](https://www.kibstrust.com/softver-drajveri.nspx) · [Telekom legacy software](https://ca.telekom.mk/UpatstvaLegacy.htm) · [National trust list](https://trusteid.mdt.gov.mk/trustedlist/)
- Oracle documents Linux NPAPI removal starting at 8u271. 8u261 and 8u251 remain Linux static-probe candidates. A successful x86 ABI inspection does not show plugin discovery or portal compatibility. [Oracle 8u271 release notes](https://www.oracle.com/java/technologies/javase/8u271-relnotes.html)


## P0/P1 follow-up on 2026-11-25

- The bounded portal probes now fail with HTTP 502 for both `etax-fl.ujp.gov.mk` and `e-ujp.ujp.gov.mk/ureg/login.seam`. The general UJP announcement and all requested KIBSTrust/Telekom public pages returned HTTP 200 from the same network. This narrows the failure to the portal routes or their upstream path; no login page, applet tag, JAR, JavaScript signing surface or authenticated transaction was retrieved.
- UJP's announcement confirms only that the second method is an e-PDD option reached through e-services, is independent of browser and Java version, and links its installer from inside the application. Public search found no direct installer or integration contract. It does not establish e-Tax support, Linux support, signature format or a reusable MKSign API.
- KIBSTrust's current catalog still labels the IDGo800 PKCS#11 packages and Classic Client 6.3 unsupported, while offering SAC 10.9-R1 for SafeNet 5110 CC. Telekom's current QSCD instructions explicitly link Gemalto IDPrime setup for UJP/Cadastre and a public PKCS#11 ZIP. The ZIP SHA-256 is `efa41bc76c2ad2c62bdb599b4ca68858b4caa191406c90a316ce892317ecba3a`; it contains IDGo 800 v1.2.9 x86 and x64 MSI packages. This supports an architecture-matched vendor-module route but does not establish portability, redistribution rights or portal acceptance.
- The supplied x86 `IDPrimePKCS11.dll` remains a forwarding shim to `eToken`, so copying it alone cannot work. The old global DLL relocation is incidental workaround setup unless an actual UJP JAR proves a hardcoded path. OpenSC replacement remains device-specific and must be tested against the exact token/card and private-key operation.
- Linux private runtime execution is blocked before browser launch. This host has no Bubblewrap, zero effective capabilities, and rejects unprivileged user, mount and network namespace creation with `EPERM` even though the kernel control files report user namespaces enabled. `tools/discovery/isolation_probe.py` now emits this distinction as bounded JSON. No applet or LiveConnect conclusion can be drawn from this host.

## Reproduce the discovery

```sh
python3 tools/discovery/references.py --zip /private/reference.zip --exe /private/reference.exe
python3 tools/discovery/public_portal.py ujp-etax
python3 tools/discovery/public_portal.py ujp-eservices
python3 tools/discovery/build_applet_fixture.py --jdk /path/to/jdk-21 --output /private/applet-fixture
```

Reference inspection requires Python 3.11+, a recent 7-Zip binary, and GNU objdump. Optional `osslsigncode` and `msiinfo` capture signature and MSI file-table observations. With `bspatch`, the script reconstructs the reference Java ZIP for static analysis inside its temporary directory. The public probe issues a bounded GET with same-origin redirects. It emits asset paths and parameter names without cookies, query strings or login. Never run a reference installer on a workstation for discovery.

The W2 [static probe](w2-runtime-probe.json) also inspected Mozilla Firefox ESR 52.9.0 x86 extracted without execution. The installer matched the SHA-512 recorded in Mozilla's release manifest. Its PE architecture matches the Java executable and plugin. This is an architecture observation with no launch or plugin-discovery evidence. [Mozilla archive](https://archive.mozilla.org/pub/firefox/releases/52.9.0esr/) · [Mozilla SHA-512 manifest](https://archive.mozilla.org/pub/firefox/releases/52.9.0esr/SHA512SUMS)
