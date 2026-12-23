package main

import (
 "context"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "time"
)

// CreateGuestDisk requires an authenticated QEMU bundle and explicit consent.
// The private package directory must not be modified concurrently.
func CreateGuestDisk(ctx context.Context,root,base string,confirmed bool) error {
 if !confirmed{return fmt.Errorf("criação não autorizada")}
 if !filepath.IsAbs(root){return fmt.Errorf("raiz absoluta necessária")}
 capacity:=""
 switch base{case "debian":capacity="8G";case "alpine":capacity="4G";default:return fmt.Errorf("base inválida")}
 q,e:=LocatePortableQEMU(root);if e!=nil{return e}
 name:="qemu-img";if runtime.GOOS=="windows"{name+=".exe"}
 tool:=filepath.Join(filepath.Dir(q),name)
 st,e:=os.Lstat(tool);if e!=nil{return e}
 if !st.Mode().IsRegular(){return fmt.Errorf("qemu-img inválido")}
 dir:=root
 for _,part:=range []string{"runtime","guest","disks"}{
  dir=filepath.Join(dir,part)
  if e=os.Mkdir(dir,0700);e!=nil&&!os.IsExist(e){return e}
  st,e=os.Lstat(dir);if e!=nil{return e}
  if !st.IsDir()||st.Mode()&os.ModeSymlink!=0{return fmt.Errorf("diretório inválido")}
 }
 dest:=filepath.Join(dir,"renasce-"+base+".qcow2")
 if _,e=os.Lstat(dest);!os.IsNotExist(e){return fmt.Errorf("destino existente ou inacessível")}
 tmp,e:=os.MkdirTemp(dir,".create-");if e!=nil{return e};defer os.RemoveAll(tmp)
 image:=filepath.Join(tmp,"disk.qcow2")
 ctx,cancel:=context.WithTimeout(ctx,30*time.Second);defer cancel()
 if e=exec.CommandContext(ctx,tool,"create","-f","qcow2","-o","compat=1.1",image,capacity).Run();e!=nil{return e}
 if e=exec.CommandContext(ctx,tool,"check","-f","qcow2",image).Run();e!=nil{return e}
 // Hard link publishes atomically without replacing an existing destination.
 // Filesystems without hard links fail safely rather than overwrite.
 if e=os.Link(image,dest);e!=nil{return fmt.Errorf("não foi possível publicar disco sem sobrescrever: %w",e)}
 return nil
}
