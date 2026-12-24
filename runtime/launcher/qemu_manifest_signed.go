package main

import (
 "crypto/ed25519"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "runtime"
 "strings"
)

// ParseSignedQEMUManifest requires a public key pinned independently of the
// downloaded package. No production key or signed release is bundled yet.
func ParseSignedQEMUManifest(data,signature []byte,key ed25519.PublicKey)(map[string]string,error){
 if len(data)==0||len(data)>4<<20||len(key)!=ed25519.PublicKeySize||len(signature)!=ed25519.SignatureSize||!ed25519.Verify(key,data,signature){return nil,fmt.Errorf("assinatura do catálogo inválida")}
 var m struct{
  Format string `json:"format"`
  OS string `json:"os"`
  Arch string `json:"arch"`
  Files map[string]string `json:"files"`
 }
 if e:=json.Unmarshal(data,&m);e!=nil{return nil,e}
 if m.Format!="renasce-qemu-manifest-v1"||m.OS!=runtime.GOOS||m.Arch!=runtime.GOARCH||len(m.Files)==0||len(m.Files)>20000{return nil,fmt.Errorf("catálogo incompatível")}
 seen:=map[string]bool{}
 for p,h:=range m.Files{
  if len(p)>1024||strings.ContainsAny(p,"\\:\x00"){return nil,fmt.Errorf("caminho inválido")}
  for _,s:=range strings.Split(p,"/"){if s==""||s=="."||s==".."||strings.HasSuffix(s,".")||strings.HasSuffix(s," "){return nil,fmt.Errorf("caminho inválido")}}
  lower:=strings.ToLower(p);if seen[lower]{return nil,fmt.Errorf("caminho duplicado")};seen[lower]=true
  raw,e:=hex.DecodeString(h);if e!=nil||len(raw)!=32{return nil,fmt.Errorf("SHA-256 inválido")}
 }
 return m.Files,nil
}
