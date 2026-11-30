const test=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const path=require('node:path');
const bootstrap=fs.readFileSync(path.join(__dirname,'../bootstrap.js'),'utf8');
function route(site, snapshot, answers=[]){
 const start=bootstrap.indexOf('  activateProfile:function(id){', bootstrap.indexOf('var host={language:prefs().language'));
 const end=bootstrap.indexOf('  getActiveProfileId:',start);
 assert(start>=0&&end>start);
 const calls=[];
 const settings={language:'en',shortcuts:[site],rememberSite:false,startupMode:'application'};
 const scope={profiles:[site],live:true,completion:settings,prefix:'',
  liveGuard:{ready:true,openInstitution(id,_p,_r,_permit,browser){calls.push(['in-place',id,browser()]);return ''; }},
  w:{gBrowser:{selectedBrowser:'current-browser'}},ui:{getMode:()=> 'application'},
  Services:{prefs:{prefIsLocked:()=>true},prompt:{confirm:()=>answers.shift()===true}},
  get:(k,d)=>k==='customJavaSites'?JSON.stringify(snapshot):k==='javaacceptance'?'true':d,
  ensureJavaWarmup:()=>true,prefs:()=>JSON.parse(JSON.stringify(settings)),alert:m=>calls.push(['notice',m]),
  saveCompletion:(v,done)=>{calls.push(['save',v]);done(null);},nativeRequest:()=>calls.push(['general']),navReport:()=>{},Ci:{nsIContentPolicy:{TYPE_DOCUMENT:1}}};
 vm.runInNewContext('var host={'+bootstrap.slice(start,end)+'};host.activateProfile("test");',scope);
 return calls;
}
const site={id:'test',url:'https://example.org/Test.htm',enabled:true,label:'Test'};
test('approved Java shortcut opens selected browser, never general browser',()=>{
 assert.deepEqual(route({...site,useJava:true},[{id:site.id,url:site.url,exception:false}]),[['in-place','test','current-browser']]);
});
test('new Java permission selects shortcut for next launch instead of general browser',()=>{
 let calls=route({...site,useJava:true},[]);
 assert.equal(calls[0][0],'save');assert.equal(calls[0][1].defaultProfileId,'test');assert.equal(calls[0][1].startupMode,'application');assert.equal(calls.some(c=>c[0]==='general'),false);
 calls=route(site,[],[true]);assert.equal(calls[0][1].shortcuts[0].useJava,true);
});
test('non-Java shortcut requires explicit permission before launching general browser',()=>{
 assert.deepEqual(route(site,[],[false,false]),[]);
 assert.deepEqual(route(site,[],[false,true]),[['general']]);
});
test('save websites persists changed Java checkbox without separate Update click',()=>{
 const source=fs.readFileSync(path.join(__dirname,'../native/settings.js'),'utf8');
 const elements=new Map();
 function node(){return {value:'',checked:false,selectedIndex:-1,children:[],localName:'button',setAttribute(){},appendChild(x){this.children.push(x);},removeChild(x){this.children.splice(this.children.indexOf(x),1);},get firstChild(){return this.children[0];}};}
 const document={getElementById(id){if(!elements.has(id))elements.set(id,node());return elements.get(id);},createElementNS:node};
 let current={version:1,language:'en',startupMode:'application',enableFullBrowsing:false,defaultNavigationScope:'default',defaultProfileId:'test',rememberSite:false,lastProfileId:'',shortcuts:[{...site}]};
 const host={getPreferences:()=>JSON.parse(JSON.stringify(current)),listProfiles:()=>current.shortcuts,getStatus:()=>({}),runAction(){},savePreferences(v,done){current=JSON.parse(JSON.stringify(v));done(null);}};
 const context={document,window:{confirm:()=>true},host};vm.createContext(context);vm.runInContext(source+'\nMKSignSettings.init(host);',context);
 document.getElementById('sites-list').selectedIndex=0;
 vm.runInContext('MKSignSettings.selectSite();',context);
 document.getElementById('site-java').checked=true;
 vm.runInContext('MKSignSettings.save();',context);
 assert.equal(current.shortcuts.length,1);assert.equal(current.shortcuts[0].useJava,true);
});
