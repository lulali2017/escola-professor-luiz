(function(g){
"use strict";
const key="renasce-center-v1";
function validate(p){
 if(!p||typeof p!=="object")throw Error("Preferências inválidas");
 const out={};
 for(const [k,max] of [["favorites",100],["history",20]]){
  if(!Array.isArray(p[k])||p[k].length>max||p[k].some(x=>typeof x!=="string"||!/^[a-z0-9][a-z0-9-]{0,79}$/.test(x)))throw Error("Lista inválida: "+k);
  out[k]=[...new Set(p[k])];
 }
 return out;
}
function exportJSON(){
 const p=validate(JSON.parse(localStorage.getItem(key)||'{"favorites":[],"history":[]}'));
 return JSON.stringify({format:"renasce-center-preferences",version:1,...p},null,2);
}
function importJSON(text,confirmed){
 if(confirmed!==true)throw Error("Confirmação necessária");
 if(typeof text!=="string"||text.length>32768)throw Error("Arquivo inválido");
 const p=JSON.parse(text);
 if(p.format!=="renasce-center-preferences"||p.version!==1)throw Error("Formato incompatível");
 const v=validate(p);
 localStorage.setItem(key,JSON.stringify(v));return v;
}
g.RENASCECenterTransfer=Object.freeze({exportJSON,importJSON});
})(globalThis);
