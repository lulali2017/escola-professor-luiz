package main

import (
 "fmt"
 "os"
 "path/filepath"
 "runtime"
)

// LocatePortableQEMU discovers a candidate in the private package directory.
// Discovery is not authenticity verification and does not execute anything.
func LocatePortableQEMU(root string) (string,error) {
 if !filepath.IsAbs(root) { return "",fmt.Errorf("raiz absoluta necessária") }
 var name string
 switch runtime.GOARCH {
 case "amd64","386": name="qemu-system-x86_64"
 case "arm64": name="qemu-system-aarch64"
 default: return "",fmt.Errorf("arquitetura não suportada")
 }
 if runtime.GOOS=="windows" {name+=".exe"}
 p:=root
 for _,part:=range []string{"runtime","qemu",runtime.GOOS+"-"+runtime.GOARCH,name}{
  p=filepath.Join(p,part)
  s,e:=os.Lstat(p);if e!=nil{return "",e}
  if s.Mode()&os.ModeSymlink!=0{return "",fmt.Errorf("link simbólico não permitido")}
  if part==name {
   if !s.Mode().IsRegular(){return "",fmt.Errorf("executável inválido")}
   if runtime.GOOS!="windows" && s.Mode().Perm()&0111==0{return "",fmt.Errorf("sem permissão de execução")}
  }else if !s.IsDir(){return "",fmt.Errorf("diretório inválido")}
 }
 return p,nil
}
