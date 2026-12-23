package main

import (
 "context"
 "fmt"
 "path/filepath"
 "runtime"
)

// StartPreparedGuest is an internal orchestration function, not an HTTP route.
// The caller must authenticate the entire QEMU bundle and confirm that the
// selected disk is trusted, installed and not being used by another process.
// It must also keep the private package directory stable during execution.
func StartPreparedGuest(ctx context.Context,root,base,profile string,ram,cpus int,confirmed,bundleAuthenticated bool) error {
 if !confirmed{return fmt.Errorf("inicialização não autorizada")}
 if !bundleAuthenticated{return fmt.Errorf("origem do QEMU não verificada")}
 if runtime.GOARCH!="amd64"&&runtime.GOARCH!="386"{return fmt.Errorf("base x86 experimental: arquitetura ainda não suportada")}
 if base!="debian"&&base!="alpine"{return fmt.Errorf("base inválida")}
 if !filepath.IsAbs(root){return fmt.Errorf("raiz absoluta necessária")}
 binary,e:=LocatePortableQEMU(root);if e!=nil{return e}
 if e=InspectGuestDiskInfo(ctx,root,base);e!=nil{return e}
 host,e:=DetectSetupHost(root);if e!=nil{return e}
 plan,e:=PreviewQEMUSetup(host,profile,ram,cpus);if e!=nil{return e}
 image:=filepath.Join(root,"runtime","guest","disks","renasce-"+base+".qcow2")
 return RunGuest(ctx,binary,image,"pc",host,profile,plan.GuestRAMMiB,plan.GuestCPUs,true)
}
