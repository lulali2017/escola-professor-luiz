/* Export a Studio project as portable RNA source files, without executing it. */
(function(g){
"use strict";
function prepare(project){
 if(!project||typeof project!=="object"||! /^[a-z0-9][a-z0-9-]{0,79}$/.test(project.id||"")||typeof project.name!=="string"||!project.name.trim()||project.name.length>100||! /^\d+\.\d+\.\d+$/.test(project.version||""))throw Error("Projeto inválido");
 if(!Array.isArray(project.pages)||!project.pages.length||project.pages.length>100)throw Error("Páginas inválidas");
 const files=Object.create(null),seen=new Set();let total=0;
 for(const p of project.pages){
  if(!p||typeof p.path!=="string"||! /^[A-Za-z0-9_-]+\.html$/.test(p.path)||/^(con|prn|aux|nul|com[1-9]|lpt[1-9])\./i.test(p.path)||typeof p.html!=="string")throw Error("Página inválida");
  const key=p.path.toLowerCase();if(seen.has(key))throw Error("Página duplicada");seen.add(key);
  const size=new TextEncoder().encode(p.html).length;total+=size;if(size>4*1024*1024||total>32*1024*1024)throw Error("Projeto excede limite");
  files[p.path]=p.html;
 }
 if(typeof project.entry!=="string"||!Object.prototype.hasOwnProperty.call(files,project.entry))throw Error("Página inicial ausente");
 files["manifest.json"]=JSON.stringify({format:"renasce-app",id:project.id,name:project.name,version:project.version,entry:project.entry,permissions:[]},null,2);
 return files;
}
g.RENASCEStudioExport=Object.freeze({prepare});
})(globalThis);
