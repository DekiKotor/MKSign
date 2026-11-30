const test=require('node:test'), assert=require('node:assert/strict');
const allow=require('../native/live-policy.js');
const T={TYPE_DOCUMENT:6,TYPE_SUBDOCUMENT:7,TYPE_SCRIPT:2,TYPE_IMAGE:3,TYPE_STYLESHEET:4,TYPE_FONT:14,TYPE_XMLHTTPREQUEST:11,TYPE_OBJECT:5,TYPE_OBJECT_SUBREQUEST:12,TYPE_INTERNAL_FRAME:28,TYPE_INTERNAL_IFRAME:29,TYPE_INTERNAL_SCRIPT:30,TYPE_FETCH:20};
const local='http://127.0.0.1:1234';
function uri(s){let u=new URL(s);return {spec:s,prePath:u.origin,scheme:u.protocol.slice(0,-1),asciiHost:u.hostname,port:u.port?+u.port:-1,userPass:u.username||u.password};}
test('canonical top-level pages and allowed resources only',()=>{
 for(const s of ['https://etax-fl.ujp.gov.mk/','https://e-ujp.ujp.gov.mk/ureg/login.seam'])assert(allow(uri(s),6,local,T));
 assert(allow(uri('https://e-ujp.ujp.gov.mk/style.css'),4,local,T));
 for(const [s,t] of [['https://example.org/',6],['https://example.org/a.js',2],['https://etax-fl.ujp.gov.mk/redirect',6],['https://etax-fl.ujp.gov.mk/',7],['file:///C:/a',6],['https://etax-fl.ujp.gov.mk:444/',6],['https://user@etax-fl.ujp.gov.mk/a',2]])assert(!allow(uri(s),t,local,T));
});

test('denial queue bounds, aggregates and never emits URL contents',()=>{
 const q=allow.newDenialQueue();
 const value=uri('https://user:secret@example.org/path?token=private');
 for(let i=0;i<2;i++)q.add(value,T.TYPE_SCRIPT,'principal-present','outside-policy');
 for(let i=0;i<30;i++)q.add(uri('https://host'+i+'.invalid/'),T.TYPE_SCRIPT,'no-principal','outside-policy');
 const batch=q.drain();
 assert.equal(batch.length,24);
 assert.equal(batch[0].count,2);
 assert.match(batch[0].key,/scheme=https host=example.org port=443 category=2/);
 assert.doesNotMatch(batch[0].key,/secret|token|private|\/path/);
 assert.equal(q.drain().length,0);
});

test('trusted shortcut dispatches both fixed URLs to the selected browser only after readiness',()=>{
 const urls=['https://etax-fl.ujp.gov.mk/','https://e-ujp.ujp.gov.mk/ureg/login.seam'];
 const profiles=['ujp-etax','ujp-eservices'].map((id,i)=>({id,url:urls[i],enabled:true}));
 const calls=[], events=[], principal={};
 const run=(id,ready,permit=true)=>allow.openInstitution(id,profiles,ready,()=>permit,()=>({loadURIWithFlags:(...a)=>calls.push(a)}),()=>principal,(...a)=>events.push(a));
 assert.equal(run('ujp-etax',false),'session-not-ready');
 assert.equal(run('ujp-etax',true,false),'destination-denied');
 assert.equal(calls.length,0);
 for(const p of profiles)assert.equal(run(p.id,true),'');
 assert.deepEqual(calls,urls.map(url=>[url,{flags:0,triggeringPrincipal:principal}]));
 assert.equal(events.filter(([e])=>e==='dispatched').length,2);
});

test('observed frames, same-origin forms and JSF AJAX work without opening external origins',()=>{
 const et='https://etax-fl.ujp.gov.mk', eu='https://e-ujp.ujp.gov.mk';
 for(const name of ['empty','header','left_frame','main','footer_new'])
  assert(allow(uri(et+'//includes/'+name+'.jsp'),T.TYPE_SUBDOCUMENT,local,T,et));
 assert(!allow(uri(et+'//includes/main.jsp'),T.TYPE_SUBDOCUMENT,local,T,eu));
 assert(allow(uri(et+'//registration/pop-up.jsp'),T.TYPE_DOCUMENT,local,T,et));
 assert(!allow(uri(et+'//registration/Signer.jar'),T.TYPE_DOCUMENT,local,T,et));
 for(const name of ['forgotPasswordBegin','publicNewsDev'])
  assert(allow(uri(eu+'/ureg/'+name+'.seam'),T.TYPE_DOCUMENT,local,T,eu));
 assert(allow.pageMethodAllows('POST',uri(eu+'/ureg/login.seam'),T.TYPE_DOCUMENT,local,T,eu));
 assert(allow.pageMethodAllows('POST',uri(eu+'/ureg/login.seam'),T.TYPE_XMLHTTPREQUEST,local,T,eu));
 assert(!allow.pageMethodAllows('POST',uri(eu+'/ureg/login.seam'),T.TYPE_DOCUMENT,local,T,et));
 assert(!allow.pageMethodAllows('POST',uri('https://example.org/a'),T.TYPE_XMLHTTPREQUEST,local,T,eu));
});

const ET='https://etax-fl.ujp.gov.mk', EU='https://e-ujp.ujp.gov.mk';
test('legacy javascript links, blank frames, encoded downloads and native protocol restrictions',()=>{
 assert(allow(uri('javascript:void(0)'),T.TYPE_DOCUMENT,local,T,ET));
 assert(allow(uri('javascript:void(0)'),T.TYPE_SCRIPT,local,T,EU));
 assert(!allow(uri('javascript:void(0)'),T.TYPE_DOCUMENT,local,T,''));
 assert(!allow(uri('javascript:void(0)'),T.TYPE_DOCUMENT,local,T,'https://evil.invalid'));
 assert(allow(uri('about:blank'),T.TYPE_SUBDOCUMENT,local,T,ET));
 assert(!allow(uri('about:config'),T.TYPE_DOCUMENT,local,T,ET));
 assert(allow(uri('data:image/png;base64,AA'),T.TYPE_IMAGE,local,T,ET));
 assert(!allow(uri('data:text/html,foo'),T.TYPE_DOCUMENT,local,T,ET));
 assert(!allow(uri('data:application/javascript,foo'),T.TYPE_SCRIPT,local,T,ET));
 for(const s of [ET+'/foo%2ejar',ET+'/foo.jnlp;v=1',ET+'/foo.exe',ET+'/foo.xpi',ET+'/foo.class'])assert(!allow(uri(s),T.TYPE_DOCUMENT,local,T,ET));
 for(const s of ['file:///C:/foo','mailto:a@b.invalid','ms-settings:','https://evil.invalid/','http://etax-fl.ujp.gov.mk/'])assert(!allow(uri(s),T.TYPE_DOCUMENT,local,T,ET));
});
test('native approved-origin document routes, redirects, internal frames, forms and fetch',()=>{
 for(const s of [ET+'/j_security_check',ET+'/registration/login',ET+'/other/path;jsessionid=synthetic',EU+'/ureg/login.seam;jsessionid=synthetic',EU+'/ureg/next']){
  const origin=new URL(s).origin;
  assert(allow(uri(s),T.TYPE_DOCUMENT,local,T,origin));
  assert(allow.pageMethodAllows('POST',uri(s),T.TYPE_DOCUMENT,local,T,origin));
  assert(!allow(uri(s),T.TYPE_DOCUMENT,local,T,''));
 }
 assert(allow(uri(ET+'/includes/left_frame.jsp'),T.TYPE_INTERNAL_FRAME,local,T,ET));
 assert(allow(uri(EU+'/js/core.js'),T.TYPE_INTERNAL_SCRIPT,local,T,EU));
 assert(allow.pageMethodAllows('POST',uri(EU+'/api'),T.TYPE_FETCH,local,T,EU));
 assert(!allow.pageMethodAllows('POST',uri(EU+'/api'),T.TYPE_FETCH,local,T,ET));
 assert(!allow(uri(EU+'/ureg/login.seam'),T.TYPE_DOCUMENT,local,T,ET));
 assert(!allow(uri(EU+'/a.js'),T.TYPE_SCRIPT,local,T,'https://evil.invalid'));
 assert(!allow(uri(ET+'/applet'),T.TYPE_OBJECT,local,T,ET));
 assert(!allow(uri(ET+'/applet'),T.TYPE_OBJECT_SUBREQUEST,local,T,ET));
 assert(!allow.pageMethodAllows('PUT',uri(ET+'/api'),T.TYPE_XMLHTTPREQUEST,local,T,ET));
});
test('requestOrigin is an engine fallback, never overrides a present principal',()=>{
 const sys={system:true}, opaque={}, principal={URI:uri(ET)};
 const isSystem=p=>!!p.system;
 assert.equal(allow.pageSource(null,uri(ET),isSystem),ET);
 assert.equal(allow.pageSource(principal,uri(EU),isSystem),ET);
 assert.equal(allow.pageSource(opaque,uri(ET),isSystem),'unknown-principal');
 assert.equal(allow.pageSource(sys,uri(ET),isSystem),'trusted-chrome');
 assert(allow(uri(ET+'/redirect-target'),T.TYPE_DOCUMENT,local,T,'trusted-chrome'));
 assert(!allow(uri('https://evil.invalid/'),T.TYPE_DOCUMENT,local,T,'trusted-chrome'));
 assert(!allow(uri('javascript:void(0)'),T.TYPE_DOCUMENT,local,T,'trusted-chrome'));
 assert.equal(allow.pageSource(null,null,isSystem),'');
});
test('document redirect and cache response retain native navigation; downloads still denied',()=>{
 for(const code of [301,302,303,304,307,308])assert(allow.pageResponseAllows(code,'text/plain','',T.TYPE_DOCUMENT,T));
 assert(!allow.pageResponseAllows(302,'text/plain','attachment',T.TYPE_DOCUMENT,T));
 assert(allow.pageResponseAllows(200,'text/html','',T.TYPE_DOCUMENT,T));
 assert(allow.pageResponseAllows(200,'text/html','',T.TYPE_INTERNAL_IFRAME,T));
 assert(!allow.pageResponseAllows(200,'application/octet-stream','',T.TYPE_DOCUMENT,T));
 assert(!allow.pageResponseAllows(200,'application/java-archive','',T.TYPE_SCRIPT,T));
 assert(!allow.pageResponseAllows(200,'application/x-xpinstall','',T.TYPE_SCRIPT,T));
 assert(!allow.pageResponseAllows(200,'text/html','attachment; filename=x',T.TYPE_DOCUMENT,T));
});
test('fixture exercises same policy; live portal cannot reach localhost control origin',()=>{
 for(const fixture of [false,true]){
  assert(!allow(uri(local+'/policy'),T.TYPE_XMLHTTPREQUEST,local,T,ET,fixture));
  assert(!allow(uri(local+'/policy'),T.TYPE_XMLHTTPREQUEST,local,T,EU,fixture));
 }
 assert(allow(uri(local+'/'),T.TYPE_DOCUMENT,local,T,'',true));
 assert(allow(uri(local+'/input-link'),T.TYPE_DOCUMENT,local,T,local,true));
 assert(allow(uri(local+'/input-frame'),T.TYPE_SUBDOCUMENT,local,T,local,true));
 assert(allow(uri('javascript:void(0)'),T.TYPE_DOCUMENT,local,T,local,true));
 assert(allow.pageMethodAllows('POST',uri(local+'/input-post'),T.TYPE_DOCUMENT,local,T,local,true));
 assert(allow.pageMethodAllows('POST',uri(local+'/input-ajax'),T.TYPE_XMLHTTPREQUEST,local,T,local,true));
 assert(!allow(uri(local+'/input-link'),T.TYPE_DOCUMENT,local,T,local,false));
 assert(!allow(uri(local+'/input-frame'),T.TYPE_SUBDOCUMENT,local,T,local,false));
 assert(!allow(uri('javascript:void(0)'),T.TYPE_DOCUMENT,local,T,local,false));
 assert(!allow(uri(local+'/input-link'),T.TYPE_OBJECT,local,T,local,true));
});
test('Java acceptance is explicit, origin scoped and never permits ordinary JAR navigation',()=>{
 const jar=uri(ET+'//registration/Signer.jar');
 const doc=uri(ET+'//registration/pop-up.jsp');
 for(const mime of ['application/x-java-applet','application/x-java-vm','application/x-java-applet;version=1.5']){
  assert(allow(doc,T.TYPE_OBJECT,local,T,ET,false,true,mime));
  assert(!allow(doc,T.TYPE_OBJECT,local,T,ET,false,false,mime));
  assert(!allow(doc,T.TYPE_OBJECT,local,T,EU,false,true,mime));
  assert(!allow(uri(EU+'/ureg/signer.seam'),T.TYPE_OBJECT,local,T,EU,false,true,mime));
  assert(!allow(uri('https://evil.invalid/signer'),T.TYPE_OBJECT,local,T,ET,false,true,mime));
 }
 assert(!allow(doc,T.TYPE_OBJECT,local,T,ET,false,true,'application/x-shockwave-flash'));
 assert(allow(jar,T.TYPE_OBJECT_SUBREQUEST,local,T,ET,false,true));
 assert(!allow(jar,T.TYPE_OBJECT_SUBREQUEST,local,T,ET,false,false));
 assert(!allow(uri(ET+'/other.jar'),T.TYPE_OBJECT_SUBREQUEST,local,T,ET,false,true));
 assert(!allow(jar,T.TYPE_DOCUMENT,local,T,ET,false,true));
 assert(!allow(jar,T.TYPE_SCRIPT,local,T,ET,false,true));
 assert(!allow.pageMethodAllows('POST',jar,T.TYPE_OBJECT_SUBREQUEST,local,T,ET,false,true));
 assert(allow.pageResponseAllows(200,'application/java-archive','',T.TYPE_OBJECT_SUBREQUEST,T,jar,ET,true));
 assert(!allow.pageResponseAllows(200,'application/java-archive','',T.TYPE_OBJECT_SUBREQUEST,T,jar,ET,false));
 assert(!allow.pageResponseAllows(200,'application/x-xpinstall','',T.TYPE_OBJECT_SUBREQUEST,T,jar,ET,true));
 assert(!allow.pageResponseAllows(200,'application/java-archive','attachment',T.TYPE_OBJECT_SUBREQUEST,T,jar,ET,true));
});
test('custom Java snapshot enables same-origin applets without widening UJP or general policy',()=>{
 const site='https://www.math.uh.edu', start=site+'/mathonline/JavaTest/JavaTestPage.htm', archive=uri(site+'/mathonline/JavaTest/Happy.class');
 allow.configureCustomSites([{id:'math',origin:site,url:start}]);
 try {
  assert(allow(uri(start),T.TYPE_DOCUMENT,local,T,'',false,true));
  assert(!allow(uri(start),T.TYPE_DOCUMENT,local,T,'',false,false));
  assert(allow(uri(start),T.TYPE_OBJECT,local,T,site,false,true,'application/x-java-applet'));
  assert(allow(archive,T.TYPE_OBJECT_SUBREQUEST,local,T,site,false,true));
  assert(allow.pageResponseAllows(200,'application/java-vm','',T.TYPE_OBJECT_SUBREQUEST,T,archive,site,true));
  assert(!allow(archive,T.TYPE_DOCUMENT,local,T,site,false,true));
  assert(!allow(archive,T.TYPE_SCRIPT,local,T,site,false,true));
  assert(!allow(archive,T.TYPE_OBJECT_SUBREQUEST,local,T,ET,false,true));
  assert(!allow(uri(ET+'/other.jar'),T.TYPE_OBJECT_SUBREQUEST,local,T,ET,false,true));
  assert(!allow(uri(site+'.evil.org/'),T.TYPE_DOCUMENT,local,T,'trusted-chrome',false,true));
  assert(!allow(uri(local+'/native/settings'),T.TYPE_XMLHTTPREQUEST,local,T,site,false,true));
  assert(!allow(uri(site+'/a.dll'),T.TYPE_OBJECT,local,T,site,false,true,'application/x-java-applet'));
  assert(!allow.pageResponseAllows(200,'application/x-msdownload','',T.TYPE_OBJECT_SUBREQUEST,T,archive,site,true));
  assert(!allow.pageResponseAllows(200,'application/java-vm','attachment',T.TYPE_OBJECT_SUBREQUEST,T,archive,site,true));
  const calls=[];assert.equal(allow.openInstitution('math',[{id:'math',url:start,enabled:true}],true,()=>true,()=>({loadURIWithFlags:(u)=>calls.push(u)}),()=>({}),()=>{}),'');assert.deepEqual(calls,[start]);
  assert.equal(allow.openInstitution('math',[{id:'math',url:start+'-changed',enabled:true}],true,()=>true,()=>({loadURIWithFlags:()=>{throw Error('unexpected')}}),()=>({}),()=>{}),'destination-denied');
 }finally{allow.configureCustomSites([]);}
});
