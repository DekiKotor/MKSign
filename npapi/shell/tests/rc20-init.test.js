const test=require('node:test'), assert=require('node:assert/strict'), fs=require('node:fs'), vm=require('node:vm'), path=require('node:path');
const source=fs.readFileSync(path.join(__dirname,'../bootstrap.js'),'utf8');
test('first-use instructions remain until verified fixture; no automatic diagnostic',()=>{
 const start=source.indexOf(' if(completion&&live&&!exitProbe&&!startupSiteChosen)');
 const end=source.indexOf(" if(exitProbe==='B'",start);assert.ok(start>=0&&end>start);
 const code=source.slice(start,end);
 function run(initialized,notice='',locked=true,java=true){
  const calls=[];
  const scope={completion:true,live:true,exitProbe:'',startupSiteChosen:false,active:true,ui:{},liveGuard:{ready:true},origin:'local',prefix:'',w:{closed:false,gBrowser:{currentURI:{prePath:'local'}},setTimeout:f=>f()},Services:{prefs:{prefIsLocked:k=>k==='javaInitialized'?locked:true}},get:k=>({javaacceptance:java?'true':'false',javaInitialized:initialized?'true':'false',javaInitNotice:notice}[k]||''),prefs:()=>({defaultProfileId:'ujp-etax'}),host:{activateProfile:id=>calls.push(id)},action:()=>{throw Error('unexpected diagnostic');}};
  vm.runInNewContext(code,scope);return calls;
 }
 assert.deepEqual(run(false),[]);assert.deepEqual(run(true,'catalog-missing'),[]);
 assert.deepEqual(run(true,'expiration-block'),[]);assert.deepEqual(run(true,'',false),[]);
 assert.deepEqual(run(true),['ujp-etax']);assert.deepEqual(run(false,'',true,false),['ujp-etax']);
});
test('privileged toolbar action is only installed for Java institutional sessions',()=>{
 const start=source.indexOf(' if(completion&&live&&!fixture&&!exitProbe&&');
 const end=source.indexOf(' try{ui=scope.MKSignShell.mount',start);assert.ok(start>=0&&end>start);
 const code=source.slice(start,end);
 function run(java,fixture,ready,locked=true){const calls=[];const scope={completion:true,live:true,fixture,exitProbe:'',prefix:'',Services:{prefs:{prefIsLocked:()=>locked}},get:()=>java?'true':'false',host:{},liveGuard:{ready},alert:()=>calls.push('alert'),action:(name,cb)=>{calls.push(name);cb(null);}};vm.runInNewContext(code,scope);assert.deepEqual(calls,[]);if(scope.host.initializeJava)scope.host.initializeJava();return calls;}
 assert.deepEqual(run(true,false,true),['runFixture']);assert.deepEqual(run(true,false,false),['alert']);assert.deepEqual(run(false,false,true),[]);assert.deepEqual(run(true,true,true),[]);assert.deepEqual(run(true,false,true,false),[]);
});
test('fixture confirmation discloses shared state, and cancellation blocks the request',()=>{
 const start=source.indexOf("  if(name==='runFixture'&&!Services.prompt.confirm");
 const end=source.indexOf('\n',start);assert.ok(start>=0&&end>start);
 const code='(function(){'+source.slice(start,end)+'\nproceed();})()';
 for(const language of ['en','mk'])for(const confirmed of [true,false]){
  let requested=0, cancelled=0, message='';
  vm.runInNewContext(code,{name:'runFixture',w:{},prefs:()=>({language}),Services:{prompt:{confirm:(_w,_title,text)=>{message=text;return confirmed;}}},done:err=>{assert.equal(err.message,'Cancelled');cancelled++;},proceed:()=>requested++});
  assert.match(message,language==='en'?/per-user deployment settings/:/кориснички поставки/);
  assert.equal(requested,confirmed?1:0);assert.equal(cancelled,confirmed?0:1);
 }
});
