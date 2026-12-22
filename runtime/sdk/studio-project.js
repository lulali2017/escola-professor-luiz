(function(g){
"use strict";
const types=new Set(["label","button","input","select","checkbox","image","panel"]);
const id=v=>typeof v==="string"&&/^[a-z][a-z0-9_-]{0,79}$/.test(v);
function validate(p){
 if(!p||p.format!=="renasce-studio-project"||p.version!==1||!id(p.id)||typeof p.name!=="string"||!p.name.trim()||p.name.length>100||!Array.isArray(p.pages)||p.pages.length<1||p.pages.length>100)throw Error("Projeto inválido");
 const pages=new Set();
 for(const page of p.pages){
  if(!page||!id(page.id)||pages.has(page.id)||!Array.isArray(page.components)||page.components.length>500)throw Error("Página inválida");
  pages.add(page.id);
  const ids=new Set();
  for(const c of page.components){
   if(!c||!id(c.id)||ids.has(c.id)||!types.has(c.type)||typeof c.text!=="string"||c.text.length>2000)throw Error("Componente inválido");
   ids.add(c.id);
   for(const k of ["x","y","width","height"]){if(!Number.isInteger(c[k])||c[k]<0||c[k]>4096||((k==="width"||k==="height")&&c[k]===0))throw Error("Dimensão inválida");}
  }
 }
 if(!pages.has(p.entry))throw Error("Página inicial inválida");
 return true;
}
g.RENASCEStudioProject=Object.freeze({validate});
})(globalThis);
