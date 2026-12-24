package main

import (
 "context"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "testing"
)

func TestVerifyQEMUBundle(t *testing.T){
 for _,mode:=range []string{"valid","modified","extra","missing","cancelled"}{t.Run(mode,func(t *testing.T){
 root:=t.TempDir()
 dir:=filepath.Join(root,"runtime","qemu",runtime.GOOS+"-"+runtime.GOARCH)
 if e:=os.MkdirAll(dir,0700);e!=nil{t.Fatal(e)}
 q:="qemu-system-x86_64";if runtime.GOARCH=="arm64"{q="qemu-system-aarch64"}
 if runtime.GOOS=="windows"{q+=".exe"}
 expected:=map[string]string{}
 for _,name:=range []string{q,"firmware.bin"}{
 data:=[]byte("synthetic "+name)
 expected[name]=fmt.Sprintf("%x",sha256.Sum256(data))
 if e:=os.WriteFile(filepath.Join(dir,name),data,0700);e!=nil{t.Fatal(e)}
 }
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 switch mode{
 case "modified":if e:=os.WriteFile(filepath.Join(dir,"firmware.bin"),[]byte("changed"),0600);e!=nil{t.Fatal(e)}
 case "extra":if e:=os.WriteFile(filepath.Join(dir,"extra.bin"),[]byte("extra"),0600);e!=nil{t.Fatal(e)}
 case "missing":if e:=os.Remove(filepath.Join(dir,"firmware.bin"));e!=nil{t.Fatal(e)}
 case "cancelled":cancel()
 }
 e:=VerifyQEMUBundle(ctx,root,expected)
 if (e==nil)!=(mode=="valid"){t.Fatalf("mode=%s error=%v",mode,e)}
 })}
}
