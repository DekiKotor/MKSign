const test = require('node:test');
const assert = require('node:assert/strict');
const policy = require('../native/general-policy.js');
const uri = (spec) => { const u = new URL(spec); return {spec, scheme:u.protocol.slice(0,-1),prePath:u.origin,userPass:u.username||u.password}; };
const control='http://127.0.0.1:12345';
const allowed=['https://example.com'];
test('general default navigation only permits configured top-level web origins',()=>{
 assert.equal(policy.allows('default',allowed,control,uri('https://example.com/path'),'document',true,false,''),true);
 assert.equal(policy.allows('default',allowed,control,uri('https://example.net/path'),'document',true,false,''),false);
 assert.equal(policy.allows('default',allowed,control,uri('https://example.net/image'),'image',false,false,''),true);
});
test('full browsing does not grant plugin or control endpoint access to web content',()=>{
 assert.equal(policy.allows('full',allowed,control,uri('https://example.net'),'document',true,false,''),true);
 assert.equal(policy.allows('full',allowed,control,uri('https://example.net'),'plugin',false,false,''),false);
 assert.equal(policy.allows('full',allowed,control,uri(control+'/native/settings'),'xhr',false,false,''),false);
});

test('full HTTP works with missing channel metadata, bridge still fails closed',()=>{
 const http=policy.httpAllows;
 assert.equal(http('full',allowed,control,uri('https://example.org/'),' ',false,''),true);
 assert.equal(http('full',allowed,control,uri('https://example.org/'),'',false,''),true);
 assert.equal(http('default',allowed,control,uri('https://example.org/'),'',false,''),false);
 assert.equal(http('full',allowed,control,uri(control+'/general/window'),'',true,''),false);
 assert.equal(http('full',allowed,control,uri(control+'/general/window'),'resource',false,''),false);
 assert.equal(http('full',allowed,control,uri(control+'/general/window'),'resource',true,''),true);
});
