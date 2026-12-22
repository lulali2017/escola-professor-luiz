(function(g){
"use strict";
const supported=Object.freeze(["files.read","files.create","files.mkdir","system.info","window.alwaysOnTop","audio.microphone"]);
function policy(id,hash,requested,approved){
 if(typeof id!=="string"||!/^[a-z0-9][a-z0-9-]{0,79}$/.test(id)||typeof hash!=="string"||!/^[a-f0-9]{64}$/.test(hash))throw Error("Identidade inválida");
 function validate(list){
  if(!Array.isArray(list)||list.length>supported.length||list.some(p=>!supported.includes(p))||new Set(list).size!==list.length)throw Error("Permissões inválidas");
 }
 validate(requested);validate(approved);
 if(approved.some(p=>!requested.includes(p)))throw Error("Permissão não solicitada");
 const granted=Object.freeze([...approved]);
 return Object.freeze({id,hash,granted,allows:(permission,appID,packageHash)=>appID===id&&packageHash===hash&&granted.includes(permission)});
}
g.RENASCEAppPermissions=Object.freeze({supported,policy});
})(globalThis);
