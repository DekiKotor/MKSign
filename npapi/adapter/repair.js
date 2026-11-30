/* MKSign local DOM-only adapter. Never read field values or submit forms. */
function repairLogin(d) {
    var origin = "https://etax-fl.ujp.gov.mk";
    if (!d || !d.location || d.location.origin !== origin) return "SKIP_ORIGIN";
    var forms = Array.prototype.filter.call(d.forms, function(f) {
        return f.getAttribute("id") === "login" && f.getAttribute("name") === "login";
    });
    if (forms.length !== 1) return "SKIP_FORM";
    var f = forms[0];
    if (d.getElementById("login") !== f || d.querySelectorAll('[id="login"]').length !== 1) return "SKIP_ID";
    var a = d.createElement("a");
    a.href = f.action;
    if (String(f.method).toLowerCase() !== "post" || a.protocol !== "https:" ||
        a.host !== d.location.host || a.username || a.password) return "SKIP_DESTINATION";
    var expected = [["userName", "text"], ["password", "password"], ["j_captcha_response", "text"], ["Submit", "submit"]];
    var controls = [];
    for (var i=0;i<expected.length;i++) {
        var m = d.querySelectorAll('input[name="'+expected[i][0]+'"]');
        if (m.length !== 1) return "SKIP_CONTROL";
        var e = m[0];
        if (e.type !== expected[i][1] || (e.form && e.form !== f) ||
            ["formaction", "formmethod", "formtarget", "formenctype", "formnovalidate"].some(function(k){return e.hasAttribute(k);})) return "SKIP_CONFLICT";
        if (e.hasAttribute("form") && e.getAttribute("form") !== "login") return "SKIP_CONFLICT";
        controls.push(e);
    }
    if (controls.every(function(e){return e.form === f;})) return "ALREADY_ASSOCIATED";
    var old = controls.map(function(e){return e.getAttribute("form");});
    try {
        controls.forEach(function(e){if(e.form !== f) e.setAttribute("form","login");});
        if (!controls.every(function(e){return e.form === f;})) throw new Error("association");
    } catch (err) {
        controls.forEach(function(e,i){if(old[i] === null) e.removeAttribute("form"); else e.setAttribute("form",old[i]);});
        return "REPAIR_FAILED";
    }
    return "FORM_REPAIR_PASS";
}
