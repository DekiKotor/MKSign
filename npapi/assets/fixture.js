(function () {
  'use strict';
  var state = document.mksignFixtureIdentity;
  if (!state) {
    var random = new Uint32Array(4);
    if (window.crypto) window.crypto.getRandomValues(random);
    else random[0] = Math.floor(Math.random() * 4294967296);
    state = document.mksignFixtureIdentity = {id: Array.prototype.join.call(random, '-'), count: 0, plugin: document.getElementById('fixture')};
  }
  state.count++;
  var challenge = 'MKSign-fixture-v1';
  var callbackSeen = false;
  var result = document.getElementById('result');
  function report(stage, value) {
    result.textContent = stage + ': ' + value;
    try {
      var req = new XMLHttpRequest();
      req.open('POST', '/result', true);
      req.setRequestHeader('Content-Type', 'text/plain');
      req.send(stage + ':' + value);
    } catch (e) { /* visual result remains available */ }
  }
  window.fixtureCallback = function (value) {
    callbackSeen = String(value) === challenge;
    return callbackSeen ? 'ACK' : 'REJECT';
  };
  var mode = document.documentMode ? String(document.documentMode) : 'not IE';
  document.getElementById('engine').textContent = 'Document mode: ' + mode;
  report('HTML_JS', mode);
  report('FIXTURE_DOCUMENT', state.id + '; init=' + state.count);
  try { report('JAVA_ENABLED', String(navigator.javaEnabled())); } catch (e) { report('JAVA_ENABLED', 'unavailable'); }
  document.getElementById('ping').onclick = function () {
    var plugin = document.getElementById('fixture');
    var response;
    try {
      response = String(plugin.ping(challenge));
    } catch (e) {
      report('JAVA_CALL', 'BRIDGE_UNAVAILABLE:' + String(e.name || 'Error'));
      return;
    }
    report('JAVA_CALL', response);
    if (response !== 'JAVA_OK') return;
    try {
      var env = String(plugin.environment());
      document.getElementById('javaenv').textContent = env;
      var req = new XMLHttpRequest(); req.open('POST', '/result', true); req.setRequestHeader('Content-Type', 'text/plain'); req.send('JAVA_ENV:' + env);
    } catch (e) {
      document.getElementById('javaenv').textContent = 'Environment evidence unavailable';
      var req = new XMLHttpRequest(); req.open('POST', '/result', true); req.setRequestHeader('Content-Type', 'text/plain'); req.send('JAVA_ENV:UNAVAILABLE:' + String(e.name || 'Error'));
    }
  };
  document.getElementById('roundtrip').onclick = function () {
    report('FIXTURE_CONTINUITY', state.id + '; init=' + state.count + '; same_plugin_element=' + (state.plugin === document.getElementById('fixture')));
    callbackSeen = false;
    try {
      var response = String(document.getElementById('fixture').roundtrip(challenge));
      report('LIVECONNECT', response === 'ROUNDTRIP_PASS' && callbackSeen ? 'ROUNDTRIP_PASS' : 'NOT_PASS:' + response);
    } catch (e) { report('LIVECONNECT', 'BRIDGE_UNAVAILABLE'); }
  };
}());
