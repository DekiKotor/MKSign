package main

import (
	"crypto/subtle"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
)

// A bounded, authenticated summary of browser-side decisions. Never report a
// URL path, script text, credentials, form values, cookies or error messages.
var pageReportGrammar = regexp.MustCompile(`^(outside-policy|callback-exception|http-request|http-response|http-exception|native-mousedown|native-click|native-focusin|native-keydown|java-available|java-unavailable) scheme=[a-zA-Z][a-zA-Z0-9+.-]{0,23} host=[a-zA-Z0-9.:-]{1,253} port=([0-9]{1,5}|-) category=([0-9]{1,5}|unknown) class=(principal-present|no-principal|unknown)$`)

func acceptPolicyReport(w http.ResponseWriter, r *http.Request, key string) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if r.ParseForm() != nil || subtle.ConstantTimeCompare([]byte(r.PostForm.Get("nonce")), []byte(key)) != 1 || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "null") {
		http.Error(w, "denied", 403)
		return
	}
	detail := r.PostForm.Get("detail")
	count, e := strconv.Atoi(r.PostForm.Get("count"))
	if !pageReportGrammar.MatchString(detail) || e != nil || count < 1 || count > 1000000 {
		http.Error(w, "invalid summary", 400)
		return
	}
	log.Print(fmt.Sprintf("PAGE_POLICY_EVIDENCE %s count=%d", detail, count))
	w.WriteHeader(204)
}
