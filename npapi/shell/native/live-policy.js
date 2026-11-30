/* Page-only native browser policy. The CONNECT broker is a separate gate.
 * Never execute a javascript: URL in chrome: allow the native content handler
 * to perform its ordinary origin/CSP checks. No Java or external schemes. */
var portalOrigins=['https://etax-fl.ujp.gov.mk','https://e-ujp.ujp.gov.mk'];
var customSites=[];
function configureCustomSites(sites){
 if(!Array.isArray(sites))throw new Error('Invalid Java sites');
 customSites=sites.map(function(s){
  if(!s||typeof s.id!=='string'||!/^https:\/\/[a-z0-9.-]+$/.test(s.origin)||portalOrigins.indexOf(s.origin)!==-1||typeof s.url!=='string'||(s.url!==s.origin&&s.url.indexOf(s.origin+'/')!==0&&s.url.indexOf(s.origin+'?')!==0))throw new Error('Invalid Java site snapshot');
  return {id:s.id,origin:s.origin,url:s.url};
 });
}
function customOrigin(origin){return customSites.some(function(s){return s.origin===origin;});}
function customStart(uri){return customSites.some(function(s){return s.url===uri.spec||s.url+'/'===uri.spec;});}
function approvedSource(source,local,fixture){
 return portalOrigins.indexOf(source)!==-1 || customOrigin(source) || (!!fixture && source===local);
}
function typeIs(type,types,names){
 return names.some(function(n){return typeof types[n]==='number'&&type===types[n];});
}
function documentType(type,types){return typeIs(type,types,['TYPE_DOCUMENT','TYPE_SUBDOCUMENT','TYPE_INTERNAL_FRAME','TYPE_INTERNAL_IFRAME']);}
function resourceType(type,types){return typeIs(type,types,[
 'TYPE_SCRIPT','TYPE_IMAGE','TYPE_STYLESHEET','TYPE_FONT','TYPE_XMLHTTPREQUEST','TYPE_FETCH',
 'TYPE_IMAGESET','TYPE_INTERNAL_SCRIPT','TYPE_INTERNAL_IMAGE','TYPE_INTERNAL_IMAGE_PRELOAD',
 'TYPE_INTERNAL_SCRIPT_PRELOAD','TYPE_INTERNAL_STYLESHEET','TYPE_INTERNAL_STYLESHEET_PRELOAD',
 'TYPE_INTERNAL_XMLHTTPREQUEST','TYPE_INTERNAL_FETCH','TYPE_INTERNAL_FONTS','TYPE_INTERNAL_FONT']);}
function javaArchive(uri){
 if(!uri)return false;
 var path=(uri.path||uri.spec.substring(uri.prePath.length)).split(/[?#]/)[0];
 return (uri.prePath===portalOrigins[0]&&/^\/{1,2}registration\/Signer\.jar$/.test(path)) || (customOrigin(uri.prePath)&&/\.(?:jar|class)$/i.test(path));
}
function javaResource(uri,type,types,source,javaAcceptance,mime){
 if(!javaAcceptance||!uri||uri.scheme!=='https'||(uri.prePath!==portalOrigins[0]&&!customOrigin(uri.prePath))||source!==uri.prePath||uri.userPass||(uri.port!==-1&&uri.port!==443))return false;
 if(typeIs(type,types,['TYPE_OBJECT','TYPE_INTERNAL_OBJECT','TYPE_INTERNAL_EMBED'])){
  // A Java applet can present the document/codebase rather than the archive as its object URI.
  return /^application\/x-java-(?:applet|vm)(?:$|[;\s])/i.test(mime||'') && (!/\.(?:jar|jnlp|class|dll|exe)(?:$|[;\/?#])/i.test(uri.spec)||javaArchive(uri));
 }
 return javaArchive(uri)&&typeIs(type,types,['TYPE_OBJECT_SUBREQUEST','TYPE_INTERNAL_OBJECT_SUBREQUEST','TYPE_OTHER']);
}
// Only the three fixed startup resources are permitted on the session's
// existing loopback origin. Never give an institutional principal local access.
function startupResource(uri,type,local,types,source,javaAcceptance,mime){
 if(!javaAcceptance||!uri||uri.prePath!==local||uri.userPass||(source&&source!==local&&source!=='trusted-chrome'))return false;
 var path=uri.spec.substring(local.length);
 if(path==='/java-startup/'&&type===types.TYPE_DOCUMENT)return !source||source==='trusted-chrome'||source===local;
 if(path==='/java-startup/start.js')return source===local&&typeIs(type,types,['TYPE_SCRIPT','TYPE_INTERNAL_SCRIPT','TYPE_INTERNAL_SCRIPT_PRELOAD']);
 if(path==='/java-startup/'||path==='/java-startup/fixture.jar'){
  if(typeIs(type,types,['TYPE_OBJECT','TYPE_INTERNAL_OBJECT','TYPE_INTERNAL_EMBED']))return source===local&&/^application\/x-java-(?:applet|vm)(?:$|[;\s])/i.test(mime||'');
  return path==='/java-startup/fixture.jar'&&(!source||source===local)&&typeIs(type,types,['TYPE_OBJECT_SUBREQUEST','TYPE_INTERNAL_OBJECT_SUBREQUEST','TYPE_OTHER']);
 }
 return false;
}
function pageAllows(uri,type,local,types,source,fixture,javaAcceptance,mime){
 if(!uri)return false;
 var doc=documentType(type,types), approved=approvedSource(source,local,fixture), chrome=source==='trusted-chrome';
 if(uri.spec==='about:blank')return doc&&(!source||chrome||approved||source===local);
 if(uri.scheme==='javascript')return approved&&(doc||typeIs(type,types,['TYPE_SCRIPT','TYPE_INTERNAL_SCRIPT']));
 if(uri.scheme==='data')return approved&&typeIs(type,types,['TYPE_IMAGE','TYPE_IMAGESET','TYPE_INTERNAL_IMAGE','TYPE_INTERNAL_IMAGE_PRELOAD'])&&
  /^data:image\/(?:png|gif|jpe?g|webp|x-icon|vnd\.microsoft\.icon)(?:;|,)/i.test(uri.spec);
 if(uri.prePath===local){
  // The control origin is not a portal. Never expose it to institutional content.
  if(source&&!chrome&&source!==local)return false;
  if(!fixture)return startupResource(uri,type,local,types,source,javaAcceptance,mime)||(doc&&type===types.TYPE_DOCUMENT&&uri.spec===local+'/')||
    ((!source||chrome)&&typeIs(type,types,['TYPE_XMLHTTPREQUEST','TYPE_INTERNAL_XMLHTTPREQUEST']));
  if(!source||chrome)return (doc&&type===types.TYPE_DOCUMENT&&uri.spec===local+'/')||
    typeIs(type,types,['TYPE_XMLHTTPREQUEST','TYPE_INTERNAL_XMLHTTPREQUEST']);
  return doc||resourceType(type,types);
 }
 if(uri.scheme!=='https'||(uri.port!==-1&&uri.port!==443)||uri.userPass)return false;
 if(portalOrigins.indexOf(uri.prePath)===-1&&!(javaAcceptance&&customOrigin(uri.prePath)))return false;
 if(javaResource(uri,type,types,source,javaAcceptance,mime))return true;
 var path=(uri.path||uri.spec.substring(uri.prePath.length)).split(/[?#]/)[0];
 try{path=decodeURIComponent(path);}catch(e){return false;}
 if(/\.(?:jar|jnlp|class|xpi|exe|dll|msi|cab|zip|bat|cmd|ps1)(?:$|[;\/])/i.test(path))return false;
 // Only the fixed shortcuts may start with missing source; native chrome can
 // navigate approved origins (including history and redirects). A same-origin
 // page may navigate its own routes, including extensionless actions and redirects.
 if(doc){
  if(type===types.TYPE_DOCUMENT&&!source&&(uri.spec===portalOrigins[0]+'/'||uri.spec===portalOrigins[1]+'/ureg/login.seam'||(javaAcceptance&&customStart(uri))))return true;
  return chrome||source===uri.prePath;
 }
 // Some browser-originated resource checks carry no web principal (e.g.
 // favicon and preload). Preserve RC3's GET/HEAD resource behavior in that
 // case; a known foreign or opaque principal is never treated as missing.
 return resourceType(type,types)&&(!source||chrome||source===uri.prePath);
}
/* requestOrigin is supplied by the native content-policy callback, not an HTTP
 * header. Use it only if the engine omitted the principal; never overwrite a
 * present system, null, or conflicting principal with an origin hint. */
function pageSource(principal,origin,isSystem){
 try{
  if(principal){if(isSystem(principal))return 'trusted-chrome';return principal.URI?principal.URI.prePath:'unknown-principal';}
  return origin&&origin.prePath?origin.prePath:'';
 }catch(e){return 'unknown-principal';}
}
function newDenialQueue() {
 var entries=[];
 return {
  add:function(uri,type,classification,reason){
   var scheme='missing', host='-', port='-';
   try{
    if(uri && /^[a-z][a-z0-9+.-]{0,23}$/i.test(uri.scheme))scheme=uri.scheme;
    if(scheme==='http'||scheme==='https'){
     var h=uri.asciiHost;
     if(typeof h==='string'&&/^[a-z0-9.:-]{1,253}$/i.test(h))host=h;
     port=uri.port===-1?(scheme==='https'?443:80):uri.port;
     if(typeof port!=='number'||port<1||port>65535)port='-';
    }
   }catch(e){}
   var key=reason+' scheme='+scheme+' host='+host+' port='+port+' category='+(typeof type==='number'?type:'unknown')+' class='+classification;
   for(var i=0;i<entries.length;i++){if(entries[i].key===key){if(entries[i].count<1000000)entries[i].count++;return;}}
   if(entries.length<24)entries.push({key:key,count:1});
  },
  drain:function(){var result=entries;entries=[];return result;}
 };
}
if(typeof module!=='undefined'){module.exports=pageAllows;module.exports.newDenialQueue=newDenialQueue;}

function openInstitution(id, profiles, ready, permit, browser, principal, report) {
 var known={'ujp-etax':'https://etax-fl.ujp.gov.mk/','ujp-eservices':'https://e-ujp.ujp.gov.mk/ureg/login.seam'};
 var site=customSites.filter(function(s){return s.id===id;})[0];
 var url=Object.prototype.hasOwnProperty.call(known,id)?known[id]:(site?site.url:null);
 if(!url)return 'unknown-institution';
 report('clicked',id);
 if(!ready){report('not-ready',id);return 'session-not-ready';}
 if(!profiles.some(function(p){return p.id===id&&p.enabled===true&&p.url===url;})||!permit(url)){
  report('denied',id);return 'destination-denied';
 }
 report('requested',id);
 try{browser().loadURIWithFlags(url,{flags:0,triggeringPrincipal:principal()});}
 catch(e){report('failed',id);return 'native-dispatch-failed';}
 report('dispatched',id);
 return '';
}
if(typeof module!=='undefined')module.exports.openInstitution=openInstitution;

function pageMethodAllows(method,uri,type,local,types,source,fixture,javaAcceptance,mime){
 if(method!=='GET'&&method!=='HEAD'&&method!=='POST')return false;
 if(uri&&uri.prePath===local&&uri.spec.indexOf(local+'/java-startup/')===0&&method==='POST')return false;
 if(!pageAllows(uri,type,local,types,source,fixture,javaAcceptance,mime))return false;
 return method!=='POST'||(source===uri.prePath&&
  (documentType(type,types)||typeIs(type,types,['TYPE_XMLHTTPREQUEST','TYPE_INTERNAL_XMLHTTPREQUEST','TYPE_FETCH','TYPE_INTERNAL_FETCH'])));
}
if(typeof module!=='undefined'){
 module.exports.pageMethodAllows=pageMethodAllows;
 module.exports.pageSource=pageSource;
 module.exports.documentType=documentType;
 module.exports.javaResource=javaResource;
 module.exports.configureCustomSites=configureCustomSites;
}

/* Redirects are checked at the next channel. Their intermediate response may
 * have no HTML body or Content-Type; do not cancel before native redirect.
 * 304 likewise reuses a previously validated cached entity. */
function pageResponseAllows(status,contentType,disposition,type,types,uri,source,javaAcceptance,local){
 if(/^\s*attachment/i.test(disposition||''))return false;
 if(status>=300&&status<400)return true;
 if(local&&uri&&uri.spec===local+'/java-startup/fixture.jar'&&startupResource(uri,type,local,types,source,javaAcceptance,'application/x-java-applet'))return /^application\/(?:java-archive|x-java-archive|octet-stream)(?:$|;)/i.test(contentType||'');
 if(javaResource(uri,type,types,source,javaAcceptance,'application/x-java-applet')&&javaArchive(uri)){
  if(customOrigin(uri.prePath)&&/^(?:application\/(?:java-vm|java|x-java-class))(?:$|;)/i.test(contentType||''))return true;
  return /^(?:application\/(?:java-archive|x-java-archive|octet-stream|x-java-applet|x-java-vm)|binary\/octet-stream)(?:$|;)/i.test(contentType||'');
 }
 if(!documentType(type,types))return !/^(?:application\/(?:java-archive|x-java-archive|x-java-applet|x-java-jnlp-file|x-xpinstall|x-msdownload|x-msdos-program))(?:$|;)/i.test(contentType||'');
 return /^(?:text\/html|application\/xhtml\+xml)(?:$|;)/i.test(contentType||'');
}
if(typeof module!=='undefined')module.exports.pageResponseAllows=pageResponseAllows;
