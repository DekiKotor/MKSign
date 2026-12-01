/* MKSign native XUL presentation module. No network or runtime policy changes. */
(function(root, factory) {
  if (typeof module === 'object' && module.exports) module.exports = factory();
  else root.MKSignShell = factory();
}(this, function() {
  'use strict';
  var NS = 'http://www.mozilla.org/keymaster/gatekeeper/there.is.only.xul';
  var CHROME = ['toolbar-menubar', 'TabsToolbar', 'nav-bar', 'PersonalToolbar', 'addon-bar'];
  var strings = {
    en: {browser:'Browser mode', application:'Application mode', settings:'Settings', back:'Back', reload:'Reload', language:'Language', blocked:'Live site unavailable under the current execution policy'},
    mk: {browser:'Режим на прелистувач', application:'Режим на апликација', settings:'Поставки', back:'Назад', reload:'Освежи', language:'Јазик', blocked:'Веб-страницата не е достапна според тековната безбедносна политика'}
  };
  function xul(doc, name, attrs) {
    var node = doc.createElementNS(NS, name);
    Object.keys(attrs || {}).forEach(function(key) { node.setAttribute(key, attrs[key]); });
    return node;
  }
  function contains(parent, child) {
    while (child) { if (parent === child) return true; child = child.parentNode; }
    return false;
  }
  function snapshot(node) {
    return {node:node, present:node.hasAttribute('collapsed'), value:node.getAttribute('collapsed')};
  }
  function restore(entry) {
    if (entry.present) entry.node.setAttribute('collapsed', entry.value);
    else entry.node.removeAttribute('collapsed');
  }
  function makeModeController(doc, toolbar, content, chromeIds, onChange) {
    var mode = 'browser', saved = [], destroyed = false;
    function setMode(next) {
      if (destroyed) throw new Error('Controller destroyed');
      if (next !== 'application' && next !== 'browser') throw new Error('Invalid mode');
      if (next === mode) return;
      if (next === 'application') {
        saved = [];
        (chromeIds || CHROME).forEach(function(id) {
          var el = doc.getElementById(id);
          if (!el || contains(el, toolbar) || contains(el, content) || contains(content, el)) return;
          if (saved.some(function(entry) { return entry.node === el; })) return;
          saved.push(snapshot(el));
          el.setAttribute('collapsed', 'true');
        });
      } else { saved.forEach(restore); saved = []; }
      mode = next;
      toolbar.setAttribute('data-mode', mode);
      if (onChange) onChange(mode);
    }
    return {setMode:setMode, getMode:function(){return mode;}, toggle:function(){setMode(mode === 'application' ? 'browser' : 'application');}, destroy:function(){if(destroyed)return; saved.forEach(restore);saved=[];destroyed=true;}};
  }
  /* Adapter contract: host supplies validated profile display records and all privileged actions.
     No URL is loaded here. Policy remains in existing host code. */
  function mount(win, host) {
    var doc = win.document;
    if (doc.getElementById('mksign-native-toolbar')) throw new Error('MKSign toolbar already mounted');
    var toolbox = doc.getElementById(host.toolboxId || 'navigator-toolbox');
    var content = doc.getElementById(host.contentId || 'browser');
    if (!toolbox || !content || contains(content, toolbox)) throw new Error('Native browser anchors unavailable');
    ['listProfiles','activateProfile','openSettings','back','reload','saveMode','saveLanguage','getActiveProfileId'].forEach(function(key){if(typeof host[key] !== 'function') throw new Error('Missing host adapter: '+key);});
    var lang = host.language === 'en' ? 'en' : 'mk';
    var bar = xul(doc, 'toolbar', {id:'mksign-native-toolbar', class:'mksign-native-toolbar', 'data-mode':'browser', align:'center', customizable:'false'});
    var app = xul(doc, 'hbox', {class:'mksign-app-controls', align:'center', flex:'1'});
    var brand = xul(doc,'label',{class:'mksign-brand',value:'MKSign'});
    var links = xul(doc,'hbox',{class:'mksign-links',align:'center'});
    var overflow = xul(doc,'toolbarbutton',{class:'mksign-control mksign-overflow',type:'menu',label:'…'});
    var popup = xul(doc,'menupopup',{}); overflow.appendChild(popup);
    function button(parent, cls, label, action) {
      var b = xul(doc,'toolbarbutton',{class:cls,label:label});
      b.addEventListener('command',action,false); parent.appendChild(b);return b;
    }
    bar.appendChild(brand);bar.appendChild(app);
    var back = button(app,'mksign-control mksign-nav','‹',function(){host.back();});
    var reload = button(app,'mksign-control mksign-nav','↻',function(){host.reload();});
    app.appendChild(links);app.appendChild(overflow);
    bar.appendChild(xul(doc,'spacer',{flex:'1'}));
    var scopeButton = typeof host.toggleScope==='function'?button(bar,'mksign-control mksign-scope','',function(){host.toggleScope();}):null;
    var initialize = typeof host.initializeJava==='function'?button(bar,'mksign-control mksign-initialize-java','',function(){host.initializeJava();}):null;
    var settings = button(bar,'mksign-control mksign-settings','',function(){host.openSettings();});
    var language = button(bar,'mksign-control mksign-language','',function(){lang=lang==='mk'?'en':'mk';host.saveLanguage(lang);update();});
    var toggle = button(bar,'mksign-control mksign-mode','',function(){controller.toggle();});
    toolbox.insertBefore(bar,toolbox.firstChild);
    var controller = makeModeController(doc,bar,content,host.chromeIds,function(mode){host.saveMode(mode);update();});
    var records = [];
    function update() {
      var s=strings[lang];
      if(typeof host.brandLabel==='function')brand.setAttribute('value',host.brandLabel(lang));
      if(typeof host.scopeHint==='function')brand.setAttribute('tooltiptext',host.scopeHint(lang));
      if(scopeButton){scopeButton.setAttribute('collapsed',host.scopeAvailable()?'false':'true');scopeButton.setAttribute('label',host.scopeLabel(lang));}
      if(initialize){
        initialize.setAttribute('label',lang==='mk'?'Иницијализирај Java':'Initialize Java');
        initialize.setAttribute('tooltiptext',lang==='mk'?'Потребно пред првата употреба на Java; повторете само ако е потребно.':'Required before first Java use; repeat only if needed.');
      }
      settings.setAttribute('label',s.settings); language.setAttribute('label',lang.toUpperCase()+' / '+(lang==='mk'?'EN':'MK'));
      language.setAttribute('tooltiptext',s.language);
      toggle.setAttribute('label',controller.getMode()==='application'?s.browser:s.application);
      back.setAttribute('tooltiptext',s.back);reload.setAttribute('tooltiptext',s.reload);
      overflow.setAttribute('tooltiptext',lang==='mk'?'Повеќе веб-страници':'More websites');
      var active=host.getActiveProfileId();
      records.forEach(function(r){r.node.setAttribute('data-active',r.id===active?'true':'false');if(r.id===active)r.node.setAttribute('aria-current','page');else r.node.removeAttribute('aria-current');});
    }
    function clear(node){while(node.firstChild)node.removeChild(node.firstChild);}
    function refreshProfiles(){
      clear(links);clear(popup);records=[];
      var profiles=host.listProfiles();
      if(!Array.isArray(profiles))throw new Error('Profiles must be a validated array');
      var visible=profiles.filter(function(p){return p && p.enabled !== false;});
      visible.forEach(function(p,index){
        // URL is display-only. The host resolves the ID and enforces the policy at activation.
        if(typeof p.id!=='string'||!p.id||typeof p.url!=='string'||typeof p.label!=='string')throw new Error('Invalid profile display record');
        var node=xul(doc,index<2?'toolbarbutton':'menuitem',{class:index<2?'mksign-site-link':'mksign-overflow-link',label:p.label,tooltiptext:p.url});
        node.addEventListener('command',function(){host.activateProfile(p.id);},false);
        (index<2?links:popup).appendChild(node);records.push({id:p.id,node:node});
      });
      overflow.setAttribute('collapsed',visible.length>2?'false':'true');update();
    }
    try {refreshProfiles();controller.setMode(host.startupMode==='browser'?'browser':'application');update();}
    catch(e){controller.destroy();bar.parentNode.removeChild(bar);throw e;}
    return {refreshProfiles:refreshProfiles,refreshStatus:update,setMode:controller.setMode,getMode:controller.getMode,setLanguage:function(next){if(next!=='mk'&&next!=='en')throw new Error('Invalid language');lang=next;update();},destroy:function(){controller.destroy();if(bar.parentNode)bar.parentNode.removeChild(bar);}};
  }
  return {mount:mount,makeModeController:makeModeController,chromeIds:CHROME.slice()};
}));
