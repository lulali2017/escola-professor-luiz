package main

import("crypto/ed25519";"encoding/json";"fmt";"net/url";"encoding/hex";"strings")

type SetupRelease struct {
 Version string `json:"version"`
 OS string `json:"os"`
 Arch string `json:"arch"`
 Profile string `json:"profile"`
 URL string `json:"url"`
 SHA256 string `json:"sha256"`
 Size int64 `json:"size"`
 ExtractedSize int64 `json:"extracted_size"`
}

// SelectSetupRelease verifies signed metadata before selecting a package.
// Public key must be pinned in the trusted launcher, never supplied by the download server.
func SelectSetupRelease(data,signature []byte,key ed25519.PublicKey,h SetupHost,profile,current string)(SetupRelease,error){
 var empty SetupRelease
 if len(data)>1<<20||len(key)!=ed25519.PublicKeySize||len(signature)!=ed25519.SignatureSize||!ed25519.Verify(key,data,signature){return empty,fmt.Errorf("assinatura de catálogo inválida")}
 if current!=""&&!rnaVersion.MatchString(current){return empty,fmt.Errorf("versão atual inválida")}
 if profile!="lite"&&profile!="full"&&profile!="plus"{return empty,fmt.Errorf("perfil inválido")}
 var catalog struct{Format string; Releases []SetupRelease}
 if e:=json.Unmarshal(data,&catalog);e!=nil{return empty,e}
 if catalog.Format!="renasce-release-v1"||len(catalog.Releases)>1000{return empty,fmt.Errorf("catálogo inválido")}
 seen:=map[string]bool{}
 best:=empty
 for _,r:=range catalog.Releases{
  if r.OS!=h.OS||r.Arch!=h.Arch||r.Profile!=profile{continue}
  u,e:=url.Parse(r.URL);hash,he:=hex.DecodeString(r.SHA256)
  if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||he!=nil||len(hash)!=32||r.SHA256!=strings.ToLower(r.SHA256)||!rnaVersion.MatchString(r.Version)||r.Size<=0||r.Size>32<<30||r.ExtractedSize<=0||r.ExtractedSize>128<<30{return empty,fmt.Errorf("pacote inválido")}
  if seen[r.Version]{return empty,fmt.Errorf("versão duplicada")};seen[r.Version]=true
  if current!=""&&compareRNAVersion(r.Version,current)<=0{continue}
  if best.Version==""||compareRNAVersion(r.Version,best.Version)>0{best=r}
 }
 if best.Version==""{return empty,fmt.Errorf("nenhuma atualização compatível")}
 required:=(best.Size+best.ExtractedSize+(1<<20)-1)>>20
 if h.FreeDiskMiB<required{return empty,fmt.Errorf("espaço insuficiente")}
 return best,nil
}
