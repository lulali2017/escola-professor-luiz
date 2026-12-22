package main

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
)

// VerifyBootMediaImage checks a regular ISO file against a trusted digest.
// It never opens a physical disk for writing and does not establish bootability.
func VerifyBootMediaImage(ctx context.Context,path,digest string,size int64) error {
 expected,e:=hex.DecodeString(digest)
 if e!=nil||len(expected)!=32||size<=0||size>32*1024*1024*1024{return fmt.Errorf("metadados inválidos")}
 if !filepath.IsAbs(path)||strings.ToLower(filepath.Ext(path))!=".iso"{return fmt.Errorf("imagem ISO necessária")}
 st,e:=os.Lstat(path);if e!=nil{return e}
 if !st.Mode().IsRegular()||st.Size()!=size{return fmt.Errorf("arquivo ou tamanho inválido")}
 f,e:=os.Open(path);if e!=nil{return e};defer f.Close()
 actual,e:=f.Stat();if e!=nil{return e};if !os.SameFile(st,actual)||!actual.Mode().IsRegular(){return fmt.Errorf("arquivo alterado")}
 h:=sha256.New();buf:=make([]byte,65536);var count int64
 for {
  if e:=ctx.Err();e!=nil{return e}
  n,e:=f.Read(buf);count+=int64(n);if count>size{return fmt.Errorf("tamanho alterado")};h.Write(buf[:n])
  if e==io.EOF{break};if e!=nil{return e}
 }
 if count!=size||hex.EncodeToString(h.Sum(nil))!=hex.EncodeToString(expected){return fmt.Errorf("integridade inválida")}
 return nil
}
