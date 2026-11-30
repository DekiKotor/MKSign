package main

import "strings"

// The UJP signer tries nine module basenames. A single failure aborts its
// entire enumeration. Only remove a directory when it contains no other
// configured module; never replace a vendor library or alter machine PATH.
var ujpModuleNames = []string{"akisp11", "gclib", "aetpkss1", "siecap11", "iidp11", "cknfast", "kpkcs11hash", "dkck201", "IDPrimePKCS11"}

type middlewareProbeResult string

const (
	middlewareUnknown           middlewareProbeResult = "unknown"
	middlewareVerified          middlewareProbeResult = "signature-verified"
	middlewarePresent           middlewareProbeResult = "token-present"
	middlewareEmpty             middlewareProbeResult = "no-token"
	middlewareGeneralError      middlewareProbeResult = "CKR_GENERAL_ERROR"
	middlewareWrongArchitecture middlewareProbeResult = "wrong-architecture"
	middlewareUntrusted         middlewareProbeResult = "signature-unverified"
)

func suppressClassic(idPrime middlewareProbeResult, classic middlewareProbeResult, otherModule bool) bool {
	if idPrime != middlewarePresent || otherModule {
		return false
	}
	switch classic {
	case middlewareEmpty, middlewareGeneralError, middlewareWrongArchitecture, middlewareUntrusted:
		return true
	default:
		return false
	}
}

func middlewareEnvValue(env []string, key string) string {
	for i := len(env) - 1; i >= 0; i-- {
		k, v, ok := strings.Cut(env[i], "=")
		if ok && strings.EqualFold(k, key) {
			return v
		}
	}
	return ""
}

func parseMiddlewareProbe(output string, success bool) middlewareProbeResult {
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
	if success {
		for _, line := range lines {
			switch line {
			case "RESULT=TOKEN_PRESENT":
				return middlewarePresent
			case "RESULT=NO_TOKEN":
				return middlewareEmpty
			}
		}
	} else {
		for _, line := range lines {
			if line == "RESULT=ERROR sun.security.pkcs11.wrapper.PKCS11Exception: CKR_GENERAL_ERROR" {
				return middlewareGeneralError
			}
		}
	}
	return middlewareUnknown
}
