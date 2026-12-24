package main
import (
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "testing"
)
func TestStageQEMUBundle(t *testing.T){
 source,parent:=t.TempDir(),t.TempDir()
 dir:=filepath.Join(source,"runtime","qemu",runtime.GOOS+"-"+runtime.GOARCH)
 if e:=os.MkdirAll(dir,0700);e!=nil{t.Fatal(e)}
 q:="qemu-system-x86_64";if runtime.GOARCH=="arm64"{q="qemu-system-aarch64"};if runtime.GOOS=="windows"{q+=".exe"}
 expected:=map[string]string{}
 for _,name:=range []string{q,"firmware.bin"}{
  data:=[]byte("synthetic "+name)
  expected[name]=fmt.Sprintf("%x",sha256.Sum256(data))
  if e:=os.WriteFile(filepath.Join(dir,name),data,0700);e!=nil{t.Fatal(e)}
 }
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 manifest,e:=json.Marshal(map[string]interface{}{"format":"renasce-qemu-manifest-v1","os":runtime.GOOS,"arch":runtime.GOARCH,"files":expected});if e!=nil{t.Fatal(e)}
 sig:=ed25519.Sign(priv,manifest)
 ctx:=context.Background()
 for _,mode:=range []string{"no consent","bad signature","cancelled","valid","modified"}{t.Run(mode,func(t *testing.T){
  c,cancel:=context.WithCancel(ctx);defer cancel()
  signature:=append([]byte(nil),sig...)
  if mode=="bad signature"{signature[0]^=1}
  if mode=="cancelled"{cancel()}
  if mode=="modified"{if e:=os.WriteFile(filepath.Join(dir,"firmware.bin"),[]byte("changed"),0600);e!=nil{t.Fatal(e)}}
  stage,e:=StageQEMUBundle(c,source,parent,manifest,signature,pub,mode!="no consent")
  if mode=="valid"{
   if e!=nil{t.Fatal(e)}
   defer os.RemoveAll(stage)
   if e=VerifyQEMUBundle(ctx,stage,expected);e!=nil{t.Fatal(e)}
   if e=VerifyQEMUBundle(ctx,source,expected);e!=nil{t.Fatal(e)}
  }else{
   if e==nil{t.Fatal("unexpected success")}
   entries,e:=os.ReadDir(parent);if e!=nil||len(entries)!=0{t.Fatal("staging residue")}
  }
 })}
}
