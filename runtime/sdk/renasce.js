(function(root){"use strict";
let token=null;
const local=location.origin==="http://127.0.0.1:8765";
async function request(action,key,data){
 if(!local||!token)throw Error("Ponte RENASCE indisponível");
 if(!/^[a-zA-Z0-9_-]{1,80}$/.test(key))throw Error("Chave inválida");
 const r=await fetch("/api/storage",{method:"POST",headers:{"Content-Type":"application/json","X-Renasce-Token":token},body:JSON.stringify({action,key,data}),cache:"no-store"});
 if(!r.ok)throw Error("RENASCE: "+r.status);
 return r.json();
}
root.RENASCE=Object.freeze({version:"0.1.0",connect(sessionToken){if(!local||typeof sessionToken!=="string"||!/^[a-f0-9]{64}$/.test(sessionToken))throw Error("Sessão inválida");token=sessionToken},disconnect(){token=null},storage:Object.freeze({read:key=>request("read",key),write:(key,data)=>request("write",key,data)}),system:Object.freeze({async info(){if(!local)return {mode:"web",platform:navigator.platform};const r=await fetch("/runtime/host.json",{cache:"no-store"});if(!r.ok)throw Error("Runtime indisponível");return r.json()}})});
})(globalThis);