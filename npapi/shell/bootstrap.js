/* Privileged adapter. The webpage never receives the host or its nonce. */
var Cu=Components.utils, Cc=Components.classes, Ci=Components.interfaces;
Cu.import('resource://gre/modules/Services.jsm');
var prefix='extensions.mksign.native.';
var mounts=[], pending=[], active=false;
var base='chrome://mksign-native/content/';
function get(k,d){try{return Services.prefs.getCharPref(prefix+k);}catch(e){return d;}}
function set(k,v){Services.prefs.setCharPref(prefix+k,v);}
function log(s){Services.console.logStringMessage('MKSIGN_NATIVE '+s);}
var exitProbe=get('exitprobe',''), exitObserver=null, exitTopics=['quit-application-requested','quit-application-granted','quit-application','profile-before-change','domwindowclosed'];
function exitReport(event){
 if(!exitProbe)return;
 try{
  var x=Cc['@mozilla.org/xmlextras/xmlhttprequest;1'].createInstance(Ci.nsIXMLHttpRequest);
  x.open('POST',get('origin','')+'/lifecycle',true);
  x.setRequestHeader('Content-Type','application/x-www-form-urlencoded');
  x.send('nonce='+encodeURIComponent(get('nonce',''))+'&event='+encodeURIComponent(event));
 }catch(e){log('EXIT_DIAG_REPORT_FAILED '+event);}
}
function exitCheck(w){
 var b=w.gBrowser;
 if(!b)return;
 function check(e){
  if(!e.target||!e.target.location||e.target.location.prePath===get('origin',''))return;
  try{
   if(e.target.location.origin!==get('origin',''))return;
   var n=e.target.defaultView.navigator;
   var ok=!n.javaEnabled()&&!Array.prototype.some.call(n.mimeTypes,function(m){return /^application\/x-java/i.test(m.type)&&m.enabledPlugin;});
   exitReport(ok?'java-disabled':'java-check-failed');
  }catch(e){exitReport('java-check-failed');}
 }
 b.addEventListener('DOMContentLoaded',check,true);
}
var policyReports=0;
function policyReport(detail,count){
 if(policyReports>=128)return;
 policyReports++;
 try{
  var x=Cc['@mozilla.org/xmlextras/xmlhttprequest;1'].createInstance(Ci.nsIXMLHttpRequest);
  x.open('POST',get('origin','')+'/policy-report',true);
  x.setRequestHeader('Content-Type','application/x-www-form-urlencoded');
  x.send('nonce='+encodeURIComponent(get('nonce',''))+'&detail='+encodeURIComponent(detail)+'&count='+count);
 }catch(e){}
}
var liveGuard=null, javaWarmupComplete=false, javaWarmupOwner=null;
function installLiveGuard(){
 var local=get('origin',''), port=Number(local.split(':').pop()), p=Services.prefs;
 var javaAcceptance=p.prefIsLocked(prefix+'javaacceptance')&&get('javaacceptance','')==='true';
 var expect={
 'plugin.disable':!javaAcceptance,'plugin.scan.plid.all':false,'plugin.default.state':0,'plugin.state.java':javaAcceptance?2:0,
 'network.proxy.type':1,'network.proxy.http':'127.0.0.1','network.proxy.ssl':'127.0.0.1','network.proxy.ftp':'127.0.0.1',
 'network.proxy.http_port':port,'network.proxy.ssl_port':port,'network.proxy.ftp_port':port,
 'network.proxy.no_proxies_on':'','network.proxy.share_proxy_settings':false,'network.proxy.socks':'',
 'network.proxy.autoconfig_url':'','network.proxy.allow_hijacking_localhost':true,
 'dom.disable_open_during_load':true,'browser.link.open_newwindow':2,
 'network.protocol-handler.external-default':false,'network.protocol-handler.expose-all':false,
 'network.protocol-handler.expose.http':true,'network.protocol-handler.expose.https':true,
 'network.protocol-handler.expose.javascript':true,'network.protocol-handler.expose.about':true,
 'network.protocol-handler.external.http':false,'network.protocol-handler.external.https':false,
 'network.protocol-handler.external.javascript':false,'network.protocol-handler.external.about':false
 };
 function check(group, report){
  var ok=true;
  Object.keys(expect).forEach(function(k){
   if(group && (k.indexOf('plugin.')===0)!==(group==='plugin'))return;
   var v=expect[k], actual, exists=true, lock=false;
   try{lock=p.prefIsLocked(k);actual=typeof v==='boolean'?p.getBoolPref(k):typeof v==='number'?p.getIntPref(k):p.getCharPref(k);}catch(e){exists=false;}
   if(!exists||!lock||actual!==v){ok=false;if(report)log('PAGE_PREF_FAIL '+k+' expected='+v+' actual='+actual+' exists='+exists+' locked='+lock);}
  });
  return ok;
 }
 function locked(){return check(null,false);}
 function attest(plugin,proxy,nav){
  log('PAGE_ATTESTATION_ATTEMPT');
  var x=Cc['@mozilla.org/xmlextras/xmlhttprequest;1'].createInstance(Ci.nsIXMLHttpRequest);
  x.open('POST',local+'/policy',true);x.setRequestHeader('Content-Type','application/x-www-form-urlencoded');
  if(javaAcceptance)x.setRequestHeader('X-MKSign-Policy-Mode','java-acceptance');
  x.onload=function(){log('PAGE_ATTESTATION_HTTP status='+x.status);if(liveGuard&&x.status===204){liveGuard.ready=true;log('LIVE_PAGE_POLICY_LOCKED=true');}};
  x.onerror=function(){log('PAGE_ATTESTATION_NETWORK_ERROR');};
  x.send('nonce='+encodeURIComponent(get('nonce',''))+'&chrome=true&plugin='+plugin+'&proxy='+proxy+'&navigation='+nav);
 }
 var issuer=get('issuer','');
 if(!exitProbe){
  if(!issuer){log('PAGE_NSS_ISSUER_MISSING');return;}
  try{Cc['@mozilla.org/security/x509certdb;1'].getService(Ci.nsIX509CertDB).addCertFromBase64(issuer,',,','MKSign EV R36 intermediate');}
  catch(e){log('PAGE_NSS_ISSUER_FAILED');return;}
  log('PAGE_NSS_INTERMEDIATE_STAGED');
 }
 log('PAGE_CHROME_INITIALIZED');
 var plugin=check('plugin',true), proxy=check('proxy',true);
 log('PAGE_PLUGIN_POLICY_CHECK='+plugin);log('PAGE_PROXY_POLICY_CHECK='+proxy);
 if(!plugin||!proxy){attest(plugin,proxy,false);return;}
 var scope={};
 Cc['@mozilla.org/moz/jssubscript-loader;1'].getService(Ci.mozIJSSubScriptLoader).loadSubScript(base+'live-policy.js',scope,'UTF-8');
 if(javaAcceptance){if(!p.prefIsLocked(prefix+'customJavaSites'))throw new Error('Missing locked Java site policy');scope.configureCustomSites(JSON.parse(get('customJavaSites','[]')));}
 var cp=Ci.nsIContentPolicy, cid=Components.ID('{37056afd-34f9-4cb7-a185-a087cf63476f}'), contract='@mksign.local/page-policy;1';
 var fixture=p.prefIsLocked(prefix+'inputfixture')&&get('inputfixture','')==='true';
 function isSystem(principal){return Services.scriptSecurityManager.isSystemPrincipal(principal);}
 function sourceOf(principal,origin){return scope.pageSource(principal,origin,isSystem);}
 function permit(uri,type,source,mime){
  return locked()&&scope.pageAllows(uri,type,local,cp,source,fixture,javaAcceptance,mime);
 }
 var pendingDenials=scope.newDenialQueue(), flush=null;
 var allowRegistrationOnly=exitProbe==='R1'&&p.prefIsLocked(prefix+'exitprobe')&&get('exitprobe','')==='R1';
 var tools={};
 Cu.import('resource://gre/modules/XPCOMUtils.jsm',tools);
 function decide(type,uri,origin,context,mime,extra,principal){
  if(allowRegistrationOnly)return cp.ACCEPT;
  try{
   if(locked() && principal && Services.scriptSecurityManager.isSystemPrincipal(principal) &&
      uri && (uri.scheme==='chrome'||uri.scheme==='resource'))return cp.ACCEPT;
   var source=sourceOf(principal,origin);
   if(!principal&&!source&&context){
    try{var node=context.QueryInterface(Ci.nsIDOMNode);source=sourceOf(node.nodePrincipal||(node.ownerDocument&&node.ownerDocument.nodePrincipal));}catch(ignored){}
   }
   if(permit(uri,type,source,mime))return cp.ACCEPT;
   pendingDenials.add(uri,type,principal?'principal-present':'no-principal','outside-policy');
  }catch(e){pendingDenials.add(null,type,'unknown','callback-exception');}
  return cp.REJECT_REQUEST;
 }
 var obj={QueryInterface:tools.XPCOMUtils.generateQI([cp]),shouldLoad:decide,shouldProcess:decide};
 var factory={
  QueryInterface:tools.XPCOMUtils.generateQI([Ci.nsIFactory]),
  createInstance:function(outer,iid){if(outer!==null)throw Components.results.NS_ERROR_NO_AGGREGATION;return obj.QueryInterface(iid);},
  lockFactory:function(){}
 };
 var reg=Components.manager.QueryInterface(Ci.nsIComponentRegistrar);
 var cat=Cc['@mozilla.org/categorymanager;1'].getService(Ci.nsICategoryManager);
 var useContent=true, useHTTP=!exitProbe||exitProbe==='R3';
 if(useContent){
  reg.registerFactory(cid,'MKSign page policy',contract,factory);
  cat.addCategoryEntry('content-policy',contract,contract,false,true);
 }

 var observer={observe:function(subject,topic){
  try{
   var ch=subject.QueryInterface(Ci.nsIHttpChannel);
   var info=ch.loadInfo, type=info.externalContentPolicyType;
   var source=sourceOf(info.triggeringPrincipal);
   if(!source)source=sourceOf(info.loadingPrincipal);
   else if(source==='trusted-chrome'){var loading=sourceOf(info.loadingPrincipal);if(scope.approvedSource(loading,local,fixture))source=loading;}
   // Only the launcher-owned control requests bypass the fixture's HTTP rules.
   if(ch.URI.prePath===local && (!source||source==='trusted-chrome'))return;
   var javaHint=javaAcceptance && (scope.javaArchive(ch.URI)||ch.URI.spec===local+'/java-startup/fixture.jar')?'application/x-java-applet':'';
   if(!locked()||!scope.pageMethodAllows(ch.requestMethod,ch.URI,type,local,cp,source,fixture,javaAcceptance,javaHint)){
    pendingDenials.add(ch.URI,type,source?'principal-present':'no-principal','http-request');
    ch.cancel(Components.results.NS_ERROR_ABORT);return;
   }
   if(topic!=='http-on-modify-request'){
    var disposition='';
    try{disposition=ch.getResponseHeader('Content-Disposition');}catch(e){}
    var contentType='', status=0;
    try{contentType=ch.contentType;}catch(e){}
    try{status=ch.responseStatus;}catch(e){}
    if(!scope.pageResponseAllows(status,contentType,disposition,type,cp,ch.URI,source,javaAcceptance,local)){
     pendingDenials.add(ch.URI,type,'principal-present','http-response');
     ch.cancel(Components.results.NS_ERROR_ABORT);
    }
   }
  }catch(e){pendingDenials.add(null,null,'unknown','http-exception');try{subject.QueryInterface(Ci.nsIRequest).cancel(Components.results.NS_ERROR_ABORT);}catch(ignored){}}
 }};
 var topics=['http-on-modify-request','http-on-examine-response','http-on-examine-cached-response'];
 if(useHTTP)topics.forEach(function(topic){Services.obs.addObserver(observer,topic,false);});
 if(exitProbe!=='R1'){
  flush=Cc['@mozilla.org/timer;1'].createInstance(Ci.nsITimer);
  flush.initWithCallback({notify:function(){
   pendingDenials.drain().forEach(function(d){log('PAGE_CONTENT_POLICY '+d.key+' count='+d.count);if(exitProbe)exitReport(d.key.indexOf('callback-exception')===0?'policy-callback-exception':'policy-denied-resource');else if(liveGuard&&liveGuard.ready)policyReport(d.key,d.count);});
  }},250,Ci.nsITimer.TYPE_REPEATING_SLACK);
 }
 liveGuard={ready:false,openInstitution:scope.openInstitution,permit:permit,stop:function(){
  if(flush)flush.cancel();
  if(useHTTP)topics.forEach(function(topic){Services.obs.removeObserver(observer,topic);});
  if(useContent){cat.deleteCategoryEntry('content-policy',contract,false);reg.unregisterFactory(cid,factory);}
 }};
 // Exercise the registered policy implementation before arming CONNECT.
 function test(spec,type){return obj.shouldLoad(type,Services.io.newURI(spec,null,null))===cp.ACCEPT;}
 var nav=test('https://etax-fl.ujp.gov.mk/',cp.TYPE_DOCUMENT)&&
    test('https://e-ujp.ujp.gov.mk/ureg/login.seam',cp.TYPE_DOCUMENT)&&
    !test('https://example.invalid/',cp.TYPE_DOCUMENT)&&!test('https://example.invalid/a.js',cp.TYPE_SCRIPT)&&
    !test('https://etax-fl.ujp.gov.mk/other',cp.TYPE_DOCUMENT)&&!test('https://etax-fl.ujp.gov.mk/',cp.TYPE_SUBDOCUMENT);
 log('PAGE_NAVIGATION_POLICY_CHECK='+nav);
 if(exitProbe==='R1'||exitProbe==='R2'){if(exitProbe==='R1'||nav)exitReport('initialized');return;}
 attest(plugin,proxy,nav);
}
var p15Observer=null;
function registerP15Adapter(){
 var scope={}, seen=new WeakSet();
 Cc['@mozilla.org/moz/jssubscript-loader;1'].getService(Ci.mozIJSSubScriptLoader)
   .loadSubScript(base+'p15-repair.js',scope,'UTF-8');
 function relevant(d){
  try{return d&&d.nodeType===9&&d.location.origin==='https://etax-fl.ujp.gov.mk'&&
   d.nodePrincipal.URI.prePath==='https://etax-fl.ujp.gov.mk'&&/^\/{1,2}includes\/left_frame\.jsp$/.test(d.location.pathname);}
  catch(e){return false;}
 }
 function watch(d){
  if(seen.has(d))return;
  var institutionHost='';
  try{if(d.nodeType===9&&['https://etax-fl.ujp.gov.mk','https://e-ujp.ujp.gov.mk'].indexOf(d.nodePrincipal.URI.prePath)!==-1)institutionHost=d.nodePrincipal.URI.asciiHost;}catch(e){}
  if(!institutionHost)return;
  seen.add(d);
  var events={};
  ['mousedown','click','focusin','keydown'].forEach(function(kind){
   d.addEventListener(kind,function(e){
    if(!active||!liveGuard||!liveGuard.ready||!e.isTrusted||events[kind])return;
    events[kind]=true;
    policyReport('native-'+kind+' scheme=https host='+institutionHost+' port=443 category=unknown class=principal-present',1);
   },true);
  });
  if(!relevant(d))return;
  function repair(e){
   if((e&&e.target!==d)||!active||!liveGuard||!liveGuard.ready||!relevant(d))return;
   try{
    var result=scope.repairLogin(d);
    if(result==='FORM_REPAIR_PASS'||result==='REPAIR_FAILED')log('P15_'+result);
   }catch(ignored){log('P15_REPAIR_ERROR');}
  }
  d.addEventListener('DOMContentLoaded',repair,false);
  if(d.defaultView)d.defaultView.addEventListener('pageshow',repair,false);
  if(d.readyState!=='loading')repair();
 }
 p15Observer={observe:function(d){watch(d);}};
 Services.obs.addObserver(p15Observer,'document-element-inserted',false);
 // Historical permission mechanism, but only the known eTax origin.
 // Keep the content policy and the CONNECT allowlist authoritative.
 Services.perms.add(Services.io.newURI('https://etax-fl.ujp.gov.mk/',null,null),'popup',Ci.nsIPermissionManager.ALLOW_ACTION);
}
var generalGuard=null, generalAttested=false, generalStarting=false, startupSiteChosen=false;
function generalMode(){return Services.prefs.prefIsLocked(prefix+'general')&&get('general','')==='true';}
function generalQuit(){Cc['@mozilla.org/toolkit/app-startup;1'].getService(Ci.nsIAppStartup).quit(Ci.nsIAppStartup.eAttemptQuit);}
function installGeneralGuard(){
 var p=Services.prefs, mode=get('generalScope',''), control=get('generalOrigin',''), profiles=JSON.parse(get('generalSites','[]')), origins=[];
 var keys=['general','generalScope','generalTarget','generalSites','generalOrigin','generalToken','generalMode','generalLanguage'];
 if(!keys.every(function(k){return p.prefIsLocked(prefix+k);})||(mode!=='default'&&mode!=='full'))throw new Error('General config not locked');
 function locked(){try{return p.prefIsLocked('plugin.disable')&&p.getBoolPref('plugin.disable')&&p.prefIsLocked('plugin.scan.plid.all')&&!p.getBoolPref('plugin.scan.plid.all')&&p.prefIsLocked('plugin.default.state')&&p.getIntPref('plugin.default.state')===0&&p.prefIsLocked('plugin.state.java')&&p.getIntPref('plugin.state.java')===0&&p.prefIsLocked('network.proxy.type')&&p.getIntPref('network.proxy.type')===0;}catch(e){return false;}}
 if(!locked())throw new Error('General plugin policy not locked');
 profiles.forEach(function(x){var uri=Services.io.newURI(x.url,null,null);if(uri.scheme!=='http'&&uri.scheme!=='https')throw new Error('Invalid general shortcut');if(origins.indexOf(uri.prePath)===-1)origins.push(uri.prePath);});
 var scope={};Cc['@mozilla.org/moz/jssubscript-loader;1'].getService(Ci.mozIJSSubScriptLoader).loadSubScript(base+'general-policy.js',scope,'UTF-8');
 var cp=Ci.nsIContentPolicy, reg=Components.manager.QueryInterface(Ci.nsIComponentRegistrar), cat=Cc['@mozilla.org/categorymanager;1'].getService(Ci.nsICategoryManager), contract='@mksign.local/general-policy;1', cid=Components.ID('{d1d3cc4a-1c3e-4bde-9429-f36e88a02d54}');
 function principalSystem(x){try{return !!x&&Services.scriptSecurityManager.isSystemPrincipal(x);}catch(e){return false;}}
 function typeName(t){if(t===cp.TYPE_DOCUMENT)return 'document';if(t===cp.TYPE_OBJECT||t===cp.TYPE_OBJECT_SUBREQUEST)return 'plugin';return 'resource';}
 function permit(uri,t,system,source){return locked()&&scope.MKSignGeneralPolicy.allows(mode,origins,control,uri,typeName(t),t===cp.TYPE_DOCUMENT,system,source||'');}
 function decide(t,uri,origin,context,mime,extra,principal){
  try{var system=principalSystem(principal);if(!principal&&origin&&(origin.scheme==='chrome'||origin.scheme==='resource'))system=true;return permit(uri,t,system,origin&&origin.prePath)?cp.ACCEPT:cp.REJECT_REQUEST;}catch(e){return cp.REJECT_REQUEST;}
 }
 var obj={QueryInterface:function(iid){if(iid.equals(Ci.nsIContentPolicy)||iid.equals(Ci.nsISupports))return this;throw Components.results.NS_ERROR_NO_INTERFACE;},shouldLoad:decide,shouldProcess:decide};
 var factory={QueryInterface:function(iid){if(iid.equals(Ci.nsIFactory)||iid.equals(Ci.nsISupports))return this;throw Components.results.NS_ERROR_NO_INTERFACE;},createInstance:function(outer,iid){if(outer)throw Components.results.NS_ERROR_NO_AGGREGATION;return obj.QueryInterface(iid);},lockFactory:function(){}};
 var observer={observe:function(subject,topic){try{
  var ch=subject.QueryInterface(Ci.nsIHttpChannel),li=null,t=0,principal=null,source='';
  try{li=ch.loadInfo;t=li.externalContentPolicyType;principal=li.triggeringPrincipal||li.loadingPrincipal;source=principal&&principal.URI&&principal.URI.prePath||'';}catch(ignored){}
  var system=principalSystem(principal);
  // Some ordinary Pale Moon channels have no content-policy type. Full mode
  // has no institutional origin restriction; keep control requests fail closed.
  if(!locked()||!scope.MKSignGeneralPolicy.httpAllows(mode,origins,control,ch.URI,t?typeName(t):'',system,source))ch.cancel(Components.results.NS_BINDING_ABORTED);
 }catch(e){try{subject.QueryInterface(Ci.nsIRequest).cancel(Components.results.NS_BINDING_ABORTED);}catch(ignored){}}}};
 reg.registerFactory(cid,'MKSign general browser policy',contract,factory);cat.addCategoryEntry('content-policy',contract,contract,false,true);Services.obs.addObserver(observer,'http-on-modify-request',false);
 generalGuard={mode:mode,profiles:profiles,locked:locked,permit:permit,stop:function(){Services.obs.removeObserver(observer,'http-on-modify-request');cat.deleteCategoryEntry('content-policy',contract,false);reg.unregisterFactory(cid,factory);}};
 if(!permit(Services.io.newURI('https://example.invalid/',null,null),cp.TYPE_DOCUMENT,true,'')&&mode==='full')throw new Error('Full policy self-check failed');
}
function attachGeneral(w,scope){
 if(!generalGuard||!generalGuard.locked()){generalQuit();return;}
 var d=w.document,styles=w.QueryInterface(Ci.nsIInterfaceRequestor).getInterface(Ci.nsIDOMWindowUtils),sheet=Services.io.newURI(base+'mksign-shell.css',null,null),ui;
 styles.loadSheet(sheet,styles.AUTHOR_SHEET);
 try{var title=generalGuard.mode==='full'?'MKSign Full Browsing':'MKSign Websites';d.documentElement.setAttribute('titlemodifier',title);d.documentElement.setAttribute('titlemodifier_normal',title);if(typeof w.gBrowser.updateTitlebar==='function')w.gBrowser.updateTitlebar();}catch(e){}
 function notice(s){Services.prompt.alert(w,'MKSign',s);}
 function open(url){var uri=Services.io.newURI(url,null,null);if(!generalGuard.permit(uri,Ci.nsIContentPolicy.TYPE_DOCUMENT,true,'')){notice('Navigation outside the selected scope is blocked.');return;}w.gBrowser.selectedBrowser.loadURIWithFlags(url,{flags:0,triggeringPrincipal:Services.scriptSecurityManager.getSystemPrincipal()});}
 function windowAction(action,id){
  if(generalGuard.mode==='full'&&!Services.prompt.confirm(w,'MKSign',get('generalLanguage','mk')==='mk'?'\u041f\u0440\u0435\u043c\u0438\u043d\u0438 \u0432\u043e \u0438\u043d\u0441\u0442\u0438\u0442\u0443\u0446\u0438\u043e\u043d\u0430\u043b\u0435\u043d \u0440\u0435\u0436\u0438\u043c \u043f\u0440\u0438 \u0441\u043b\u0435\u0434\u043d\u043e\u0442\u043e \u0441\u0442\u0430\u0440\u0442\u0443\u0432\u0430\u045a\u0435? \u0417\u0430\u0442\u0432\u043e\u0440\u0435\u0442\u0435 \u0433\u043e MKSign \u043d\u043e\u0440\u043c\u0430\u043b\u043d\u043e \u0438 \u043f\u043e\u0432\u0442\u043e\u0440\u043d\u043e \u0441\u0442\u0430\u0440\u0442\u0443\u0432\u0430\u0458\u0442\u0435 \u0433\u043e.':'Switch to configured-site mode for the next launch? Close MKSign normally and reopen it. Full MKSign Settings are available there.'))return;
  var x=Cc['@mozilla.org/xmlextras/xmlhttprequest;1'].createInstance(Ci.nsIXMLHttpRequest);
  x.open('POST',get('generalOrigin','')+'/general/window',true);x.setRequestHeader('Content-Type','application/x-www-form-urlencoded');x.timeout=5000;
  x.onload=function(){if(x.status!==200)notice('MKSign: '+x.status+' '+x.responseText);else if(generalGuard.mode==='full'||x.responseText.indexOf('Select ')===0)notice(x.responseText);};x.onerror=x.ontimeout=function(){notice('MKSign institutional window unavailable.');};x.send('nonce='+encodeURIComponent(get('generalToken',''))+'&action='+encodeURIComponent(action)+(id?'&id='+encodeURIComponent(id):''));
 }
 function backToInstitutions(){windowAction('return');}
 var host={language:get('generalLanguage','mk'),startupMode:generalGuard.mode==='full'?'browser':get('generalMode','application'),
  brandLabel:function(lang){return generalGuard.mode==='full'?(lang==='mk'?'MKSign \u2014 \u0426\u0435\u043b\u043e\u0441\u043d\u043e \u043f\u0440\u0435\u043b\u0438\u0441\u0442\u0443\u0432\u0430\u045a\u0435':'MKSign \u2014 Full Browsing'):(lang==='mk'?'MKSign \u2014 \u0412\u0435\u0431-\u0441\u0442\u0440\u0430\u043d\u0438\u0446\u0438':'MKSign \u2014 Websites');},
  scopeHint:function(lang){return lang==='mk'?'Java \u0435 \u0438\u0441\u043a\u043b\u0443\u0447\u0435\u043d\u0430 \u0432\u043e \u043e\u0432\u043e\u0458 \u043f\u0440\u043e\u0437\u043e\u0440\u0435\u0446.':'Java is disabled in this window.';},
  listProfiles:function(){return generalGuard.profiles.slice();},activateProfile:function(id){var p=generalGuard.profiles.filter(function(x){return x.id===id;})[0];if(p&&p.enabled){if(generalGuard.mode==='full'&&(p.useJava||p.url==='https://etax-fl.ujp.gov.mk/'||p.url==='https://e-ujp.ujp.gov.mk/ureg/login.seam'))windowAction('java-site',p.id);else open(p.url);}},getActiveProfileId:function(){try{var o=w.gBrowser.currentURI.prePath;var p=generalGuard.profiles.filter(function(x){return Services.io.newURI(x.url,null,null).prePath===o;})[0];return p?p.id:'';}catch(e){return '';}},back:function(){if(w.gBrowser.canGoBack)w.gBrowser.goBack();},reload:function(){w.gBrowser.reload();},saveMode:function(){},saveLanguage:function(){},openSettings:function(){windowAction('settings');},scopeAvailable:function(){return true;},scopeLabel:function(lang){return lang==='mk'?'\u0412\u0440\u0430\u0442\u0438 \u0441\u0435 \u0432\u043e \u0418\u043d\u0441\u0442\u0438\u0442\u0443\u0446\u0438\u0438':(generalGuard.mode==='full'?'Return to institutions (restart)':'Return to institutions');},toggleScope:backToInstitutions};

 try{ui=scope.MKSignShell.mount(w,host);}catch(e){styles.removeSheet(sheet,styles.AUTHOR_SHEET);generalQuit();return;}
 function generalEvent(event,code){
  if(!generalAttested)return;
  try{var x=Cc['@mozilla.org/xmlextras/xmlhttprequest;1'].createInstance(Ci.nsIXMLHttpRequest);x.open('POST',get('generalOrigin','')+'/general/event',true);x.setRequestHeader('Content-Type','application/x-www-form-urlencoded');x.timeout=5000;x.send('nonce='+encodeURIComponent(get('generalToken',''))+'&event='+event+'&code='+(code>>>0));}catch(e){}
 }
 var progress={onLocationChange:function(){ui.refreshStatus();},onStateChange:function(pr,req,flags,status){
  var W=Ci.nsIWebProgressListener;if(!pr||!pr.isTopLevel||!req||!(flags&W.STATE_IS_DOCUMENT)||!(flags&W.STATE_STOP))return;
  try{var ch=req.QueryInterface(Ci.nsIHttpChannel);generalEvent(status?'document-error':'document-stop',status);try{generalEvent('http-status',ch.responseStatus);}catch(e){}}catch(e){}
 }};
 w.gBrowser.addProgressListener(progress);
 function detach(){w.removeEventListener('unload',detach,false);w.gBrowser.removeProgressListener(progress);ui.destroy();styles.removeSheet(sheet,styles.AUTHOR_SHEET);mounts=mounts.filter(function(m){return m.win!==w;});}
 mounts.push({win:w,detach:detach});w.addEventListener('unload',detach,false);
 if(generalAttested||generalStarting)return;generalStarting=true;
 // Start at about:blank and attest from privileged chrome before navigating.
 function attest(){try{var nav=w.gBrowser.selectedBrowser.contentWindow.navigator;if(!generalGuard.locked()||nav.javaEnabled()||Array.prototype.some.call(nav.mimeTypes,function(m){return /^application\/x-java/i.test(m.type)&&m.enabledPlugin;}))throw new Error('Java visible');
  var x=Cc['@mozilla.org/xmlextras/xmlhttprequest;1'].createInstance(Ci.nsIXMLHttpRequest);x.open('POST',get('generalOrigin','')+'/general/attest',true);x.setRequestHeader('Content-Type','application/x-www-form-urlencoded');x.timeout=10000;
  x.onload=function(){if(x.status!==204){generalQuit();return;}generalAttested=true;generalStarting=false;open(get('generalTarget','about:blank'));try{w.focus();if(generalGuard.mode==='full'&&w.gURLBar)w.gURLBar.focus();}catch(e){}};x.onerror=x.ontimeout=function(){generalQuit();};x.send('nonce='+encodeURIComponent(get('generalToken',''))+'&scope='+encodeURIComponent(generalGuard.mode)+'&plugins=disabled&policy=ready');
 }catch(e){log('GENERAL_ATTESTATION_FAILED '+e);generalQuit();}}
 w.setTimeout(attest,250);
}
function attach(w){
 if(!active||mounts.some(function(m){return m.win===w;})||!w.gBrowser||w.document.documentElement.getAttribute('windowtype')!=='navigator:browser')return;
 var scope={};
 Cc['@mozilla.org/moz/jssubscript-loader;1'].getService(Ci.mozIJSSubScriptLoader).loadSubScript(base+'mksign-shell.js',scope,'UTF-8');
 if(generalMode()){attachGeneral(w,scope);return;}
 if(exitProbe){exitCheck(w);if(exitProbe==='A'){exitReport('initialized');return;}}
 var origin=get('origin',''), key=get('nonce',''), fixture=get('fixture','')==='true';
 if(get('pageprobe','')==='true'){
  var prefs=Services.prefs, ok=false;
  try {
   ok=prefs.prefIsLocked('plugin.disable')&&prefs.getBoolPref('plugin.disable')&&
      prefs.prefIsLocked('plugin.scan.plid.all')&&!prefs.getBoolPref('plugin.scan.plid.all')&&
      prefs.prefIsLocked('plugin.default.state')&&prefs.getIntPref('plugin.default.state')===0;
  } catch(e){}
  var x=Cc['@mozilla.org/xmlextras/xmlhttprequest;1'].createInstance(Ci.nsIXMLHttpRequest);
  x.open('POST',origin+'/policy',true);
  x.setRequestHeader('Content-Type','application/x-www-form-urlencoded');
  x.send('nonce='+encodeURIComponent(key)+'&locked='+ok);
  return;
 }
 function navReport(event,id,code){
  if(get('livepage','')!=='true'||!key)return;
  try{
   var x=Cc['@mozilla.org/xmlextras/xmlhttprequest;1'].createInstance(Ci.nsIXMLHttpRequest);
   x.open('POST',origin+'/navigation',true);
   x.setRequestHeader('Content-Type','application/x-www-form-urlencoded');
   x.send('nonce='+encodeURIComponent(key)+'&event='+encodeURIComponent(event)+'&id='+encodeURIComponent(id)+'&code='+((typeof code==='number')?code>>>0:0));
  }catch(e){log('PAGE_NAVIGATION_REPORT_FAILED');}
 }
 var profiles=JSON.parse(get('profiles','[]'));
 var completion=JSON.parse(get('completion','null'));
 if(completion){profiles=completion.shortcuts;set('language',completion.language);}
 var live=get('livepage','')==='true';

 var dialog=null, ui=null;
 var d=w.document, toolbar=d.getElementById('navigator-toolbox');
 if(!toolbar||!d.getElementById('browser')){log('ANCHORS_MISSING');return;}
 var styles=w.QueryInterface(Ci.nsIInterfaceRequestor).getInterface(Ci.nsIDOMWindowUtils);
 var sheet=Services.io.newURI(base+'mksign-shell.css',null,null);
 styles.loadSheet(sheet,styles.AUTHOR_SHEET);
 var indicator=null;
 if(live){
  indicator=d.createElementNS('http://www.mozilla.org/keymaster/gatekeeper/there.is.only.xul','label');
  toolbar.appendChild(indicator);
 }
 function updateIndicator(){
  if(indicator && Services.prefs.prefIsLocked(prefix+'javaacceptance') && get('javaacceptance','')==='true'){indicator.setAttribute('value',get('language','mk')==='mk'?'\u0408\u0430\u0432\u0430: \u043a\u043e\u043c\u043f\u0430\u0442\u0438\u0431\u0438\u043b\u043d\u043e\u0441\u0442; \u043f\u043e\u0442\u043f\u0438\u0441 \u043d\u0435\u043f\u0440\u043e\u0432\u0435\u0440\u0435\u043d':'Configured-site Java compatibility \u00b7 signing unverified');return;}
  if(indicator)indicator.setAttribute('value',get('language','mk')==='mk'?'\u0421\u0410\u041c\u041e \u041f\u0420\u0415\u0413\u041b\u0415\u0414 \u2014 JAVA \u0415 \u041e\u041d\u0415\u0412\u041e\u0417\u041c\u041e\u0416\u0415\u041d\u0410':'PAGE-ONLY \u2014 JAVA DISABLED');
 }
 updateIndicator();
 function alert(s){Services.prompt.alert(w,'MKSign',s);}
 function prefs(){if(completion)return JSON.parse(JSON.stringify(completion));return {language:get('language','mk'),startupMode:get('startup','application'),defaultProfileId:get('site',''),rememberSite:get('remember','false')==='true'};}
 var javaResult='', middlewareResult='';
 function status(lang){
  var mk=lang==='mk';
  return {java:javaResult||get('status','No runtime result available.')+'\nLocal fixture: '+get('health','not-run')+(get('javaInitNotice','')?'\nJava initialization: '+get('javaInitNotice','')+'. Open Java Control Panel.':''),middleware:middlewareResult||'Certificate access and signing are unverified.',about:'MKSign application completion candidate; Pale Moon 35.0.3 x86; Java 8u291 x86. Legacy runtime; not a modern security boundary. Signing unverified.'};
 }
 function local(){var uri=w.gBrowser.currentURI;return uri.prePath===origin||(live&&liveGuard&&liveGuard.ready&&liveGuard.permit(uri,Ci.nsIContentPolicy.TYPE_DOCUMENT,uri.prePath));}
 function nativeRequest(path,data,done){
  var x=Cc['@mozilla.org/xmlextras/xmlhttprequest;1'].createInstance(Ci.nsIXMLHttpRequest);
  x.open('POST',origin+path,true);x.setRequestHeader('Content-Type','application/x-www-form-urlencoded');x.timeout=60000;
  x.onload=function(){if(x.status!==200){done(new Error('MKSign: '+x.status+' '+x.responseText));return;}done(null,x.responseText);};
  x.onerror=x.ontimeout=function(){done(new Error('Local diagnostic request failed'));};
  x.send('nonce='+encodeURIComponent(key)+(data?'&'+data:''));
 }
 function saveCompletion(p,done){
  nativeRequest('/native/settings','settings='+encodeURIComponent(JSON.stringify(p)),function(err,value){
   if(err){done(err);return;}
   try{completion=JSON.parse(value);profiles=completion.shortcuts;set('completion',value);set('language',completion.language);if(ui){ui.setLanguage(completion.language);ui.refreshProfiles();}updateIndicator();done(null);}catch(e){done(e);}
  });
 }
 function fileAt(path){var f=Cc['@mozilla.org/file/local;1'].createInstance(Ci.nsIFile);f.initWithPath(path);return f;}
 function action(name,done,confirmed){
  if(name==='openLogs'||name==='openDiagnosticFolder'){
   try{var f=fileAt(get('log',''));if(name==='openDiagnosticFolder'){if(lastReport)f=fileAt(lastReport).parent;else throw new Error('Capture a report first.');}f.launch();done(null,'Opened');}catch(e){done(e);}return;
  }
  if(name==='saveReport'||name==='copySummary'){
   try{if(!lastReport)throw new Error('Capture a report first.');
    if(name==='copySummary'){Cc['@mozilla.org/widget/clipboardhelper;1'].getService(Ci.nsIClipboardHelper).copyString('MKSign local diagnostic report; Java fixture: '+get('health','not-run')+'; signing unverified. File contains sanitized results.');done(null,'Summary copied');return;}
    var source=fileAt(lastReport),picker=Cc['@mozilla.org/filepicker;1'].createInstance(Ci.nsIFilePicker);picker.init(w,'Save diagnostic ZIP',Ci.nsIFilePicker.modeSave);picker.defaultString=source.leafName;picker.appendFilter('ZIP','*.zip');
    if(picker.show()!==Ci.nsIFilePicker.returnOK){done(null,'Cancelled or destination already exists');return;}source.copyTo(picker.file.parent,picker.file.leafName);done(null,'Report saved');
   }catch(e){done(e);}return;
  }
  if(name==='recoverSession'){done(new Error('Owned stale state is recovered on startup. Close MKSign normally and restart; active sessions are not modified.'));return;}
  if(name==='repairRuntime'){done(new Error('Repair requires an offline verified runtime replacement; active runtime left unchanged.'));return;}
  if(fixture||!key){done(new Error('Action unavailable in this session.'));return;}
  if(name==='javaControlPanel'&&!confirmed&&!Services.prompt.confirm(w,'MKSign',prefs().language==='mk'?'MKSign \u045c\u0435 \u0441\u0435 \u0437\u0430\u0442\u0432\u043e\u0440\u0438 \u0438 \u045c\u0435 \u0433\u043e \u043e\u0442\u0432\u043e\u0440\u0438 Java Control Panel. \u0410\u043a\u043e \u043d\u0435 \u043f\u043e\u0441\u0442\u043e\u0438 deployment.properties, MKSign \u043f\u0440\u0432\u043e \u045c\u0435 \u0433\u043e \u0441\u043e\u0437\u0434\u0430\u0434\u0435 \u043f\u043e\u0447\u0435\u0442\u043d\u0438\u043e\u0442 \u043a\u0430\u0442\u0430\u043b\u043e\u0433 \u0437\u0430 \u0432\u0433\u0440\u0430\u0434\u0435\u043d\u0430\u0442\u0430 Java. \u041f\u043e\u0441\u0442\u0430\u0432\u043a\u0438\u0442\u0435 \u043c\u043e\u0436\u0435 \u0434\u0430 \u0432\u043b\u0438\u0458\u0430\u0430\u0442 \u043d\u0430 \u0434\u0440\u0443\u0433\u0438 Java \u0430\u043f\u043b\u0438\u043a\u0430\u0446\u0438\u0438. \u0417\u0430\u0447\u0443\u0432\u0430\u0458\u0442\u0435 \u0433\u0438 \u0444\u043e\u0440\u043c\u0443\u043b\u0430\u0440\u0438\u0442\u0435.':'MKSign will close and open its bundled Java Control Panel, then restart. If no deployment.properties exists, MKSign will create the initial bundled-Java catalog first. Native settings can affect other Java applications for this user. Save any open forms. Continue?')){done(new Error('Cancelled'));return;}
  if(name==='runFixture'&&!Services.prompt.confirm(w,'MKSign','Close this browser session and run the localhost Java and LiveConnect fixture? Unsaved forms may be lost.')){done(new Error('Cancelled'));return;}
  var paths={runFixture:'/native/fixture',checkMiddleware:'/native/middleware',checkRuntime:'/native/runtime',javaStartup:'/native/java-start',javaControlPanel:'/native/java-control-panel',checkConnectivity:'/native/connectivity',captureReport:'/native/report'};
  if(!paths[name]||(!completion&&name!=='runFixture'&&name!=='checkMiddleware')){done(new Error('Action unavailable in this session.'));return;}
  nativeRequest(paths[name],'',function(err,value){if(!err){if(name==='checkMiddleware')middlewareResult=value;if(name==='checkRuntime'||name==='javaStartup')javaResult=value;if(name==='captureReport'){lastReport=value.replace(/\s+$/,'');value='Diagnostic ZIP created: '+lastReport;}}done(err,value);});
 }
 // Run the same synthetic applet in the actual institutional browser and
 // staged JRE, before the first Java shortcut. No diagnostic-mode restart.
 function ensureJavaWarmup(id){
  if(get('javaacceptance','')!=='true'||!Services.prefs.prefIsLocked(prefix+'javaacceptance')||javaWarmupComplete)return true;
  if(javaWarmupOwner){if(javaWarmupOwner.win===w&&javaWarmupOwner.browser===w.gBrowser.selectedBrowser)javaWarmupOwner.id=id;return false;}
  var browser=w.gBrowser.selectedBrowser, target=origin+'/java-startup/', initial=browser.currentURI.spec;
  var previous=initial===target?browser.contentDocument:null;
  var run={win:w,browser:browser,id:id,cancelled:false,timer:null};javaWarmupOwner=run;
  var deadline=Date.now()+135000, arrived=false;
  function owned(){return !run.cancelled&&!w.closed&&javaWarmupOwner===run;}
  function finish(ok,message){
   if(!owned())return;
   if(run.timer!==null)w.clearTimeout(run.timer);
   javaWarmupOwner=null;
   if(ok){javaWarmupComplete=true;log('JAVA_STARTUP_READY');host.activateProfile(run.id);}
   else if(message){log('JAVA_STARTUP_NOT_READY');alert(message);}
  }
  function retry(){if(owned())run.timer=w.setTimeout(poll,500);}
  function poll(){
   if(!owned())return;
   if(w.gBrowser.selectedBrowser!==browser){finish(false);return;}
   if(Date.now()>=deadline){finish(false,'Java initialization timed out. Check native Java prompts, then select the website again. Settings still provides the diagnostic and Control Panel.');return;}
   try{
    var uri=browser.currentURI.spec;
    if(uri!==target){if(arrived||uri!==initial){finish(false);return;}retry();return;}
    arrived=true;
    var doc=browser.contentDocument;
    if(!doc||doc===previous||doc.documentURI!==target){retry();return;}
    var el=doc.getElementById('startup-status'), state=el&&el.getAttribute('data-state');
    if(state==='failed'){finish(false,'Java initialization failed. Check native Java prompts, then select the website again.');return;}
    if(state!=='ready'){retry();return;}
    nativeRequest('/native/java-warmup-status','bridge=ready',function(err,value){
     if(!owned())return;
     if(Date.now()>=deadline){retry();return;}
     if(w.gBrowser.selectedBrowser!==browser||browser.currentURI.spec!==target){finish(false);return;}
     if(!err&&value==='ready'){finish(true);return;}
     retry();
    });
   }catch(e){retry();}
  }
  try{if(initial===target)browser.reload();else browser.loadURIWithFlags(target,{flags:0,triggeringPrincipal:Services.scriptSecurityManager.getSystemPrincipal()});log('JAVA_STARTUP_REQUESTED');retry();}
  catch(e){finish(false,'Could not open the local Java initialization page.');}
  return false;
 }
 var lastReport='';
 var host={language:prefs().language,startupMode:prefs().startupMode,
  brandLabel:function(lang){return completion&&live?(lang==='mk'?'MKSign \u2014 \u0418\u043d\u0441\u0442\u0438\u0442\u0443\u0446\u0438\u0438':'MKSign \u2014 Institutions'):'MKSign';},
  scopeHint:function(lang){return lang==='mk'?'\u0421\u0430\u043c\u043e \u0438\u043d\u0441\u0442\u0438\u0442\u0443\u0446\u0438\u0438. \u0417\u0430 \u0434\u0440\u0443\u0433\u0438 \u0441\u0442\u0440\u0430\u043d\u0438\u0446\u0438 \u043a\u043e\u0440\u0438\u0441\u0442\u0435\u0442\u0435 \u0426\u0435\u043b\u043e\u0441\u043d\u043e \u043f\u0440\u0435\u043b\u0438\u0441\u0442\u0443\u0432\u0430\u045a\u0435.':'Configured Java websites and institutions. Use Full browsing for ordinary websites.';},
  chromeIds:['toolbar-menubar','TabsToolbar','nav-bar','PersonalToolbar','addon-bar','appmenu-button-container'],
  listProfiles:function(){return profiles.slice();},
  activateProfile:function(id){
   var p=profiles.filter(function(p){return p.id===id;})[0];
   if(!p||p.enabled!==true||!live||!liveGuard||!liveGuard.ready){navReport('not-ready',id);alert(prefs().language==='mk'?'\u041f\u0440\u0438\u0441\u0442\u0430\u043f\u043e\u0442 \u0434\u043e \u0432\u0435\u0431-\u0441\u0442\u0440\u0430\u043d\u0438\u0446\u0430\u0442\u0430 \u0435 \u043f\u0440\u0438\u0432\u0440\u0435\u043c\u0435\u043d\u043e \u043e\u043d\u0435\u0432\u043e\u0437\u043c\u043e\u0436\u0435\u043d.':'Live portal access is blocked by the current safety policy.');return;}
   var canonical={'https://etax-fl.ujp.gov.mk/':'ujp-etax','https://e-ujp.ujp.gov.mk/ureg/login.seam':'ujp-eservices'}[p.url];
   function selectForRestart(enable){
    var v=prefs(), target=v.shortcuts.filter(function(q){return q.id===id;})[0];
    if(!target)return;
    if(enable)target.useJava=true;
    v.defaultProfileId=id;v.lastProfileId=id;v.defaultNavigationScope='default';
    v.startupMode=ui?ui.getMode():v.startupMode;
    saveCompletion(v,function(err){alert(err?err.message:'Java website selected. Close MKSign normally and reopen it; the website will open in the MKSign window.');});
   }
   if(!canonical&&p.useJava){if(!Services.prefs.prefIsLocked(prefix+'customJavaSites')||!JSON.parse(get('customJavaSites','[]')).some(function(s){return s.id===p.id&&s.url===p.url&&s.exception===!!p.javaException;})){selectForRestart(false);return;}canonical=p.id;}
   if(!canonical){if(!completion){alert('General shortcuts unavailable.');return;}
    if(get('javaacceptance','')==='true'&&/^https:\/\//.test(p.url)&&Services.prompt.confirm(w,'MKSign','Use bundled Java for this trusted legacy website? This permits applets for its origin. The outdated runtime is not suitable for untrusted websites. Restart is required.')){selectForRestart(true);return;}
    if(!Services.prompt.confirm(w,'MKSign','This shortcut does not have Java permission. Open it in the separate Java-disabled browser?'))return;
    nativeRequest('/native/general','scope=default&id='+encodeURIComponent(id)+'&mode='+encodeURIComponent(ui?ui.getMode():prefs().startupMode),function(err){if(err){alert(err.message);return;}if(prefs().rememberSite){var v=prefs();v.lastProfileId=id;saveCompletion(v,function(e){if(e)alert(e.message);});}});return;}
   if(!ensureJavaWarmup(id))return;
   var result=liveGuard.openInstitution(canonical,[{id:canonical,url:p.url,enabled:true}],true,function(url){
    return liveGuard.permit(Services.io.newURI(url,null,null),Ci.nsIContentPolicy.TYPE_DOCUMENT);
   },function(){return w.gBrowser.selectedBrowser;},function(){return Services.scriptSecurityManager.getSystemPrincipal();},navReport);
   if(result){alert('MKSign: '+result);return;}
   if(prefs().rememberSite){if(completion){var v=prefs();v.lastProfileId=id;saveCompletion(v,function(err){if(err)alert(err.message);});}else set('site',id);}
  },
  getActiveProfileId:function(){try{var current=w.gBrowser.currentURI.prePath;var found=profiles.filter(function(p){return p.enabled&&Services.io.newURI(p.url,null,null).prePath===current;})[0];return found?found.id:'';}catch(e){return '';}},
  back:function(){if(local()&&w.gBrowser.canGoBack)w.gBrowser.goBack();},
  reload:function(){if(local())w.gBrowser.reload();},
  scopeAvailable:function(){return !!(completion&&completion.enableFullBrowsing);},
  scopeLabel:function(lang){return lang==='mk'?'\u0426\u0435\u043b\u043e\u0441\u043d\u043e \u043f\u0440\u0435\u043b\u0438\u0441\u0442\u0443\u0432\u0430\u045a\u0435':'Full browsing (restart)';},
  toggleScope:function(){if(!completion||!completion.enableFullBrowsing)return;if(!Services.prompt.confirm(w,'MKSign',prefs().language==='mk'?'\u0426\u0435\u043b\u043e\u0441\u043d\u043e\u0442\u043e \u043f\u0440\u0435\u043b\u0438\u0441\u0442\u0443\u0432\u0430\u045a\u0435 \u045c\u0435 \u0437\u0430\u043f\u043e\u0447\u043d\u0435 \u043f\u0440\u0438 \u0441\u043b\u0435\u0434\u043d\u043e\u0442\u043e \u0441\u0442\u0430\u0440\u0442\u0443\u0432\u0430\u045a\u0435. \u0417\u0430\u0447\u0443\u0432\u0430\u0458\u0442\u0435 \u0433\u0438 \u0444\u043e\u0440\u043c\u0443\u043b\u0430\u0440\u0438\u0442\u0435 \u043f\u0440\u0435\u0434 \u0437\u0430\u0442\u0432\u043e\u0440\u0430\u045a\u0435. \u041f\u0440\u043e\u0434\u043e\u043b\u0436\u0438?':'Full browsing will start next time you open MKSign. Save any forms before closing. Continue?'))return;nativeRequest('/native/general','scope=full',function(err,value){if(err){alert(err.message);return;}completion.defaultNavigationScope='full';alert(prefs().language==='mk'?'\u0417\u0430\u0442\u0432\u043e\u0440\u0435\u0442\u0435 \u0433\u043e MKSign \u043d\u043e\u0440\u043c\u0430\u043b\u043d\u043e \u0438 \u043f\u043e\u0432\u0442\u043e\u0440\u043d\u043e \u0441\u0442\u0430\u0440\u0442\u0443\u0432\u0430\u0458\u0442\u0435 \u0433\u043e.':value);});},
  saveMode:function(){},
  saveLanguage:function(l){if(l==='mk'||l==='en'){if(completion){var p=prefs();p.language=l;saveCompletion(p,function(err){if(err)alert(err.message);});}else set('language',l);}updateIndicator();},
  openSettings:function(){
   if(dialog&&!dialog.closed){dialog.focus();return;}
   dialog=w.openDialog(base+'settings.xul','_blank','chrome,centerscreen,resizable,dialog=no',{
    getPreferences:prefs,listProfiles:host.listProfiles,getStatus:status,runAction:action,
    savePreferences:function(p,done){
     if(completion){saveCompletion(p,done);return;}
     if((p.language!=='mk'&&p.language!=='en')||(p.startupMode!=='application'&&p.startupMode!=='browser')||
        (p.defaultProfileId&&!profiles.some(function(x){return x.id===p.defaultProfileId;})))throw new Error('Invalid preferences');
     set('language',p.language);set('startup',p.startupMode);set('site',p.defaultProfileId);set('remember',String(!!p.rememberSite));
     if(ui)ui.setLanguage(p.language);updateIndicator();done(null);
    }
   });
  }};
 function progressReport(event,uri,code){
  if(!live||!uri)return;
  try{
   var id=uri.asciiHost==='etax-fl.ujp.gov.mk'?'ujp-etax':uri.asciiHost==='e-ujp.ujp.gov.mk'?'ujp-eservices':'';
   if(id)navReport(event,id,code);
  }catch(e){}
 }
 var progress={onStateChange:function(pr,req,flags,status){
  if(!live||!pr.isTopLevel||!req)return;
  var W=Ci.nsIWebProgressListener;
  if(!(flags&W.STATE_IS_DOCUMENT))return;
  try{
   var ch=req.QueryInterface(Ci.nsIHttpChannel);
   if(flags&W.STATE_START)progressReport('document-start',ch.URI);
   if(flags&W.STATE_STOP){
    progressReport(status?'document-error':'document-stop',ch.URI,status);
    try{progressReport('http-status',ch.URI,ch.responseStatus);}catch(e){}
    if(status && ((status>>>16)&8191)===90)progressReport('tls-error',ch.URI,status);
   }
  }catch(e){}
 },onLocationChange:function(_p,_r,uri){
  if(_p&&_p.isTopLevel)progressReport('document-location',uri);
  if(live&&uri&&uri.scheme==='https'&&liveGuard&&liveGuard.permit(uri,Ci.nsIContentPolicy.TYPE_DOCUMENT,uri.prePath))log('PAGE_LOCATION '+uri.prePath);
  if(ui)ui.refreshStatus();
 }};
 try{ui=scope.MKSignShell.mount(w,host);w.gBrowser.addProgressListener(progress);}
 catch(e){styles.removeSheet(sheet,styles.AUTHOR_SHEET);log('ATTACH_FAILED '+e);return;}
 var windowCommandTimer=null, windowCommandBusy=false;
 if(completion&&live){windowCommandTimer=w.setInterval(function(){
  if(windowCommandBusy||!liveGuard||!liveGuard.ready||Services.wm.getMostRecentWindow('navigator:browser')!==w)return;
  windowCommandBusy=true;nativeRequest('/native/window-command','',function(err,value){windowCommandBusy=false;if(!err&&value==='settings'&&!w.closed){try{w.focus();host.openSettings();}catch(e){log('SETTINGS_WINDOW_OPEN_FAILED');}}});
 },750);}
 function detach(){
  if(javaWarmupOwner&&javaWarmupOwner.win===w){javaWarmupOwner.cancelled=true;if(javaWarmupOwner.timer!==null)w.clearTimeout(javaWarmupOwner.timer);javaWarmupOwner=null;}
  if(windowCommandTimer!==null)w.clearInterval(windowCommandTimer);
  w.removeEventListener('unload',detach,false);
  w.gBrowser.removeProgressListener(progress);
  if(dialog&&!dialog.closed)dialog.close();
  ui.destroy();if(indicator&&indicator.parentNode)indicator.parentNode.removeChild(indicator);
  styles.removeSheet(sheet,styles.AUTHOR_SHEET);
  mounts=mounts.filter(function(m){return m.win!==w;});
 }
 mounts.push({win:w,detach:detach});
 w.addEventListener('unload',detach,false);
 log('ATTACHED');
 if(completion&&live&&!exitProbe&&!startupSiteChosen){startupSiteChosen=true;var tries=0;function chooseStartup(){if(!active||!ui||w.closed)return;if(!liveGuard||!liveGuard.ready){if(++tries<120)w.setTimeout(chooseStartup,250);return;}if(w.gBrowser.currentURI.prePath!==origin||javaWarmupOwner)return;var notice=get('javaInitNotice','');if(Services.prefs.prefIsLocked(prefix+'javaInitNotice')&&notice&&Services.prompt.confirm(w,'MKSign', (notice==='expiration-block'?'Java has recorded an expiration block.':'Java runtime catalog has not been initialized.')+' Open the bundled Java Control Panel before using applets? MKSign will close and restart afterward. If no deployment.properties exists, MKSign will create the initial bundled-Java catalog before opening the panel. Native settings can affect other Java applications for this user. Native security decisions are not overridden.')){action('javaControlPanel',function(err){if(err)alert(err.message);},true);return;}var p=prefs();var id=p.rememberSite&&p.lastProfileId?p.lastProfileId:p.defaultProfileId;if(id)host.activateProfile(id);}w.setTimeout(chooseStartup,250);}
 if(exitProbe==='B'||exitProbe==='C')exitReport('initialized');
}
function schedule(w){
 if(w.document.readyState==='complete'){attach(w);return;}
 function ready(){w.removeEventListener('load',ready,false);pending=pending.filter(function(x){return x.win!==w;});attach(w);}
 pending.push({win:w,ready:ready});w.addEventListener('load',ready,false);
}
var listener={onOpenWindow:function(x){schedule(x.QueryInterface(Ci.nsIInterfaceRequestor).getInterface(Ci.nsIDOMWindow));},onCloseWindow:function(){},onWindowTitleChange:function(){}};
function startup(data){
 Components.manager.addBootstrappedManifestLocation(data.installPath);
 if(generalMode()){try{installGeneralGuard();}catch(e){log('GENERAL_POLICY_FAILED '+e);generalQuit();return;}active=true;Services.wm.addListener(listener);var gen=Services.wm.getEnumerator('navigator:browser');while(gen.hasMoreElements())schedule(gen.getNext());return;}
 if(exitProbe){
  exitObserver={observe:function(_s,t){exitReport(t);}};
  exitTopics.forEach(function(t){Services.obs.addObserver(exitObserver,t,false);});
 }
 if(get('livepage','')==='true'&&(!exitProbe||/^R[123]$/.test(exitProbe)||exitProbe==='E')){try{installLiveGuard();}catch(e){exitReport('chrome-exception');log('LIVE_POLICY_FAILED '+e);}}
 active=true;
 if(get('livepage','')==='true'&&!exitProbe&&get('inputfixture','')!=='true'){try{registerP15Adapter();}catch(e){log('P15_ADAPTER_SETUP_FAILED');}}
 Services.wm.addListener(listener);
 var en=Services.wm.getEnumerator('navigator:browser');while(en.hasMoreElements())schedule(en.getNext());
}
function shutdown(data){
 active=false;Services.wm.removeListener(listener);
 if(p15Observer){Services.obs.removeObserver(p15Observer,'document-element-inserted');p15Observer=null;}
 if(exitObserver)exitTopics.forEach(function(t){Services.obs.removeObserver(exitObserver,t);});
 if(liveGuard){liveGuard.stop();liveGuard=null;}
 if(generalGuard){generalGuard.stop();generalGuard=null;}
 pending.forEach(function(p){p.win.removeEventListener('load',p.ready,false);});pending=[];
 mounts.slice().forEach(function(m){m.detach();});
 Components.manager.removeBootstrappedManifestLocation(data.installPath);
}
function install(){}
function uninstall(){}
