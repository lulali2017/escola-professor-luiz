(function(g){
"use strict";
function evaluate(expr,vars=Object.create(null)){
 let budget=256;
 function run(e,depth){
  if(--budget<0||depth>16)throw Error("Expressão excede limite");
  if(typeof e==="boolean"||typeof e==="string"&&e.length<=2000||typeof e==="number"&&Number.isFinite(e))return e;
  if(!e||typeof e!=="object")throw Error("Expressão inválida");
  if(e.op==="var"){
   if(typeof e.name!=="string"||!Object.prototype.hasOwnProperty.call(vars,e.name))throw Error("Variável ausente");
   const v=vars[e.name];if(typeof v==="boolean"||typeof v==="string"&&v.length<=2000||typeof v==="number"&&Number.isFinite(v))return v;throw Error("Valor inválido");
  }
  const a=run(e.a,depth+1);
  if(e.op==="not")return !a;
  if(e.op==="and")return Boolean(a)&&Boolean(run(e.b,depth+1));
  if(e.op==="or")return Boolean(a)||Boolean(run(e.b,depth+1));
  if(e.op==="if")return run(a?e.then:e.else,depth+1);
  const b=run(e.b,depth+1);
  if(e.op==="eq")return a===b;
  if(e.op==="ne")return a!==b;
  if(typeof a!=="number"||typeof b!=="number")throw Error("Números necessários");
  let r;
  switch(e.op){
   case "add":r=a+b;break;case "sub":r=a-b;break;case "mul":r=a*b;break;case "div":r=a/b;break;
   case "gt":return a>b;case "lt":return a<b;case "gte":return a>=b;case "lte":return a<=b;
   default:throw Error("Operação desconhecida");
  }
  if(!Number.isFinite(r))throw Error("Resultado inválido");return r;
 }
 return run(expr,0);
}
g.RENASCEStudioLogic=Object.freeze({evaluate});
})(globalThis);
