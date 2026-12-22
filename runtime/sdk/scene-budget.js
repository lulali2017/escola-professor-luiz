(function(g){
"use strict";
const limits=Object.freeze({lite:Object.freeze({vertices:10000,triangles:20000,textureBytes:8*1024*1024}),full:Object.freeze({vertices:50000,triangles:100000,textureBytes:32*1024*1024}),plus:Object.freeze({vertices:200000,triangles:400000,textureBytes:128*1024*1024})});
function assess(profile,scene){
 if(!Object.prototype.hasOwnProperty.call(limits,profile)||!scene)throw Error("Perfil ou cena inválida");
 const cap=limits[profile],warnings=[];
 for(const k of Object.keys(cap)){
  if(!Number.isSafeInteger(scene[k])||scene[k]<0)throw Error("Contagem inválida: "+k);
  if(scene[k]>cap[k])warnings.push(k+": reduzir complexidade");
 }
 return {profile,withinBudget:warnings.length===0,limits:{...cap},warnings};
}
g.RENASCE3DBudget=Object.freeze({assess});
})(globalThis);
