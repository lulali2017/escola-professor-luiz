package main

import (
 "crypto/ed25519"
 "crypto/rand"
 "encoding/json"
 "runtime"
 "strings"
 "testing"
)

func TestSignedQEMUManifest(t *testing.T){
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 other,_,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 for _,tc:=range []struct{name,path,digest,arch string;wrongKey,tamper,valid bool}{
 {"valid","qemu-img",strings.Repeat("a",64),runtime.GOARCH,false,false,true},
 {"wrong key","qemu-img",strings.Repeat("a",64),runtime.GOARCH,true,false,false},
 {"tampered","qemu-img",strings.Repeat("a",64),runtime.GOARCH,false,true,false},
 {"wrong architecture","qemu-img",strings.Repeat("a",64),"unsupported",false,false,false},
 {"traversal","../qemu-img",strings.Repeat("a",64),runtime.GOARCH,false,false,false},
 {"invalid digest","qemu-img","invalid",runtime.GOARCH,false,false,false},
 }{t.Run(tc.name,func(t *testing.T){
 data,e:=json.Marshal(map[string]interface{}{"format":"renasce-qemu-manifest-v1","os":runtime.GOOS,"arch":tc.arch,"files":map[string]string{tc.path:tc.digest}});if e!=nil{t.Fatal(e)}
 sig:=ed25519.Sign(priv,data)
 key:=pub;if tc.wrongKey{key=other}
 if tc.tamper{data=append(data,' ')}
 _,e=ParseSignedQEMUManifest(data,sig,key)
 if (e==nil)!=tc.valid{t.Fatalf("valid=%v error=%v",tc.valid,e)}
 })}
}
