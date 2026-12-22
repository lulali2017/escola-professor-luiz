(function(g){
"use strict";
// Preview a single HTML document; no native bridge or external resources.
function preview(container,html){
 if(!(container instanceof Element)||typeof html!=="string"||new TextEncoder().encode(html).length>4*1024*1024)throw Error("Prévia inválida");
 const frame=document.createElement("iframe");
 frame.setAttribute("sandbox","allow-scripts");
 frame.setAttribute("referrerpolicy","no-referrer");
 frame.setAttribute("title","Prévia isolada do aplicativo");
 frame.style.cssText="width:100%;min-height:320px;border:0";
 const policy="default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; font-src data:; connect-src 'none'; frame-src 'none'; object-src 'none'; base-uri 'none'; form-action 'none'";
 frame.srcdoc='<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="'+policy+'">'+html;
 container.replaceChildren(frame);
 return ()=>frame.remove();
}
g.RENASCEAppSandbox=Object.freeze({preview});
})(globalThis);
