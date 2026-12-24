package main

import (
 "bufio"
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "io"
 "os"
 "strings"
 "testing"
)

func TestAuthenticatedGuestRejectsInvalidManifest(t *testing.T){
 key,_,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 root:=t.TempDir()
 ctx:=context.Background()
 for _,op:=range []string{"create","start","install"}{t.Run(op,func(t *testing.T){
 in:=bufio.NewReader(strings.NewReader("CRIAR DEBIAN\nINICIAR DEBIAN 512 1\nINSTALAR DEBIAN 512 1\n"))
 data:=[]byte("{}");sig:=make([]byte,ed25519.SignatureSize)
 var e error
 switch op{
 case "create":e=CreateAuthenticatedGuestDisk(ctx,root,"debian",data,sig,key,in,io.Discard)
 case "start":e=StartAuthenticatedGuest(ctx,root,"debian","auto",512,1,data,sig,key,in,io.Discard)
 case "install":e=InstallAuthenticatedGuest(ctx,root,"debian","auto",512,1,strings.Repeat("0",64),1,data,sig,key,in,io.Discard)
 }
 if e==nil{t.Fatal("unauthenticated operation accepted")}
 entries,e:=os.ReadDir(root);if e!=nil{t.Fatal(e)}
 if len(entries)!=0{t.Fatal("unexpected filesystem changes")}
 })}
}
