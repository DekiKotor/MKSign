const test=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
test('native blocked warning reaches Unicode prompt unchanged',()=>{
 const source=fs.readFileSync(require('node:path').join(__dirname,'../bootstrap.js'),'utf8');
 assert(!/[^\x00-\x7f]/.test(source));
 const line=source.split('\n').find(x=>x.includes('Live portal access is blocked'));
 let delivered='';
 vm.runInNewContext('function alert(s){Services.prompt.alert(null,"MKSign",s);} function invoke(){'+line+'} invoke();',{
 p:null,id:"ujp-etax",navReport:()=>{},prefs:()=>({language:'mk'}),Services:{prompt:{alert:(_w,_t,s)=>{delivered=s;}}}
 });
 assert.equal(delivered,'Пристапот до веб-страницата е привремено оневозможен.');
 assert(source.includes("mozIJSSubScriptLoader).loadSubScript(base+'mksign-shell.js',scope,'UTF-8')"));
});
