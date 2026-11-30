package main

import (
	"fmt"
	"log"
	"net/http"
)

const nativeInputPage = `<!doctype html><meta charset=utf-8><title>MKSign native input acceptance</title>
<h1>Native input acceptance — synthetic data only</h1>
<a href="/input-link">Test ordinary link (use Back to return)</a> |
<a href="/input-redirect">Test redirect (use Back)</a> |
<a href="javascript:void(document.getElementById('legacy-result').textContent='Legacy link PASS')">Test legacy JavaScript link</a> <strong id="legacy-result"></strong>
<p><label>Text <input id="text" autocomplete="off"></label>
<label>Password (type only synthetic text) <input type=password autocomplete=off></label></p>
<p><label><input type=checkbox> Checkbox</label> <label><input type=radio name=choice> Radio</label>
<select><option>One</option><option>Two</option></select></p>
<p><button id="js">JS button</button> <button id="ajax">AJAX</button>
<button id="popup">Open same-origin popup</button> <output id="result"></output></p>
<form action="/input-post" method="post"><button type=submit>Submit synthetic form</button></form>
<iframe title="Child frame" src="/input-frame"></iframe>
<p>Switch MKSign modes and repeat. Scroll to the bottom.</p>
<div style="height:1000px"></div><p>End of scroll test.</p>
<script src="/input.js"></script>`

const nativeInputJS = `(function(){
 function hit(e,name,path){
  if(!e.isTrusted)return;
  var x=new XMLHttpRequest();x.open('POST',path||'/input-event/'+name);
  x.onload=function(){var o=document.getElementById('result');if(o)o.textContent=name+' HTTP '+x.status;};x.send();
 }
 document.addEventListener('mousedown',function(e){hit(e,'mouse');},false);
 document.addEventListener('focusin',function(e){if(e.target.localName==='input')hit(e,'focus');},false);
 document.addEventListener('keydown',function(e){if(e.target.localName==='input')hit(e,'keyboard');},false);
 document.addEventListener('change',function(e){if(e.target.localName==='select'||e.target.type==='checkbox'||e.target.type==='radio')hit(e,'change');},false);
 var b=document.getElementById('js');if(b)b.onclick=function(e){hit(e,'button');};
 b=document.getElementById('ajax');if(b)b.onclick=function(e){hit(e,'ajax','/input-ajax');};
 b=document.getElementById('popup');if(b)b.onclick=function(e){if(e.isTrusted)window.open('/input-popup','mksign_input_popup','width=430,height=260');};
 b=document.getElementById('frame');if(b)b.onclick=function(e){hit(e,'frame');};
}());`

func serveNativeInput(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self' 'unsafe-inline'; img-src data: 'self'; connect-src 'self'; frame-src 'self'; frame-ancestors 'self'; form-action 'self'; style-src 'unsafe-inline'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.Method == "GET" {
		switch r.URL.Path {
		case "/":
			fmt.Fprint(w, nativeInputPage)
			return true
		case "/input.js":
			w.Header().Set("Content-Type", "application/javascript")
			fmt.Fprint(w, nativeInputJS)
			return true
		case "/input-frame":
			fmt.Fprint(w, `<!doctype html><meta charset=utf-8><button id="frame">Frame button</button> <output id="result"></output><script src="/input.js"></script>`)
			return true
		case "/input-redirect":
			http.Redirect(w, r, "/input-link", http.StatusFound)
			return true
		case "/input-link", "/input-popup":
			log.Printf("NATIVE_CONTENT_ROUTE path=%s", r.URL.Path)
			fmt.Fprint(w, `<!doctype html><meta charset=utf-8><h1>Local destination reached</h1><a href="/">Return to input fixture</a>`)
			return true
		}
	}
	if r.Method == "POST" {
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
			http.Error(w, "origin denied", 403)
			return true
		}
		switch r.URL.Path {
		case "/input-post":
			log.Print("NATIVE_CONTENT_FORM_POST_RECEIVED")
			fmt.Fprint(w, `<!doctype html><meta charset=utf-8><a href="/">Synthetic POST received; return</a>`)
			return true
		case "/input-ajax":
			log.Print("NATIVE_CONTENT_AJAX_RECEIVED")
			w.WriteHeader(204)
			return true
		case "/input-event/mouse", "/input-event/focus", "/input-event/keyboard", "/input-event/change", "/input-event/button", "/input-event/frame":
			log.Printf("NATIVE_CONTENT_EVENT category=%s", r.URL.Path[len("/input-event/"):])
			w.WriteHeader(204)
			return true
		}
	}
	return false
}
