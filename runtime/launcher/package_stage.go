package main

import (
 "archive/zip"
 "bytes"
 "io"
 "os"
 "path/filepath"
 "fmt"
)

// StageRNA prepares a validated package in a fresh private directory.
// Caller owns cleanup and must not expose this directory to the web server.
// No registry changes, execution, or replacement of existing apps.
func StageRNA(root string,data []byte)(RNAInfo,string,error){
 snapshot:=append([]byte(nil),data...)
 info,e:=ValidateRNA(snapshot)
 if e!=nil{return RNAInfo{},"",e}
 z,e:=zip.NewReader(bytes.NewReader(snapshot),int64(len(snapshot)))
 if e!=nil{return RNAInfo{},"",e}
 dir,e:=os.MkdirTemp(root,"rna-stage-")
 if e!=nil{return RNAInfo{},"",e}
 ok:=false
 defer func(){if !ok{os.RemoveAll(dir)}}()
 var total int64
 for _,entry:=range z.File{
  target:=filepath.Join(dir,filepath.FromSlash(entry.Name))
  rel,e:=filepath.Rel(dir,target)
  if e!=nil||rel=="."||!filepath.IsLocal(rel){return RNAInfo{},"",fmt.Errorf("caminho inválido")}
  if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{return RNAInfo{},"",e}
  r,e:=entry.Open();if e!=nil{return RNAInfo{},"",e}
  f,e:=os.OpenFile(target,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
  if e!=nil{r.Close();return RNAInfo{},"",e}
  n,copyErr:=io.Copy(f,io.LimitReader(r,(32<<20)+1))
  closeErr:=f.Close();r.Close()
  total+=n
  if copyErr!=nil{return RNAInfo{},"",copyErr}
  if closeErr!=nil{return RNAInfo{},"",closeErr}
  if n>32<<20||total>128<<20{return RNAInfo{},"",fmt.Errorf("limite excedido")}
 }
 ok=true
 return info,dir,nil
}
