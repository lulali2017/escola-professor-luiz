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

// VerifyQEMUBundle compares every regular file against an independently
// authenticated manifest. The caller must authenticate the manifest itself
// and keep the private directory stable until execution.
func VerifyQEMUBundle(ctx context.Context,root string,expected map[string]string) error {
 if len(expected)==0||len(expected)>20000{return fmt.Errorf("manifesto inválido")}
 q,e:=LocatePortableQEMU(root);if e!=nil{return e}
 dir:=filepath.Dir(q)
 seen:=0
 e=filepath.WalkDir(dir,func(p string,d os.DirEntry,err error)error{
  if err!=nil{return err}
  if e:=ctx.Err();e!=nil{return e}
  if d.Type()&os.ModeSymlink!=0{return fmt.Errorf("link não permitido")}
  if d.IsDir(){return nil}
  st,e:=d.Info();if e!=nil{return e}
  if !st.Mode().IsRegular(){return fmt.Errorf("arquivo não regular")}
  rel,e:=filepath.Rel(dir,p);if e!=nil{return e}
  digest,ok:=expected[filepath.ToSlash(rel)]
  raw,e:=hex.DecodeString(digest)
  if !ok||e!=nil||len(raw)!=32{return fmt.Errorf("arquivo não previsto: %s",rel)}
  f,e:=os.Open(p);if e!=nil{return e};defer f.Close()
  actual,e:=f.Stat();if e!=nil{return e}
  if !os.SameFile(st,actual)||!actual.Mode().IsRegular(){return fmt.Errorf("arquivo alterado")}
  h:=sha256.New();buf:=make([]byte,65536)
  for {
   if e:=ctx.Err();e!=nil{return e}
   n,e:=f.Read(buf);h.Write(buf[:n])
   if e==io.EOF{break};if e!=nil{return e}
  }
  if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)),digest){return fmt.Errorf("integridade inválida: %s",rel)}
  seen++;return nil
 })
 if e!=nil{return e}
 if seen!=len(expected){return fmt.Errorf("arquivos ausentes")}
 return nil
}
