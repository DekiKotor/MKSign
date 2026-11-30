/* Bootstrapped Pale Moon extension: only document lifecycle hooks and scoped popup permissions. */
var Cc = Components.classes, Ci = Components.interfaces, Cu = Components.utils;
Cu.import("resource://gre/modules/Services.jsm");
var active = false;
var registered = false;
var attached = new WeakSet();
var allowed = ["https://etax-fl.ujp.gov.mk/", "https://etax.ujp.gov.mk/", "https://e-ujp.ujp.gov.mk/"];
function report(s) { Services.console.logStringMessage("MKSIGN_P13 " + s); }
function candidate(d) {
    try { return d && d.nodeType === 9 && d.location && d.location.origin === "https://etax-fl.ujp.gov.mk" && d.nodePrincipal.URI && d.nodePrincipal.URI.scheme === "https" && d.nodePrincipal.URI.host === "etax-fl.ujp.gov.mk"; }
    catch (e) { return false; }
}
function apply(d) {
    if (!active || !candidate(d)) return;
    try {
        var result = repairLogin(d);
        if (result === "FORM_REPAIR_PASS") report(result);
        else if (result === "REPAIR_FAILED") report(result);
    } catch (e) { report("ADAPTER_ERROR"); }
}
function watch(d) {
    if (!active || !candidate(d)) return;
    if (d.readyState !== "loading") apply(d);
    if (attached.has(d)) return;
    attached.add(d);
    d.addEventListener("DOMContentLoaded", function(event) {
        if(event.target === d) apply(d);
    }, false);
    var w = d.defaultView;
    if (w) w.addEventListener("pageshow", function(event) {
        if(event.target === d) apply(d);
    }, false);
}
var observer = {observe:function(subject,topic,data) {
    if (topic === "document-element-inserted") watch(subject);
}};
function scan(w) {
    try { watch(w.document); } catch(e) {}
    try { for(var i=0;i<w.frames.length;i++) scan(w.frames[i]); } catch(e) {}
}
function startup(data, reason) {
    active = true;
    Services.obs.addObserver(observer,"document-element-inserted",false);
    registered = true;
    // Permissions are stored only in the dedicated MKSign browser profile.
    try {
        allowed.forEach(function(u) {
            var uri = Services.io.newURI(u,null,null);
            Services.perms.add(uri,"popup",Ci.nsIPermissionManager.ALLOW_ACTION);
        });
        report("UJP_POPUP_PERMISSIONS_READY");
    } catch(e) { report("UJP_POPUP_PERMISSIONS_UNAVAILABLE"); }
    var wins = Services.wm.getEnumerator("navigator:browser");
    while(wins.hasMoreElements()) {
        var win = wins.getNext();
        if(win.gBrowser) {
            for(var i=0;i<win.gBrowser.browsers.length;i++) {
                try { scan(win.gBrowser.browsers[i].contentWindow); } catch(e) {}
            }
        }
    }
    report("ADAPTER_STARTED");
}
function shutdown(data, reason) {
    active = false;
    if(registered) { Services.obs.removeObserver(observer,"document-element-inserted"); registered=false; }
}
function install(data,reason) {}
function uninstall(data,reason) {}
