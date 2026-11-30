const test=require('node:test'), assert=require('node:assert/strict');
const fs=require('node:fs'), vm=require('node:vm'), path=require('node:path');
const allow=require('../native/live-policy.js');
const local='http://127.0.0.1:1234', target=local+'/java-startup/';
const T={TYPE_DOCUMENT:6,TYPE_SUBDOCUMENT:7,TYPE_SCRIPT:2,TYPE_XMLHTTPREQUEST:11,TYPE_OBJECT:5,TYPE_OBJECT_SUBREQUEST:12,TYPE_OTHER:1};
function uri(s){let u=new URL(s);return {spec:s,prePath:u.origin,scheme:u.protocol.slice(0,-1),port:+u.port||-1,userPass:u.username||u.password};}
test('Java startup permits only fixed same-session loopback resources',()=>{
 const jar=uri(target+'fixture.jar'), page=uri(target), js=uri(target+'start.js');
 assert(allow(page,T.TYPE_DOCUMENT,local,T,'trusted-chrome',false,true));
 assert(allow(js,T.TYPE_SCRIPT,local,T,local,false,true));
 assert(allow(page,T.TYPE_OBJECT,local,T,local,false,true,'application/x-java-applet'));
 assert(allow(jar,T.TYPE_OBJECT_SUBREQUEST,local,T,local,false,true));
 assert(allow.pageResponseAllows(200,'application/java-archive','',T.TYPE_OBJECT_SUBREQUEST,T,jar,local,true,local));
 assert(!allow.pageResponseAllows(200,'application/x-msdownload','',T.TYPE_OBJECT_SUBREQUEST,T,jar,local,true,local));
 assert(!allow(page,T.TYPE_DOCUMENT,local,T,'trusted-chrome',false,false));
 for(const source of ['https://etax-fl.ujp.gov.mk','https://evil.invalid','unknown-principal']){
  assert(!allow(page,T.TYPE_DOCUMENT,local,T,source,false,true));assert(!allow(jar,T.TYPE_OBJECT_SUBREQUEST,local,T,source,false,true));
 }
 assert(!allow(page,T.TYPE_SUBDOCUMENT,local,T,local,false,true));
 assert(!allow(jar,T.TYPE_DOCUMENT,local,T,local,false,true));
 assert(!allow(jar,T.TYPE_SCRIPT,local,T,local,false,true));
 assert(!allow(uri(target+'evil.jar'),T.TYPE_OBJECT_SUBREQUEST,local,T,local,false,true));
 assert(!allow(uri(target+'fixture.jar?x=1'),T.TYPE_OBJECT_SUBREQUEST,local,T,local,false,true));
 assert(!allow(uri(local+'/native/settings'),T.TYPE_XMLHTTPREQUEST,local,T,local,false,true));
 assert(!allow.pageMethodAllows('POST',page,T.TYPE_DOCUMENT,local,T,local,false,true));
});
const pageScript=fs.readFileSync(path.join(__dirname,'../../assets/java-warmup.js'),'utf8');
function page(runtime,roundtrip,callback=true){
 let now=0, state='waiting', timers=[], calls=0;
 const context={Date:{now:()=>now},document:{getElementById:id=>id==='fixture'?plugin:{setAttribute(_k,v){state=v;}}},window:{setTimeout:fn=>timers.push(fn)}};
 const plugin={ping:()=> 'JAVA_OK',runtime:()=>runtime,roundtrip(challenge){calls++;if(callback)context.window.fixtureCallback(challenge);return roundtrip;}};
 vm.runInNewContext(pageScript,context);
 return {step(ms=750){now+=ms;timers.shift()();},state:()=>state,calls:()=>calls};
}
test('startup page requires exact Java version and actual LiveConnect callback',()=>{
 let p=page('1.8.0_291','ROUNDTRIP_PASS');p.step();assert.equal(p.state(),'ready');
 p=page('1.8.0_513','ROUNDTRIP_PASS');p.step();assert.equal(p.state(),'failed');assert.equal(p.calls(),0);
 p=page('1.8.0_291','ROUNDTRIP_PASS',false);p.step();assert.equal(p.state(),'waiting');p.step(120000);assert.equal(p.state(),'failed');
});
const bootstrap=fs.readFileSync(path.join(__dirname,'../bootstrap.js'),'utf8');
const begin=bootstrap.indexOf(' function ensureJavaWarmup(id){'), end=bootstrap.indexOf(" var lastReport='';",begin);
assert(begin>=0&&end>begin);
function gate(java=true){
 let timers=[], requested=[], dispatched=[], state='waiting', status='waiting', now=0, loads=0, alerts=[];
 const doc={documentURI:target,getElementById:()=>({getAttribute:()=>state})};
 const browser={currentURI:{spec:local+'/'},contentDocument:null,loadURIWithFlags(url){loads++;this.currentURI.spec=url;this.contentDocument=doc;}};
 const w={closed:false,gBrowser:{selectedBrowser:browser},setTimeout(fn){timers.push(fn);return timers.length;},clearTimeout(){}};
 const context={origin:local,w,prefix:'',javaWarmupComplete:false,javaWarmupOwner:null,get:()=>java?'true':'false',Services:{prefs:{prefIsLocked:()=>true},scriptSecurityManager:{getSystemPrincipal:()=>({})}},Date:{now:()=>now},nativeRequest:(path,body,done)=>{requested.push([path,body]);done(null,status);},host:{activateProfile(id){dispatched.push(id);}},log(){},alert(m){alerts.push(m);}};
 vm.createContext(context);vm.runInContext(bootstrap.slice(begin,end),context);
 return {start:id=>context.ensureJavaWarmup(id),step(ms=500){now+=ms;timers.shift()();},ready(){state='ready';},privateReady(){status='ready';},fail(){state='failed';},dispatched,requested,loads:()=>loads,alerts,leave(){browser.currentURI.spec='https://example.org/';}};
}
test('Java shortcut waits for both applet and private runtime; does not repeat in same session',()=>{
 const g=gate();assert.equal(g.start('ujp-etax'),false);assert.equal(g.start('math'),false);assert.equal(g.loads(),1);
 g.step();assert.equal(g.requested.length,0);assert.deepEqual(g.dispatched,[]);
 g.ready();g.step();assert.equal(g.requested.length,1);assert.deepEqual(g.dispatched,[]);
 g.privateReady();g.step();assert.deepEqual(g.dispatched,['math']);assert.equal(g.start('math'),true);assert.equal(g.loads(),1);
});
test('failed or timed-out warmup never dispatches institution; non-Java mode unchanged',()=>{
 let g=gate();g.start('math');g.fail();g.step();assert.deepEqual(g.dispatched,[]);assert.equal(g.alerts.length,1);
 g=gate();g.start('math');g.step(135001);assert.deepEqual(g.dispatched,[]);assert.equal(g.alerts.length,1);
 g=gate(false);assert.equal(g.start('math'),true);assert.equal(g.loads(),0);
 g=gate();g.start('math');g.step();g.leave();g.step();assert.deepEqual(g.dispatched,[]);
});
