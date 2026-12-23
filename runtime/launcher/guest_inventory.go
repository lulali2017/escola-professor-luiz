package main

import (
 "fmt"
 "os"
 "path/filepath"
)

type GuestInventory struct {
 Base string
 QEMUFound bool
 ISOFound bool
 DiskFound bool
 ISOBytes int64
 DiskBytes int64
}

func guestFile(root string, parts ...string) (int64,bool,error) {
 p:=root
 for i,part:=range parts {
  p=filepath.Join(p,part)
  s,e:=os.Lstat(p)
  if os.IsNotExist(e){return 0,false,nil}
  if e!=nil{return 0,false,e}
  if s.Mode()&os.ModeSymlink!=0{return 0,false,fmt.Errorf("link não permitido")}
  if i==len(parts)-1 {
   if !s.Mode().IsRegular(){return 0,false,fmt.Errorf("arquivo inválido")}
   return s.Size(),true,nil
  }
  if !s.IsDir(){return 0,false,fmt.Errorf("diretório inválido")}
 }
 return 0,false,fmt.Errorf("caminho vazio")
}

// InspectGuestInventory only discovers fixed-name files. It does not verify
// authenticity, ISO contents, disk format or compatibility and never launches QEMU.
func InspectGuestInventory(root,base string)(GuestInventory,error){
 v:=GuestInventory{Base:base}
 if !filepath.IsAbs(root){return v,fmt.Errorf("raiz absoluta necessária")}
 if base!="debian"&&base!="alpine"{return v,fmt.Errorf("base inválida")}
 _,e:=LocatePortableQEMU(root)
 v.QEMUFound=e==nil
 v.ISOBytes,v.ISOFound,e=guestFile(root,"runtime","guest","media",base+".iso")
 if e!=nil{return v,e}
 v.DiskBytes,v.DiskFound,e=guestFile(root,"runtime","guest","disks","renasce-"+base+".qcow2")
 return v,e
}
