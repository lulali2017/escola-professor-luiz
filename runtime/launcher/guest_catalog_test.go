package main
import (
 "crypto/ed25519"
 "crypto/rand"
 "encoding/json"
 "strings"
 "testing"
)
func TestGuestCatalog(t *testing.T){
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 other,_,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 for _,mode:=range []string{"valid","wrong key","tampered","duplicate","bad base","bad digest","bad size","empty"}{t.Run(mode,func(t *testing.T){
 m:=GuestMediaMetadata{Base:"debian",SHA256:strings.Repeat("a",64),Size:1024}
 switch mode{case "bad base":m.Base="other";case "bad digest":m.SHA256="bad";case "bad size":m.Size=0}
 media:=[]GuestMediaMetadata{m}
 if mode=="duplicate"{media=append(media,m)}
 if mode=="empty"{media=nil}
 data,e:=json.Marshal(map[string]interface{}{"format":"renasce-guest-catalog-v1","media":media});if e!=nil{t.Fatal(e)}
 sig:=ed25519.Sign(priv,data)
 key:=pub;if mode=="wrong key"{key=other}
 if mode=="tampered"{data=append(data,' ')}
 result,e:=ParseGuestCatalog(data,sig,key)
 if mode=="valid"{if e!=nil||result["debian"]!=m{t.Fatalf("valid catalog rejected: %v",e)}}else{if e==nil{t.Fatal("invalid catalog accepted")}}
 })}
}
