(function () {
    'use strict';
    var app = document.getElementById('application');
    var browser = document.getElementById('institution-browser');
    var frame = document.getElementById('institution-session');
    var picker = document.getElementById('institution-picker');
    var selected = document.getElementById('selected-url');
    var mode = document.getElementById('switch-mode');
    var mk = document.documentElement.lang === 'mk';
    function show(browsing) {
        app.hidden = browsing;
        browser.hidden = !browsing;
        mode.textContent = browsing ? (mk ? 'Апликација' : 'Application') : (mk ? 'Прелистувач' : 'Browser');
    }
    mode.onclick = function () { if (frame.hasAttribute('src')) show(browser.hidden); };
    picker.onchange = function () { selected.textContent = picker.options[picker.selectedIndex].textContent; };
    document.getElementById('open-institution').onclick = function () {
        var req = new XMLHttpRequest();
        req.open('POST', '/institution/open');
        req.setRequestHeader('Content-Type', 'application/x-www-form-urlencoded');
        req.onload = function () {
            if (req.status !== 204) { document.getElementById('open-result').textContent = mk ? 'Изборот не е зачуван.' : 'Could not save selection.'; return; }
            if (!frame.hasAttribute('src') || frame.getAttribute('data-profile') !== picker.value) {
                frame.setAttribute('data-profile', picker.value);
                frame.src = '/institution/fixture?id=' + encodeURIComponent(picker.value);
            }
            show(true);
        };
        req.send('nonce=' + encodeURIComponent(document.getElementById('institution-nonce').value) + '&id=' + encodeURIComponent(picker.value));
    };
    document.getElementById('institution-back').onclick = function () { frame.contentWindow.history.back(); };
    document.getElementById('institution-forward').onclick = function () { frame.contentWindow.history.forward(); };
    document.getElementById('institution-reload').onclick = function () { frame.contentWindow.location.reload(); };
    document.getElementById('institution-close').onclick = function () { frame.removeAttribute('src');frame.removeAttribute('data-profile');show(false); };
    document.getElementById('token-diagnostics').onclick = function () {
        var req = new XMLHttpRequest();
        req.open('POST', '/diagnostics/token');
        req.setRequestHeader('Content-Type', 'application/x-www-form-urlencoded');
        req.onload = function () { document.getElementById('token-result').textContent = req.responseText; };
        req.send('nonce=' + encodeURIComponent(document.getElementById('institution-nonce').value));
    };
}());
