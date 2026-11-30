package main

import "testing"

func TestMiddlewareClassicDecisions(t *testing.T) {
	for _, tc := range []struct {
		id, classic middlewareProbeResult
		other, want bool
	}{
		{middlewarePresent, middlewareWrongArchitecture, false, true},
		{middlewarePresent, middlewareGeneralError, false, true},
		{middlewarePresent, middlewareEmpty, false, true},
		{middlewarePresent, middlewareUntrusted, false, true},
		{middlewarePresent, middlewarePresent, false, false},
		{middlewarePresent, middlewareUnknown, false, false},
		{middlewarePresent, middlewareGeneralError, true, false},
		{middlewareEmpty, middlewareWrongArchitecture, false, false},
		{middlewareUnknown, middlewareGeneralError, false, false},
	} {
		if got := suppressClassic(tc.id, tc.classic, tc.other); got != tc.want {
			t.Errorf("%+v got %v", tc, got)
		}
	}
}
func TestMiddlewareProbeParsing(t *testing.T) {
	for _, tc := range []struct {
		out  string
		ok   bool
		want middlewareProbeResult
	}{
		{"JAVA=1.8.0_291 ARCH=32\r\nRESULT=TOKEN_PRESENT\r\n", true, middlewarePresent},
		{"RESULT=NO_TOKEN\n", true, middlewareEmpty},
		{"RESULT=ERROR sun.security.pkcs11.wrapper.PKCS11Exception: CKR_GENERAL_ERROR\n", false, middlewareGeneralError},
		{"RESULT=TOKEN_PRESENT\n", false, middlewareUnknown},
		{"unrelated RESULT=TOKEN_PRESENT", true, middlewareUnknown},
		{"RESULT=ERROR unknown", false, middlewareUnknown},
	} {
		if got := parseMiddlewareProbe(tc.out, tc.ok); got != tc.want {
			t.Errorf("%+v got %v", tc, got)
		}
	}
}
func TestMiddlewareEnvironmentValue(t *testing.T) {
	if got := middlewareEnvValue([]string{"PATH=first", "PaTh=last", "OTHER=a=b"}, "path"); got != "last" {
		t.Fatal(got)
	}
}
