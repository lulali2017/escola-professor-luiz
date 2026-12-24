package main

import (
 "crypto/ed25519"
 "encoding/hex"
 "encoding/json"
 "fmt"
)

type GuestMediaMetadata struct {
 Base string
 SHA256 string
 Size int64
}

// ParseGuestCatalog accepts only metadata signed by an independently pinned key.
// It does not download or execute anything.
func ParseGuestCatalog(data,signature []byte,key ed25519.PublicKey)(map[string]GuestMediaMetadata,error){
 if len(data)==0||len(data)>65536||len(key)!=ed25519.PublicKeySize||len(signature)!=ed25519.SignatureSize||!ed25519.Verify(key,data,signature){return nil,fmt.Errorf("catálogo não autenticado")}
 var catalog struct{
  Format string
  Media []GuestMediaMetadata
 }
 if e:=json.Unmarshal(data,&catalog);e!=nil{return nil,e}
 if catalog.Format!="renasce-guest-catalog-v1"||len(catalog.Media)<1||len(catalog.Media)>2{return nil,fmt.Errorf("catálogo inválido")}
 result:=map[string]GuestMediaMetadata{}
 for _,m:=range catalog.Media{
  if m.Base!="debian"&&m.Base!="alpine"{return nil,fmt.Errorf("base inválida")}
  if _,exists:=result[m.Base];exists{return nil,fmt.Errorf("base duplicada")}
  digest,e:=hex.DecodeString(m.SHA256)
  if e!=nil||len(digest)!=32||m.Size<=0||m.Size>32*1024*1024*1024{return nil,fmt.Errorf("metadados inválidos")}
  result[m.Base]=m
 }
 return result,nil
}
