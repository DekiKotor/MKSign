const fs=require('fs'),vm=require('vm'),assert=require('assert');
const src=fs.readFileSync('assets/fixture.js','utf8');
function test(ping, env, roundtrip) {
 const messages=[], elements={result:{},engine:{},javaenv:{},ping:{},roundtrip:{},fixture:{ping,environment:env,roundtrip}};
 const context={document:{getElementById:id=>elements[id]},navigator:{javaEnabled:()=>true},window:{},XMLHttpRequest:function(){this.open=()=>{};this.setRequestHeader=()=>{};this.send=m=>messages.push(m)}};
 vm.runInNewContext(src,context); elements.ping.onclick();elements.roundtrip.onclick();return messages;
}
const a=test(()=> 'JAVA_OK',()=>{throw new TypeError('optional method failed')},()=> 'ROUNDTRIP_PASS');
assert(a.includes('JAVA_CALL:JAVA_OK'));assert(a.includes('JAVA_ENV:UNAVAILABLE:TypeError'));assert(!a.some(x=>x==='LIVECONNECT:ROUNDTRIP_PASS'));
const b=test(()=>{throw new TypeError('ping failed')},()=> 'env',()=> 'NOT_READY'); assert(b.includes('JAVA_CALL:BRIDGE_UNAVAILABLE:TypeError'));assert(!b.includes('JAVA_CALL:JAVA_OK'));
console.log('JS fixture regression tests PASS (2 cases)');
