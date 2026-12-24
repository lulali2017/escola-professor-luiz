package main

import (
 "context"
 "os"
 "path/filepath"
 "runtime"
 "testing"
)

func TestCreateGuestDiskGuards(t *testing.T){
 root:=t.TempDir()
 dir:=filepath.Join(root,"runtime","guest","disks")
 if e:=os.MkdirAll(dir,0700);e!=nil{t.Fatal(e)}
 disk:=filepath.Join(dir,"renasce-debian.qcow2")
 original:=[]byte("existing installation sentinel")
 if e:=os.WriteFile(disk,original,0600);e!=nil{t.Fatal(e)}
 ctx:=context.Background()
 if e:=CreateGuestDisk(ctx,root,"debian",false);e==nil{t.Fatal("consent required")}
 if e:=CreateGuestDisk(ctx,root,"../debian",true);e==nil{t.Fatal("invalid base accepted")}
 if e:=CreateGuestDisk(ctx,"relative","debian",true);e==nil{t.Fatal("relative root accepted")}
 // Dummy binaries must never execute: the existing disk must stop creation.
 qdir:=filepath.Join(root,"runtime","qemu",runtime.GOOS+"-"+runtime.GOARCH)
 if e:=os.MkdirAll(qdir,0700);e!=nil{t.Fatal(e)}
 q:="qemu-system-x86_64";if runtime.GOARCH=="arm64"{q="qemu-system-aarch64"}
 img:="qemu-img";if runtime.GOOS=="windows"{q+=".exe";img+=".exe"}
 for _,name:=range []string{q,img}{if e:=os.WriteFile(filepath.Join(qdir,name),[]byte("not executable test fixture"),0700);e!=nil{t.Fatal(e)}}
 if e:=CreateGuestDisk(ctx,root,"debian",true);e==nil||e.Error()!="destino existente ou inacessível"{t.Fatalf("expected existing destination guard, got %v",e)}
 got,e:=os.ReadFile(disk);if e!=nil||string(got)!=string(original){t.Fatalf("existing disk changed: %v",e)}
}
