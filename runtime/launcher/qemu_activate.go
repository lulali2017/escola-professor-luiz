package main

import (
 "context"
 "crypto/ed25519"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "sync"
)

var qemuActivation sync.Mutex

// ActivateStagedQEMU publishes a verified staged bundle into a vacant target.
// Caller owns both private roots exclusively, on the same filesystem, and
// must stop all other launchers. Existing versions are never replaced.
func ActivateStagedQEMU(ctx context.Context,root,stage string,manifest,signature []byte,key ed25519.PublicKey,confirmed bool)error{
 if !confirmed{return fmt.Errorf("ativação não autorizada")}
 if !filepath.IsAbs(root)||!filepath.IsAbs(stage){return fmt.Errorf("raízes absolutas necessárias")}
 qemuActivation.Lock();defer qemuActivation.Unlock()
 expected,e:=ParseSignedQEMUManifest(manifest,signature,key);if e!=nil{return e}
 if e=VerifyQEMUBundle(ctx,stage,expected);e!=nil{return e}
 dir:=root
 for _,part:=range []string{"","runtime","qemu"}{
  if part!=""{dir=filepath.Join(dir,part);if e=os.Mkdir(dir,0700);e!=nil&&!os.IsExist(e){return e}}
  st,e:=os.Lstat(dir);if e!=nil{return e};if !st.IsDir()||st.Mode()&os.ModeSymlink!=0{return fmt.Errorf("pasta inválida")}
 }
 target:=filepath.Join(dir,runtime.GOOS+"-"+runtime.GOARCH)
 if _,e=os.Lstat(target);!os.IsNotExist(e){return fmt.Errorf("versão existente preservada; ativação recusada")}
 binary,e:=LocatePortableQEMU(stage);if e!=nil{return e}
 if e=ctx.Err();e!=nil{return e}
 return os.Rename(filepath.Dir(binary),target)
}
