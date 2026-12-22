(function(g){"use strict";
const api=Object.freeze({
 available:()=>typeof g.renasce?.janela?.semprePorCima==="function",
 async setAlwaysOnTop(value){
 if(typeof value!=="boolean")throw new TypeError("Informe true ou false");
 if(!api.available())throw new Error("Motor nativo de janelas indisponível");
 return g.renasce.janela.semprePorCima(value);
 }
});
Object.defineProperty(g,"RENASCEWindow",{value:api,writable:false,configurable:false});
})(globalThis);
