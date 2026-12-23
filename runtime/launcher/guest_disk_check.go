package main

import (
 "encoding/binary"
 "fmt"
 "io"
 "os"
 "path/filepath"
)

// CheckGuestDiskHeader is a preliminary read-only filter, not a full
// QCOW2 validator. A trusted qemu-img inspection is still required.
func CheckGuestDiskHeader(root,base string) error {
 if !filepath.IsAbs(root){return fmt.Errorf("raiz absoluta necessária")}
 if base!="debian"&&base!="alpine"{return fmt.Errorf("base inválida")}
 name:="renasce-"+base+".qcow2"
 size,found,e:=guestFile(root,"runtime","guest","disks",name)
 if e!=nil{return e}
 if !found||size<104{return fmt.Errorf("disco ausente ou incompleto")}
 p:=filepath.Join(root,"runtime","guest","disks",name)
 st,e:=os.Lstat(p);if e!=nil{return e}
 if !st.Mode().IsRegular(){return fmt.Errorf("disco inválido")}
 f,e:=os.Open(p);if e!=nil{return e};defer f.Close()
 actual,e:=f.Stat();if e!=nil{return e}
 if !os.SameFile(st,actual)||!actual.Mode().IsRegular(){return fmt.Errorf("arquivo alterado")}
 var h [104]byte
 if _,e=io.ReadFull(f,h[:]);e!=nil{return e}
 if binary.BigEndian.Uint32(h[:4])!=0x514649fb{return fmt.Errorf("formato QCOW2 necessário")}
 version:=binary.BigEndian.Uint32(h[4:8])
 if version!=3{return fmt.Errorf("somente QCOW2 versão 3 nesta fase")}
 if binary.BigEndian.Uint64(h[8:16])!=0||binary.BigEndian.Uint32(h[16:20])!=0{return fmt.Errorf("disco dependente de arquivo externo")}
 if binary.BigEndian.Uint32(h[32:36])!=0{return fmt.Errorf("disco criptografado não suportado")}
 if binary.BigEndian.Uint64(h[72:80])!=0{return fmt.Errorf("recursos incompatíveis ou disco inconsistente")}
 capacity:=binary.BigEndian.Uint64(h[24:32])
 if capacity==0||capacity>32<<30{return fmt.Errorf("capacidade virtual fora dos limites")}
 return nil
}
