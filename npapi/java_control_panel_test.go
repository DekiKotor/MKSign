package main

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestJavaInitializationNotice(t *testing.T) {
	catalog := []byte("deployment.javaws.jre.0.path=C\\:\\\\private\\\\javaw.exe\n")
	block := []byte(`[{"Name":"deployment.expiration.decision.11.291.2","Exists":true,"Value":"block"}]`)
	later := []byte(`[{"Name":"deployment.expiration.decision.11.291.2","Exists":true,"Value":"later"}]`)
	for _, c := range []struct {
		p, s []byte
		want string
	}{
		{nil, nil, "catalog-missing"}, {catalog, nil, ""}, {catalog, block, "expiration-block"}, {nil, block, "expiration-block"}, {catalog, later, ""}, {[]byte("#deployment.javaws.jre.0.path=x\n"), nil, "catalog-missing"},
	} {
		if got := javaInitializationNotice(c.p, c.s); got != c.want {
			t.Fatalf("notice=%q want %q", got, c.want)
		}
	}
}

func TestJavaControlPanelAuthenticatedRequest(t *testing.T) {
	b := &completionBridge{host: "127.0.0.1:1234", key: "key", busy: make(chan struct{}, 1), controlPanelRequested: make(chan struct{}, 1)}
	post := func(key string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://"+b.host+"/native/java-control-panel", strings.NewReader(url.Values{"nonce": {key}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		b.handle(w, r)
		return w
	}
	if w := post("bad"); w.Code != 403 || len(b.controlPanelRequested) != 0 {
		t.Fatal("unauthorized request", w.Code)
	}
	if w := post("key"); w.Code != 200 || len(b.controlPanelRequested) != 1 {
		t.Fatal("authorized request not queued", w.Code, w.Body.String())
	}
	<-b.controlPanelRequested
	b.controlPanelRequested = nil
	if w := post("key"); w.Code != 500 {
		t.Fatal("unavailable action accepted", w.Code)
	}
}
