package main

import (
 "context"
 "fmt"
 "io"
 "os"
 "path/filepath"
)

// ImportGuestISO copies a selected ISO into the private portable directory.
// Caller supplies independently authenticated metadata and explicit consent.
// Existing media is never overwritten. The private root must remain stable.
func ImportGuestISO(ctx context.Context,root,source,base,digest string,size int64,confirmed bool) error {
 if !confirmed{return fmt.Errorf("importação não autorizada")}
 if base!="debian"&&base!="alpine"{return fmt.Errorf("base inválida")}
 if !filepath.IsAbs(root)||!filepath.IsAbs(source){return fmt.Errorf("caminho absoluto necessário")}
 if e:=VerifyBootMediaImage(ctx,source,digest,size);e!=nil{return e}
 dir:=root
 for _,part:=range []string{"runtime","guest","media"}{
  dir=filepath.Join(dir,part)
  if e:=os.Mkdir(dir,0700);e!=nil&&!os.IsExist(e){return e}
  st,e:=os.Lstat(dir);if e!=nil{return e};if !st.IsDir()||st.Mode()&os.ModeSymlink!=0{return fmt.Errorf("pasta inválida")}
 }
 dest:=filepath.Join(dir,base+".iso")
 if _,e:=os.Lstat(dest);!os.IsNotExist(e){return fmt.Errorf("destino existente ou indisponível")}
 in,e:=os.Open(source);if e!=nil{return e};defer in.Close()
 stage,e:=os.MkdirTemp(dir,".import-");if e!=nil{return e};defer os.RemoveAll(stage)
 temp:=filepath.Join(stage,"media.iso")
 out,e:=os.OpenFile(temp,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e};defer out.Close()
 buf:=make([]byte,65536);remaining:=size
 for remaining>0{
  if e:=ctx.Err();e!=nil{return e}
  n:=int64(len(buf));if remaining<n{n=remaining}
  got,e:=io.ReadFull(in,buf[:int(n)]);if e!=nil{return e}
  if _,e=out.Write(buf[:got]);e!=nil{return e};remaining-=int64(got)
 }
 if e=out.Sync();e!=nil{return e};if e=out.Close();e!=nil{return e}
 if e=VerifyBootMediaImage(ctx,temp,digest,size);e!=nil{return e}
 if e=ctx.Err();e!=nil{return e}
 return os.Link(temp,dest)
}
