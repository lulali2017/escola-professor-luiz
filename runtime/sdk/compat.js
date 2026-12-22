(function(g){"use strict";
const legacy=g.renasce;
function invoke(group,method,...args){
 const obj=legacy?.[group];
 if(typeof obj?.[method]!=="function")return Promise.reject(new Error("Recurso nativo indisponível"));
 return Promise.resolve().then(()=>obj[method](...args));
}
const adapter=Object.freeze({
 files:Object.freeze({
 createFolder:path=>invoke("pasta","criar",path),
 list:path=>invoke("pasta","listar",path),
 read:path=>invoke("arquivo","ler",path),
 createText:(path,data)=>invoke("arquivo","salvar",path,data)
 }),
 system:Object.freeze({info:()=>invoke("hardware","informacoes")}),
 capabilities:()=>Object.freeze({legacyBridge:!!legacy,alwaysOnTop:false})
});
Object.defineProperty(g,"RENASCECompat",{value:adapter,writable:false,configurable:false});
})(globalThis);
