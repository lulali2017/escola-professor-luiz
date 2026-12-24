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
func TestActivateStagedQEMU(t *testing.T){
 for _,mode:=range []string{"valid","no consent","bad signature","existing","cancelled"}{t.Run(mode,func(t *testing.T){
 root,stage:=t.TempDir(),t.TempDir()
 rel:=filepath.Join("runtime","qemu",runtime.GOOS+"-"+runtime.GOARCH)
 dir:=filepath.Join(stage,rel)
 if e:=os.MkdirAll(dir,0700);e!=nil{t.Fatal(e)}
 q:="qemu-system-x86_64";if runtime.GOARCH=="arm64"{q="qemu-system-aarch64"};if runtime.GOOS=="windows"{q+=".exe"}
 data:=[]byte("synthetic executable")
 if e:=os.WriteFile(filepath.Join(dir,q),data,0700);e!=nil{t.Fatal(e)}
 expected:=map[string]string{q:fmt.Sprintf("%x",sha256.Sum256(data))}
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 manifest,e:=json.Marshal(map[string]interface{}{"format":"renasce-qemu-manifest-v1","os":runtime.GOOS,"arch":runtime.GOARCH,"files":expected});if e!=nil{t.Fatal(e)}
 sig:=ed25519.Sign(priv,manifest)
 target:=filepath.Join(root,rel)
 if mode=="existing"{if e=os.MkdirAll(target,0700);e!=nil{t.Fatal(e)};if e=os.WriteFile(filepath.Join(target,"sentinel"),[]byte("preserve"),0600);e!=nil{t.Fatal(e)}}
 if mode=="bad signature"{sig[0]^=1}
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 if mode=="cancelled"{cancel()}
 e=ActivateStagedQEMU(ctx,root,stage,manifest,sig,pub,mode!="no consent")
 if mode=="valid"{if e!=nil{t.Fatal(e)};if e=VerifyQEMUBundle(ctx,root,expected);e!=nil{t.Fatal(e)};if _,e=os.Stat(dir);!os.IsNotExist(e){t.Fatal("stage not moved")}}else{
 if e==nil{t.Fatal("unexpected activation")}
 if e=VerifyQEMUBundle(context.Background(),stage,expected);e!=nil{t.Fatal(e)}
 if mode=="existing"{b,e:=os.ReadFile(filepath.Join(target,"sentinel"));if e!=nil||string(b)!="preserve"{t.Fatal("existing bundle changed")}}else{if _,e=os.Stat(target);!os.IsNotExist(e){t.Fatal("unexpected target")}}
 }
 })}
}
