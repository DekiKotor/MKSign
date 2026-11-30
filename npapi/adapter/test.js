const assert = require('assert');
const vm = require('vm');
const fs = require('fs');
const code = fs.readFileSync(__dirname+'/repair.js','utf8');
const ctx = vm.createContext({}); vm.runInContext(code,ctx);
const repair = ctx.repairLogin;
const origin = 'https://etax-fl.ujp.gov.mk';
function fixture(options={}) {
 const f={method:'post',action:origin+'/',getAttribute(k){return k==='id'||k==='name'?'login':null}};
 const controls=[['userName','text'],['password','password'],['j_captcha_response','text'],['Submit','submit']].map(([name,type])=>({name,type,attrs:{},get form(){return this.attrs.form==='login' && !options.fail ? f : null},getAttribute(k){return this.attrs[k]??null},hasAttribute(k){return k in this.attrs},setAttribute(k,v){this.attrs[k]=v},removeAttribute(k){delete this.attrs[k]},get value(){throw Error('field value read')}}));
 const doc={location:{origin:options.origin||origin,host:'etax-fl.ujp.gov.mk'},forms:[f],getElementById(){return f},querySelectorAll(s){if(s==='[id="login"]')return options.duplicate?[f,{}]:[f];return controls.filter(e=>s===`input[name="${e.name}"]`)},createElement(){return {set href(v){Object.assign(this,{protocol:new URL(v).protocol,host:new URL(v).host,pathname:new URL(v).pathname,username:new URL(v).username,password:new URL(v).password})}}}};
 return {doc,f,controls};
}
let x=fixture();assert.equal(repair(x.doc),'FORM_REPAIR_PASS');assert(x.controls.every(e=>e.form===x.f));assert.equal(repair(x.doc),'ALREADY_ASSOCIATED');console.log('PASS association and idempotence');
x=fixture();assert.equal(repair(x.doc),'FORM_REPAIR_PASS');console.log('PASS fresh document reload');
x=fixture({origin:'https://example.com'});assert.equal(repair(x.doc),'SKIP_ORIGIN');assert(x.controls.every(e=>!e.form));console.log('PASS origin guard');
x=fixture();x.f.action='https://example.com/';assert.equal(repair(x.doc),'SKIP_DESTINATION');console.log('PASS destination guard');
x=fixture();x.controls[3].attrs.formaction='https://example.com/';assert.equal(repair(x.doc),'SKIP_CONFLICT');console.log('PASS submit override guard');
x=fixture({duplicate:true});assert.equal(repair(x.doc),'SKIP_ID');console.log('PASS duplicate ID guard');
x=fixture({fail:true});assert.equal(repair(x.doc),'REPAIR_FAILED');assert(x.controls.every(e=>!e.hasAttribute('form')));console.log('PASS rollback');
x=fixture();x.controls[2].type='password';assert.equal(repair(x.doc),'SKIP_CONFLICT');console.log('PASS type guard');
