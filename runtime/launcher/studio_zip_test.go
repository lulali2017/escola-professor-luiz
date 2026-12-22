package main

import (
 "os/exec"
 "testing"
)

func TestStudioZIPInterop(t *testing.T) {
 node, err := exec.LookPath("node")
 if err != nil { t.Skip("Node.js necessário apenas no ambiente de desenvolvimento") }
 script := `require("../sdk/studio-export.js");
require("../sdk/studio-zip.js");
const p={id:"teste-studio",name:"Teste",version:"1.0.0",entry:"index.html",pages:[{path:"index.html",html:"<a href='ajuda.html'>Olá</a>"},{path:"ajuda.html",html:"<p>Ajuda</p>"}]};
(async()=>{const b=RENASCEStudioZIP.pack(p);process.stdout.write(Buffer.from(await b.arrayBuffer()));})().catch(e=>{console.error(e);process.exitCode=1});`
 data,err:=exec.Command(node,"-e",script).Output()
 if err!=nil {t.Fatal(err)}
 info,err:=ValidateRNA(data)
 if err!=nil {t.Fatal(err)}
 if info.ID!="teste-studio"||info.Version!="1.0.0" {t.Fatalf("identidade incorreta: %+v",info)}
}
