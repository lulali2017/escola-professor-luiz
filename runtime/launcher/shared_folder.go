package main

import (
 "fmt"
 "os"
 "path/filepath"
)

// PrepareSharedFolder creates a dedicated exchange folder under a trusted
// portable data root. It does not mount the folder or grant guest access.
func PrepareSharedFolder(root string)(string,error){
 if !filepath.IsAbs(root){return "",fmt.Errorf("raiz absoluta necessária")}
 s,e:=os.Lstat(root);if e!=nil{return "",e}
 if !s.IsDir()||s.Mode()&os.ModeSymlink!=0{return "",fmt.Errorf("raiz inválida")}
 resolved,e:=filepath.EvalSymlinks(root);if e!=nil{return "",e}
 dir:=filepath.Join(resolved,"shared")
 if e=os.Mkdir(dir,0700);e!=nil&&!os.IsExist(e){return "",e}
 s,e=os.Lstat(dir);if e!=nil{return "",e}
 if !s.IsDir()||s.Mode()&os.ModeSymlink!=0{return "",fmt.Errorf("pasta compartilhada inválida")}
 return dir,nil
}
