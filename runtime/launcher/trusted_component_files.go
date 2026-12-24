package main
import (
 "fmt"
 "io"
 "os"
 "path/filepath"
)

// ReadComponentMetadata loads fixed local metadata, never private keys.
// Caller must keep the private portable directory stable.
func ReadComponentMetadata(root,kind string)([]byte,[]byte,error){
 if !filepath.IsAbs(root){return nil,nil,fmt.Errorf("raiz inválida")}
 var name string;var limit int64
 switch kind{case "guest":name="guest-catalog";limit=65536;case "qemu":name="qemu-manifest";limit=4*1024*1024;default:return nil,nil,fmt.Errorf("tipo inválido")}
 dir:=root
 for _,part:=range []string{"runtime","trust"}{
 dir=filepath.Join(dir,part)
 st,e:=os.Lstat(dir);if e!=nil{return nil,nil,e};if !st.IsDir()||st.Mode()&os.ModeSymlink!=0{return nil,nil,fmt.Errorf("pasta inválida")}
 }
 data,e:=readComponentFile(filepath.Join(dir,name+".json"),limit);if e!=nil{return nil,nil,e}
 sig,e:=readComponentFile(filepath.Join(dir,name+".sig"),64);if e!=nil{return nil,nil,e}
 if len(sig)!=64{return nil,nil,fmt.Errorf("assinatura inválida")}
 return data,sig,nil
}
func readComponentFile(path string,limit int64)([]byte,error){
 st,e:=os.Lstat(path);if e!=nil{return nil,e};if !st.Mode().IsRegular()||st.Size()<1||st.Size()>limit{return nil,fmt.Errorf("arquivo inválido")}
 f,e:=os.Open(path);if e!=nil{return nil,e};defer f.Close()
 actual,e:=f.Stat();if e!=nil{return nil,e};if !os.SameFile(st,actual){return nil,fmt.Errorf("arquivo alterado")}
 data,e:=io.ReadAll(io.LimitReader(f,limit+1));if e!=nil{return nil,e};if int64(len(data))!=st.Size()||int64(len(data))>limit{return nil,fmt.Errorf("tamanho alterado")}
 return data,nil
}
