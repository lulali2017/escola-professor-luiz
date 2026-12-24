package main

import (
 "context"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)

func TestVerifyGuestISO(t *testing.T){
 root:=t.TempDir()
 dir:=filepath.Join(root,"runtime","guest","media")
 if e:=os.MkdirAll(dir,0700);e!=nil{t.Fatal(e)}
 data:=[]byte("synthetic test data, not a bootable ISO")
 digest:=fmt.Sprintf("%x",sha256.Sum256(data))
 if e:=os.WriteFile(filepath.Join(dir,"debian.iso"),data,0600);e!=nil{t.Fatal(e)}
 cancelled,cancel:=context.WithCancel(context.Background());cancel()
 for _,tc:=range []struct{name,base,hash string;size int64;ctx context.Context;valid bool}{
 {"matching","debian",digest,int64(len(data)),context.Background(),true},
 {"wrong hash","debian",fmt.Sprintf("%064x",0),int64(len(data)),context.Background(),false},
 {"wrong size","debian",digest,int64(len(data))+1,context.Background(),false},
 {"invalid hash","debian","invalid",int64(len(data)),context.Background(),false},
 {"missing ISO","alpine",digest,int64(len(data)),context.Background(),false},
 {"invalid base","../debian",digest,int64(len(data)),context.Background(),false},
 {"cancelled","debian",digest,int64(len(data)),cancelled,false},
 }{t.Run(tc.name,func(t *testing.T){
 e:=VerifyGuestISO(tc.ctx,root,tc.base,tc.hash,tc.size)
 if (e==nil)!=tc.valid{t.Fatalf("valid=%v error=%v",tc.valid,e)}
 })}
}
