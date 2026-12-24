package main

import (
 "context"
 "fmt"
 "os/exec"
 "path/filepath"
 "runtime"
 "strings"
)

// PrepareGuestInstallCommand builds but does not run an offline installer.
// Caller must authenticate QEMU, obtain trusted ISO metadata, own a dedicated
// empty guest disk exclusively and keep the private directory stable.
func PrepareGuestInstallCommand(ctx context.Context,root,base,digest string,size int64,accel string,p SetupPlan)(*exec.Cmd,error){
 if runtime.GOARCH!="amd64"&&runtime.GOARCH!="386"{return nil,fmt.Errorf("instalador x86 experimental")}
 if e:=VerifyGuestISO(ctx,root,base,digest,size);e!=nil{return nil,e}
 binary,e:=LocatePortableQEMU(root);if e!=nil{return nil,e}
 if e=InspectGuestDiskInfo(ctx,root,base);e!=nil{return nil,e}
 image:=filepath.Join(root,"runtime","guest","disks","renasce-"+base+".qcow2")
 iso:=filepath.Join(root,"runtime","guest","media",base+".iso")
 if strings.ContainsAny(iso,",\r\n"){return nil,fmt.Errorf("caminho ISO inválido")}
 cmd,e:=PrepareQEMU(ctx,binary,image,"pc",accel,p);if e!=nil{return nil,e}
 cmd.Args=append(cmd.Args,"-cdrom",iso,"-boot","once=d,order=c")
 return cmd,nil
}
