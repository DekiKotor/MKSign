const test=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const path=require('node:path');
const read=f=>fs.readFileSync(path.join(__dirname,'../native',f),'utf8');
test('saved sites use a sized HTML select in the XUL dialog',()=>{
 const xul=read('settings.xul'),css=read('mksign-settings.css');
 assert.match(xul,/xmlns:html="http:\/\/www\.w3\.org\/1999\/xhtml"/);
 assert.match(xul,/<html:select id="sites-list" size="5"[^>]*onchange="MKSignSettings.selectSite\(\);"/);
 assert.match(css,/#sites-list\s*\{[^}]*min-height:\s*124px/);
 assert.match(xul,/id="site-new"[^>]*MKSignSettings.newSite\(\)/);
});
test('saved websites render, can be selected and edited, preserve selection, and add without replacing',()=>{
 const elements=new Map();
 function node(ns,tag){return {namespaceURI:ns,localName:tag||'button',value:'',checked:false,selectedIndex:-1,children:[],setAttribute(){},appendChild(x){this.children.push(x);},removeChild(x){this.children.splice(this.children.indexOf(x),1);},get firstChild(){return this.children[0];}};}
 const document={getElementById(id){if(!elements.has(id))elements.set(id,node());return elements.get(id);},createElementNS:node};
 const initial=[{id:'ujp-etax',label:'eTax',url:'https://etax-fl.ujp.gov.mk/',enabled:true},{id:'test',label:'Test',url:'https://example.org/Test.htm',enabled:true,useJava:true}];
 let current={version:1,language:'en',startupMode:'application',enableFullBrowsing:false,defaultNavigationScope:'default',defaultProfileId:'ujp-etax',rememberSite:false,lastProfileId:'',shortcuts:initial};
 const host={getPreferences:()=>JSON.parse(JSON.stringify(current)),listProfiles:()=>current.shortcuts,getStatus:()=>({}),runAction(){},savePreferences(v,done){current=JSON.parse(JSON.stringify(v));done(null);}};
 const context={document,window:{confirm:()=>true},host};vm.createContext(context);const run=s=>vm.runInContext(s,context);
 run(read('settings.js')+'\nMKSignSettings.init(host);');
 const list=document.getElementById('sites-list');
 assert.equal(list.children.length,2);assert.equal(list.children[1].namespaceURI,'http://www.w3.org/1999/xhtml');assert.equal(list.children[1].value,'test');assert.match(list.children[1].textContent,/Test.*\[Java\]/);
 list.selectedIndex=1;run('MKSignSettings.selectSite();');assert.equal(document.getElementById('site-url').value,initial[1].url);
 document.getElementById('site-name').value='Edited';run('MKSignSettings.save();');assert.equal(current.shortcuts[1].label,'Edited');assert.equal(list.selectedIndex,1);
 run('MKSignSettings.newSite();');assert.equal(list.selectedIndex,-1);assert.equal(document.getElementById('site-name').value,'');
 document.getElementById('site-name').value='New';document.getElementById('site-url').value='https://example.net/';run('MKSignSettings.save();');assert.equal(current.shortcuts.length,3);assert.equal(current.shortcuts[0].id,'ujp-etax');assert.equal(current.shortcuts[1].label,'Edited');assert.equal(current.shortcuts[2].label,'New');assert.equal(list.selectedIndex,2);
});

test('institutional Java is visible but never serialized as custom flags',()=>{
 const elements=new Map();
 function node(ns,tag){return {namespaceURI:ns,localName:tag||'button',value:'',checked:false,selectedIndex:-1,children:[],setAttribute(){},appendChild(x){this.children.push(x);},removeChild(x){this.children.splice(this.children.indexOf(x),1);},get firstChild(){return this.children[0];}};}
 const document={getElementById(id){if(!elements.has(id))elements.set(id,node());return elements.get(id);},createElementNS:node};
 let current={version:1,language:'en',startupMode:'application',defaultNavigationScope:'default',defaultProfileId:'ujp-etax',shortcuts:[{id:'ujp-etax',label:'eTax',url:'https://etax-fl.ujp.gov.mk/',enabled:true},{id:'ujp-eservices',label:'e-UJP',url:'https://e-ujp.ujp.gov.mk/ureg/login.seam',enabled:true},{id:'test',label:'Math',url:'https://example.org/Test.htm',enabled:true,useJava:true,javaException:true}]};
 const host={getPreferences:()=>JSON.parse(JSON.stringify(current)),listProfiles:()=>current.shortcuts,getStatus:()=>({}),runAction(){},savePreferences(v,done){current=JSON.parse(JSON.stringify(v));done(null);}};
 const context={document,window:{confirm:()=>true},host};vm.createContext(context);const run=s=>vm.runInContext(s,context);
 run(read('settings.js')+'\nMKSignSettings.init(host);');
 const el=id=>document.getElementById(id);
 for(let i=0;i<2;i++){el('sites-list').selectedIndex=i;run('MKSignSettings.selectSite();');assert.equal(el('site-java').checked,true);assert.equal(el('site-java').disabled,true);assert.equal(el('site-java-exception').checked,true);assert.equal(el('site-java-exception').disabled,true);assert.equal(el('site-url').readOnly,true);el('site-name').value='Renamed '+i;run('MKSignSettings.save();');assert.equal(current.shortcuts[i].label,'Renamed '+i);assert.equal(current.shortcuts[i].useJava,false);assert.equal(current.shortcuts[i].javaException,false);}
 el('sites-list').selectedIndex=2;run('MKSignSettings.selectSite();');assert.equal(el('site-java').disabled,false);assert.equal(el('site-java').checked,true);assert.equal(el('site-java-exception').checked,true);assert.equal(el('site-url').readOnly,false);
 run('MKSignSettings.newSite();');assert.equal(el('site-java').checked,false);assert.equal(el('site-java').disabled,false);
});
