package main

import (
 "context"
 "crypto/ed25519"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
)

// StageQEMUBundle copies a verified bundle to a new private staging root.
// Caller must supply a pinned key and keep source and destination stable.
// Returned staging root is not activated; caller owns cleanup.
func StageQEMUBundle(ctx context.Context,sourceRoot,parent string,manifest,signature []byte,key ed25519.PublicKey,confirmed bool)(string,error){
 if !confirmed{return "",fmt.Errorf("importação não autorizada")}
 if !filepath.IsAbs(parent){return "",fmt.Errorf("destino absoluto necessário")}
 expected,e:=ParseSignedQEMUManifest(manifest,signature,key);if e!=nil{return "",e}
 if e=VerifyQEMUBundle(ctx,sourceRoot,expected);e!=nil{return "",e}
 binary,e:=LocatePortableQEMU(sourceRoot);if e!=nil{return "",e}
 stage,e:=os.MkdirTemp(parent,".qemu-stage-");if e!=nil{return "",e}
 ok:=false;defer func(){if !ok{os.RemoveAll(stage)}}()
 dest:=filepath.Join(stage,"runtime","qemu",runtime.GOOS+"-"+runtime.GOARCH)
 for rel:=range expected{
  if e=ctx.Err();e!=nil{return "",e}
  src:=filepath.Join(filepath.Dir(binary),filepath.FromSlash(rel))
  dst:=filepath.Join(dest,filepath.FromSlash(rel))
  if e=os.MkdirAll(filepath.Dir(dst),0700);e!=nil{return "",e}
  if e=copyQEMUStageFile(ctx,src,dst);e!=nil{return "",e}
 }
 if e=VerifyQEMUBundle(ctx,stage,expected);e!=nil{return "",e}
 ok=true;return stage,nil
}

func copyQEMUStageFile(ctx context.Context,src,dst string)error{
 st,e:=os.Lstat(src);if e!=nil{return e};if !st.Mode().IsRegular(){return fmt.Errorf("arquivo inválido")}
 in,e:=os.Open(src);if e!=nil{return e};defer in.Close()
 actual,e:=in.Stat();if e!=nil{return e};if !os.SameFile(st,actual){return fmt.Errorf("origem alterada")}
 out,e:=os.OpenFile(dst,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600|st.Mode().Perm()&0100);if e!=nil{return e};defer out.Close()
 buf:=make([]byte,65536)
 for {
  if e=ctx.Err();e!=nil{return e}
  n,err:=in.Read(buf);if n>0{if _,e=out.Write(buf[:n]);e!=nil{return e}}
  if err==io.EOF{break};if err!=nil{return err}
 }
 if e=out.Sync();e!=nil{return e};return out.Close()
}
