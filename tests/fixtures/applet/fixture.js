"use strict";
let callbackSeen = false;
window.fixtureCallback = function (challenge) {
    callbackSeen = challenge === "mk-fixture-v1";
    return callbackSeen ? "ACK" : "REJECT";
};
document.getElementById("probe").onclick = function () {
    callbackSeen = false;
    let result;
    try {
        const reply = document.getElementById("fixture").echo("mk-fixture-v1");
        result = callbackSeen && String(reply) === "JS_ROUNDTRIP:ACK" ? "ROUNDTRIP_PASS" : String(reply);
    } catch (error) {
        result = "BRIDGE_UNAVAILABLE";
    }
    document.getElementById("result").textContent = result;
};
