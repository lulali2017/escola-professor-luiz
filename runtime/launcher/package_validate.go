package main

import (
 "archive/zip"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "bytes"
 "regexp"
 "strings"
)

type RNAInfo struct {
 ID string `json:"id"`
 Version string `json:"version"`
 SHA256 string `json:"sha256"`
}

var rnaSegment = regexp.MustCompile("^[A-Za-z0-9_-]+(?:[.][A-Za-z0-9_-]+)*$")
var rnaID = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,79}$")
var rnaVersion = regexp.MustCompile("^[0-9]+[.][0-9]+[.][0-9]+$")
var rnaEntry = regexp.MustCompile("^(?:[A-Za-z0-9_-]+/)*[A-Za-z0-9_-]+[.]html$")

// ValidateRNA performs preliminary validation without extraction or execution.
// Full manifest schema validation and transactional import are separate steps.
func ValidateRNA(data []byte) (RNAInfo,error) {
 var out RNAInfo
 fail := func(s string)(RNAInfo,error){return RNAInfo{},fmt.Errorf("RNA: %s",s)}
 if len(data)>64<<20 {return fail("pacote grande demais")}
 z,err:=zip.NewReader(bytes.NewReader(data),int64(len(data)))
 if err!=nil{return fail("ZIP inválido ou formato legado")}
 if len(z.File)>1000{return fail("entradas demais")}
 seen:=map[string]bool{}
 files:=map[string]bool{}
 var manifest []byte
 var total int64
 for _,f:=range z.File{
  name:=f.Name
  if !f.Mode().IsRegular() || f.Flags&1!=0{return fail("entrada não regular ou criptografada")}
  for _,p:=range strings.Split(name,"/"){
   if !rnaSegment.MatchString(p){return fail("caminho inválido")}
   base:=strings.ToUpper(strings.Split(p,".")[0])
   if base=="CON"||base=="PRN"||base=="AUX"||base=="NUL"||regexp.MustCompile("^(COM|LPT)[0-9]$").MatchString(base){return fail("nome reservado")}
  }
  key:=strings.ToLower(name)
  if seen[key]{return fail("nome duplicado")}
  seen[key]=true
  files[name]=true
  if strings.HasSuffix(key,".zip")||strings.HasSuffix(key,".rna"){return fail("pacote aninhado")}
  r,e:=f.Open();if e!=nil{return fail("entrada ilegível")}
  limit:=int64(32<<20)
  if name=="manifest.json"{limit=64<<10}
  var n int64
  if name=="manifest.json"{manifest,e=io.ReadAll(io.LimitReader(r,limit+1));n=int64(len(manifest))}else{n,e=io.Copy(io.Discard,io.LimitReader(r,limit+1))}
  r.Close()
  if e!=nil||n>limit{return fail("entrada inválida ou grande demais")}
  total+=n
  if total>128<<20{return fail("limite descompactado excedido")}
 }
 for name:=range seen{parts:=strings.Split(name,"/");for i:=1;i<len(parts);i++{if seen[strings.Join(parts[:i],"/")]{return fail("conflito arquivo/pasta")}}}
 var m struct{Format,ID,Name,Version,Entry string}
 if json.Unmarshal(manifest,&m)!=nil||m.Format!="renasce-app"||!rnaID.MatchString(m.ID)||!rnaVersion.MatchString(m.Version)||!rnaEntry.MatchString(m.Entry)||!files[m.Entry]||len(m.Name)==0||len(m.Name)>100{return fail("manifesto básico inválido")}
 sum:=sha256.Sum256(data)
 out=RNAInfo{m.ID,m.Version,hex.EncodeToString(sum[:])}
 return out,nil
}
