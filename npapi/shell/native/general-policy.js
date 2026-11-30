/* Independent policy for the browser process in which all NPAPI plugins are off.
 * Default scope permits top-level documents only on configured web origins;
 * their HTTP(S) subresources remain usable. Full scope allows normal browsing.
 * Not an OS sandbox. No institutional Java allowlist or bridge is widened. */
(function(root,factory){var api=factory();if(typeof module==='object'&&module.exports)module.exports=api;else root.MKSignGeneralPolicy=api;}(this,function(){
 'use strict';
 function allows(mode,origins,control,uri,type,top,system,source){
  if(!uri)return false;
  if(uri.prePath===control)return system&&type!=='document';
  if(type==='plugin')return false;
  if(mode==='full')return true;
  if(mode!=='default')return false;
  if(uri.scheme==='http'||uri.scheme==='https'){
   if(uri.userPass)return false;
   return !top||origins.indexOf(uri.prePath)!==-1;
  }
  if(uri.spec==='about:blank')return true;
  if(uri.scheme==='about')return system&&/^(about:(preferences|downloads|newtab|home|addons|support|blank|neterror|certerror))([?#]|$)/.test(uri.spec);
  if(uri.scheme==='chrome'||uri.scheme==='resource')return system;
  if(uri.scheme==='javascript')return !top||origins.indexOf(source)!==-1;
  if(uri.scheme==='data'||uri.scheme==='blob')return !top;
  return false;
 }
 function httpAllows(mode,origins,control,uri,type,system,source){
  if(!uri)return false;
  // Missing loadInfo must never authorize the local privileged bridge.
  if(uri.prePath===control)return !!type&&system&&type!=='document';
  if(!type)return mode==='full'&&(uri.scheme==='http'||uri.scheme==='https');
  return allows(mode,origins,control,uri,type,type==='document',system,source);
 }
 return {allows:allows,httpAllows:httpAllows};
}));
