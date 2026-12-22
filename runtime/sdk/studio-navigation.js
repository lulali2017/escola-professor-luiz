(function(g){
"use strict";
function mount(root,project,renderPage){
 if(!(root instanceof Element)||typeof renderPage!=="function")throw Error("Visualizador inválido");
 g.RENASCEStudioProject.validate(project);
 const pages=new Map(project.pages.map(p=>[p.id,p]));
 let current=null,history=[],cleanup=null,closed=false;
 function show(id,remember){
  if(closed||!pages.has(id))throw Error("Página indisponível");
  if(id===current)return;
  const next=document.createElement("div");
  const dispose=renderPage(next,pages.get(id),navigate);
  if(cleanup)cleanup();
  if(remember&&current!==null)history=[...history,current].slice(-50);
  root.replaceChildren(next);
  current=id;cleanup=typeof dispose==="function"?dispose:null;
 }
 function navigate(id){show(id,true)}
 function back(){if(history.length){const id=history[history.length-1];show(id,false);history.pop()}}
 function home(){show(project.entry,false);history=[]}
 function close(){closed=true;if(cleanup)cleanup();root.replaceChildren();history=[]}
 show(project.entry,false);
 return Object.freeze({navigate,back,home,close,current:()=>current,canBack:()=>history.length>0});
}
g.RENASCEStudioNavigation=Object.freeze({mount});
})(globalThis);
