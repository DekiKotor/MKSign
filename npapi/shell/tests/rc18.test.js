const test=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const path=require('node:path');
test('legacy compatibility defaults off, requires confirmation, persists only its own setting, can be disabled',()=>{
 const elements=new Map();
 function node(){return {value:'',checked:false,selectedIndex:-1,children:[],localName:'button',setAttribute(){},appendChild(x){this.children.push(x);},removeChild(x){this.children.splice(this.children.indexOf(x),1);},get firstChild(){return this.children[0];}};}
 const document={getElementById(id){if(!elements.has(id))elements.set(id,node());return elements.get(id);},createElementNS:node};
 let current={version:1,language:'en',startupMode:'application',defaultNavigationScope:'default',defaultProfileId:'ujp-etax',shortcuts:[{id:'ujp-etax',url:'https://etax-fl.ujp.gov.mk/',label:'eTax',enabled:true}]};
 let allow=false,saves=0;
 const host={getPreferences:()=>JSON.parse(JSON.stringify(current)),listProfiles:()=>current.shortcuts,getStatus:()=>({}),runAction(){},savePreferences(v,done){saves++;current=JSON.parse(JSON.stringify(v));done(null);}};
 const context={document,window:{confirm:()=>allow},host};vm.createContext(context);
 const run=s=>vm.runInContext(s,context);
 run(fs.readFileSync(path.join(__dirname,'../native/settings.js'),'utf8')+'\nMKSignSettings.init(host);');
 const box=document.getElementById('legacy-java-compat');assert.equal(box.checked,false);
 box.checked=true;run('MKSignSettings.saveLegacyJava()');assert.equal(saves,0);assert.equal(box.checked,false);
 allow=true;box.checked=true;run('MKSignSettings.saveLegacyJava()');assert.equal(saves,1);assert.equal(current.legacyJavaCompatibility,true);assert.equal(current.shortcuts[0].id,'ujp-etax');
 box.checked=false;run('MKSignSettings.saveLegacyJava()');assert.equal(saves,2);assert.equal(current.legacyJavaCompatibility,false);
});
