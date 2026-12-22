(function(g){
"use strict";
function bind(root,events,navigate){
 if(!root||!Array.isArray(events)||events.length>500||typeof navigate!=="function")throw Error("Eventos inválidos");
 const find=id=>{if(typeof id!=="string"||!/^[a-z][a-z0-9_-]{0,79}$/.test(id))throw Error("ID inválido");const el=root.querySelector("#"+id);if(!el)throw Error("Componente ausente");return el};
 const plans=events.map(e=>{
  if(!e||!["click","change"].includes(e.event)||!Array.isArray(e.actions)||e.actions.length>50)throw Error("Evento inválido");
  const source=find(e.source);
  const actions=e.actions.map(a=>{
   if(!a)throw Error("Bloco inválido");
   if(a.type==="navigate"){if(typeof a.page!=="string"||!/^[a-z][a-z0-9_-]{0,79}$/.test(a.page))throw Error("Página inválida");return ()=>navigate(a.page);}
   const target=find(a.target);
   if(a.type==="setText"&&typeof a.value==="string"&&a.value.length<=2000)return ()=>{target.textContent=a.value};
   if(a.type==="setValue"&&typeof a.value==="string"&&a.value.length<=2000&&["INPUT","SELECT","TEXTAREA"].includes(target.tagName))return ()=>{target.value=a.value};
   if(a.type==="setVisible"&&typeof a.value==="boolean")return ()=>{target.hidden=!a.value};
   throw Error("Bloco não suportado");
  });
  return {source,event:e.event,handler:()=>{for(const action of actions)action()}};
 });
 for(const p of plans)p.source.addEventListener(p.event,p.handler);
 return ()=>{for(const p of plans)p.source.removeEventListener(p.event,p.handler)};
}
g.RENASCEStudioEvents=Object.freeze({bind});
})(globalThis);
