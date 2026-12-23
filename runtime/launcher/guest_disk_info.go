package main

import (
 "context"
 "encoding/json"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "time"
)

// InspectGuestDiskInfo requires a previously authenticated QEMU bundle.
// It checks metadata only; it does not repair or fully check disk consistency.
func InspectGuestDiskInfo(ctx context.Context,root,base string) error {
 if e:=CheckGuestDiskHeader(root,base);e!=nil{return e}
 q,e:=LocatePortableQEMU(root);if e!=nil{return e}
 name:="qemu-img"
 if runtime.GOOS=="windows"{name+=".exe"}
 tool:=filepath.Join(filepath.Dir(q),name)
 st,e:=os.Lstat(tool);if e!=nil{return e}
 if !st.Mode().IsRegular(){return fmt.Errorf("qemu-img inválido")}
 if runtime.GOOS!="windows"&&st.Mode().Perm()&0111==0{return fmt.Errorf("qemu-img sem permissão de execução")}
 disk:=filepath.Join(root,"runtime","guest","disks","renasce-"+base+".qcow2")
 ctx,cancel:=context.WithTimeout(ctx,15*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,tool,"info","-f","qcow2","--output=json",disk)
 out,e:=cmd.Output();if e!=nil{return fmt.Errorf("consulta qemu-img falhou: %w",e)}
 if len(out)>65536{return fmt.Errorf("resposta excessiva")}
 var info struct {
  Format string `json:"format"`
  VirtualSize int64 `json:"virtual-size"`
  Backing string `json:"backing-filename"`
  FullBacking string `json:"full-backing-filename"`
  Encrypted bool `json:"encrypted"`
  Specific struct { Data struct { DataFile string `json:"data-file"`; Corrupt bool `json:"corrupt"` } `json:"data"` } `json:"format-specific"`
 }
 if e=json.Unmarshal(out,&info);e!=nil{return e}
 if info.Format!="qcow2"||info.VirtualSize<=0||info.VirtualSize>32<<30||info.Backing!=""||info.FullBacking!=""||info.Encrypted||info.Specific.Data.DataFile!=""||info.Specific.Data.Corrupt{return fmt.Errorf("metadados do disco não aprovados")}
 return nil
}
