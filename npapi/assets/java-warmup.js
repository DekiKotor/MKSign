/* Local synthetic applet; never accesses a token or institution. */
(function () {
  'use strict';
  var status = document.getElementById('startup-status');
  var plugin = document.getElementById('fixture');
  var challenge = 'MKSign-fixture-v1';
  var callbackSeen = false;
  var deadline = Date.now() + 120000;
  window.fixtureCallback = function (value) {
    callbackSeen = String(value) === challenge;
    return callbackSeen ? 'ACK' : 'REJECT';
  };
  function finish(state, message) {
    status.setAttribute('data-state', state);
    status.textContent = message;
  }
  function poll() {
    if (Date.now() >= deadline) {
      finish('failed', 'Java did not initialize. Check native Java prompts; click the institution shortcut to retry. / Java не се стартуваше.');
      return;
    }
    try {
      if (String(plugin.ping(challenge)) === 'JAVA_OK') {
        if (String(plugin.runtime()) !== '1.8.0_291') {
          finish('failed', 'Unexpected Java version. / Неочекувана верзија на Java.');
          return;
        }
        callbackSeen = false;
        if (String(plugin.roundtrip(challenge)) === 'ROUNDTRIP_PASS' && callbackSeen) {
          finish('ready', 'Java initialized; checking private runtime. / Java е стартувана.');
          return;
        }
      }
    } catch (e) { /* plug-in or native prompt may still be starting */ }
    window.setTimeout(poll, 750);
  }
  window.setTimeout(poll, 750);
}());
